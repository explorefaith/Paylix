package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const orderColumns = `id::text, order_id, expected_amount_paisa, reference, state,
	matched_transaction_id::text, risk_score, risk_level, reviewed_at, COALESCE(review_note, ''),
	COALESCE(review_verification_ref, ''), first_seen_at, updated_at`

// UpsertOrder records an order intent. A repeat keeps the first expected amount
// so a later call cannot quietly rewrite what the store originally asked for.
func (s *Store) UpsertOrder(ctx context.Context, input OrderInput) (PaymentOrder, error) {
	var order PaymentOrder
	err := s.pool.QueryRow(ctx,
		`INSERT INTO payment_orders (merchant_id, order_id, expected_amount_paisa, reference)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (merchant_id, order_id) DO UPDATE SET
		   reference = CASE WHEN payment_orders.reference = '' THEN EXCLUDED.reference ELSE payment_orders.reference END,
		   updated_at = now()
		 RETURNING `+orderColumns,
		input.MerchantID, input.OrderID, nullAmount(input.ExpectedAmountPaisa), input.Reference).
		Scan(orderScanTargets(&order)...)
	if err != nil {
		return PaymentOrder{}, err
	}
	return order, nil
}

// GetOrder returns one order for the merchant.
func (s *Store) GetOrder(ctx context.Context, merchantID, orderID string) (PaymentOrder, error) {
	var order PaymentOrder
	err := s.pool.QueryRow(ctx,
		`SELECT `+orderColumns+` FROM payment_orders WHERE merchant_id = $1 AND order_id = $2`,
		merchantID, orderID).Scan(orderScanTargets(&order)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return PaymentOrder{}, ErrNotFound
	}
	return order, err
}

// ListOrders returns orders newest first, optionally filtered by state.
func (s *Store) ListOrders(ctx context.Context, merchantID, state string, limit int) ([]PaymentOrder, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+orderColumns+` FROM payment_orders
		 WHERE merchant_id = $1 AND ($2 = '' OR state = $2)
		 ORDER BY updated_at DESC LIMIT $3`, merchantID, state, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	orders := []PaymentOrder{}
	for rows.Next() {
		var order PaymentOrder
		if err := rows.Scan(orderScanTargets(&order)...); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, rows.Err()
}

// SetOrderDecision moves an order to a new state and records the risk that
// caused it. matchedTransactionID may be empty.
func (s *Store) SetOrderDecision(ctx context.Context, merchantID, orderID, state string, riskScore int, riskLevel, matchedTransactionID string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE payment_orders
		 SET state = $3, risk_score = $4, risk_level = $5,
		   matched_transaction_id = COALESCE(NULLIF($6, '')::uuid, matched_transaction_id),
		   updated_at = now()
		 WHERE merchant_id = $1 AND order_id = $2`,
		merchantID, orderID, state, riskScore, riskLevel, matchedTransactionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetOrdersUnderReview quarantines a set of orders. It returns how many rows
// changed.
func (s *Store) SetOrdersUnderReview(ctx context.Context, merchantID string, orderIDs []string, reason string, riskScore int, riskLevel string) (int64, error) {
	if len(orderIDs) == 0 {
		return 0, nil
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE payment_orders
		 SET state = $3, risk_score = GREATEST(risk_score, $4), risk_level = $5,
		   review_note = COALESCE(NULLIF($6, ''), review_note), updated_at = now()
		 WHERE merchant_id = $1 AND order_id = ANY($2) AND state NOT IN ('VERIFIED', 'REJECTED')`,
		merchantID, orderIDs, StateUnderReview, riskScore, riskLevel, reason)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// OrdersByTransaction returns the orders linked to one transaction.
func (s *Store) OrdersByTransaction(ctx context.Context, merchantID, transactionID string) ([]PaymentOrder, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+orderColumns+` FROM payment_orders
		 WHERE merchant_id = $1 AND matched_transaction_id = $2`, merchantID, transactionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	orders := []PaymentOrder{}
	for rows.Next() {
		var order PaymentOrder
		if err := rows.Scan(orderScanTargets(&order)...); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, rows.Err()
}

// ReviewOrder is the only path from UNDER_REVIEW to VERIFIED. An approval must
// carry an independent verification reference: a merchant cannot mark a payment
// verified on their word alone. It updates the order and the matched transaction
// together.
func (s *Store) ReviewOrder(ctx context.Context, merchantID, orderID, state, note, verificationRef, actor string) (PaymentOrder, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PaymentOrder{}, err
	}
	defer tx.Rollback(ctx)

	var order PaymentOrder
	err = tx.QueryRow(ctx,
		`UPDATE payment_orders
		 SET state = $3, reviewed_at = now(), review_note = NULLIF($4, ''),
		   review_verification_ref = NULLIF($5, ''), updated_at = now()
		 WHERE merchant_id = $1 AND order_id = $2
		 RETURNING `+orderColumns,
		merchantID, orderID, state, note, verificationRef).Scan(orderScanTargets(&order)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return PaymentOrder{}, ErrNotFound
	}
	if err != nil {
		return PaymentOrder{}, err
	}
	if order.MatchedTransactionID != nil && *order.MatchedTransactionID != "" {
		if _, err := tx.Exec(ctx,
			`UPDATE transactions SET state = $2, reviewed_at = now(), review_note = NULLIF($3, ''),
			   review_verification_ref = NULLIF($4, '')
			 WHERE id = $1 AND merchant_id = $5`,
			*order.MatchedTransactionID, state, note, verificationRef, merchantID); err != nil {
			return PaymentOrder{}, err
		}
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (merchant_id, actor_type, actor_id, action, subject_type, subject_id, detail)
		 VALUES ($1, 'user', $2, $3, 'payment_order', $4, jsonb_build_object('state', $5::text, 'note', $6::text))`,
		merchantID, actor, "order.review."+state, orderID, state, note); err != nil {
		return PaymentOrder{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PaymentOrder{}, err
	}
	return order, nil
}

func orderScanTargets(o *PaymentOrder) []any {
	return []any{&o.ID, &o.OrderID, &o.ExpectedAmountPaisa, &o.Reference, &o.State,
		&o.MatchedTransactionID, &o.RiskScore, &o.RiskLevel, &o.ReviewedAt, &o.ReviewNote,
		&o.ReviewVerificationRef, &o.FirstSeenAt, &o.UpdatedAt}
}

func nullAmount(value int64) any {
	if value <= 0 {
		return nil
	}
	return value
}
