package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	// ErrRefundNotVerified means a refund was recorded for a payment that is not
	// in the verified state. Only a verified payment can be marked refunded.
	ErrRefundNotVerified = errors.New("only a verified payment can be recorded as refunded")
	// ErrRefundExceedsAmount means the total refunded would be more than the
	// payment amount.
	ErrRefundExceedsAmount = errors.New("the refund is more than the remaining refundable amount")
)

// Refund is one manual refund record. It does not move money.
type Refund struct {
	ID            string    `json:"id"`
	TransactionID string    `json:"transaction_id"`
	AmountPaisa   int64     `json:"amount_paisa"`
	Reason        string    `json:"reason"`
	Reference     string    `json:"reference"`
	ActorType     string    `json:"actor_type"`
	ActorID       string    `json:"actor_id"`
	CreatedAt     time.Time `json:"created_at"`
}

type RefundInput struct {
	AmountPaisa int64
	Reason      string
	Reference   string
	ActorType   string
	ActorID     string
}

// CreateRefund records a refund against a verified transaction. The transaction
// row is locked while the previous refunds are summed, so two concurrent
// requests cannot together refund more than the payment amount.
func (s *Store) CreateRefund(ctx context.Context, merchantID, transactionID string, input RefundInput) (Refund, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Refund{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var state string
	var amount int64
	err = tx.QueryRow(ctx,
		`SELECT state, amount_paisa FROM transactions WHERE id = $1 AND merchant_id = $2 FOR UPDATE`,
		transactionID, merchantID).Scan(&state, &amount)
	if errors.Is(err, pgx.ErrNoRows) {
		return Refund{}, ErrNotFound
	}
	if err != nil {
		return Refund{}, err
	}
	if state != StateVerified {
		return Refund{}, ErrRefundNotVerified
	}
	var refunded int64
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_paisa), 0) FROM refunds WHERE merchant_id = $1 AND transaction_id = $2`,
		merchantID, transactionID).Scan(&refunded); err != nil {
		return Refund{}, err
	}
	if input.AmountPaisa <= 0 || refunded+input.AmountPaisa > amount {
		return Refund{}, ErrRefundExceedsAmount
	}

	actorType := input.ActorType
	if actorType == "" {
		actorType = "user"
	}
	var refund Refund
	err = tx.QueryRow(ctx,
		`INSERT INTO refunds (merchant_id, transaction_id, amount_paisa, reason, reference, actor_type, actor_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id::text, transaction_id::text, amount_paisa, reason, reference, actor_type, actor_id, created_at`,
		merchantID, transactionID, input.AmountPaisa, input.Reason, input.Reference, actorType, input.ActorID).
		Scan(&refund.ID, &refund.TransactionID, &refund.AmountPaisa, &refund.Reason, &refund.Reference,
			&refund.ActorType, &refund.ActorID, &refund.CreatedAt)
	if err != nil {
		return Refund{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Refund{}, err
	}
	return refund, nil
}

// ListRefunds returns the refund records for one transaction, newest first.
func (s *Store) ListRefunds(ctx context.Context, merchantID, transactionID string) ([]Refund, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, transaction_id::text, amount_paisa, reason, reference, actor_type, actor_id, created_at
		 FROM refunds WHERE merchant_id = $1 AND transaction_id = $2
		 ORDER BY created_at DESC, id DESC`, merchantID, transactionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	refunds := []Refund{}
	for rows.Next() {
		var refund Refund
		if err := rows.Scan(&refund.ID, &refund.TransactionID, &refund.AmountPaisa, &refund.Reason, &refund.Reference,
			&refund.ActorType, &refund.ActorID, &refund.CreatedAt); err != nil {
			return nil, err
		}
		refunds = append(refunds, refund)
	}
	return refunds, rows.Err()
}

// TransactionRefundedTotal returns how much of one transaction is refunded.
func (s *Store) TransactionRefundedTotal(ctx context.Context, merchantID, transactionID string) (int64, error) {
	if _, err := uuid.Parse(transactionID); err != nil {
		return 0, nil
	}
	var total int64
	err := s.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_paisa), 0) FROM refunds WHERE merchant_id = $1 AND transaction_id = $2`,
		merchantID, transactionID).Scan(&total)
	return total, err
}
