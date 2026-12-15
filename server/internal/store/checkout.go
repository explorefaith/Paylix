package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// checkoutColumns is shared by every checkout read, including the merchant
// profile fields the public page and the invoice show the buyer.
const checkoutColumns = `c.id::text, c.merchant_id::text, c.order_id, c.expected_amount_paisa, c.state,
	COALESCE(c.provider, ''), COALESCE(c.trx_id, ''), COALESCE(c.result, ''), c.transaction_id::text,
	c.created_at, c.expires_at, c.completed_at,
	COALESCE(m.business_name, ''), COALESCE(m.full_name, ''), COALESCE(m.phone_number, ''),
	COALESCE(m.shop_logo, ''), COALESCE(m.address, ''), COALESCE(m.website, '')`

func checkoutScanTargets(session *CheckoutSession) []any {
	return []any{&session.ID, &session.MerchantID, &session.OrderID, &session.ExpectedAmountPaisa,
		&session.State, &session.Provider, &session.TrxID, &session.Result, &session.TransactionID,
		&session.CreatedAt, &session.ExpiresAt, &session.CompletedAt,
		&session.MerchantBusinessName, &session.MerchantFullName, &session.MerchantPhone,
		&session.MerchantLogo, &session.MerchantAddress, &session.MerchantWebsite}
}

// CheckoutOrder is one server-registered order a publishable key may open.
type CheckoutOrder struct {
	ID          string
	MerchantID  string
	OrderID     string
	AmountPaisa int64
	ExpiresAt   time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// RegisterCheckoutOrder records an order and amount on the merchant's server
// before a browser-facing publishable key may open a checkout for it. Re-registering
// the same order with the same amount refreshes its expiry; a different amount
// is a conflict so a checkout in flight cannot be quietly re-priced.
func (s *Store) RegisterCheckoutOrder(ctx context.Context, merchantID, orderID string, amountPaisa int64, expiresAt time.Time) (CheckoutOrder, error) {
	var order CheckoutOrder
	err := s.pool.QueryRow(ctx,
		`INSERT INTO checkout_orders (merchant_id, order_id, amount_paisa, expires_at)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (merchant_id, order_id) DO UPDATE
	   SET expires_at = EXCLUDED.expires_at, updated_at = now()
		 WHERE checkout_orders.amount_paisa = EXCLUDED.amount_paisa
		 RETURNING id::text, merchant_id::text, order_id, amount_paisa, expires_at, created_at, updated_at`,
		merchantID, orderID, amountPaisa, expiresAt).
		Scan(&order.ID, &order.MerchantID, &order.OrderID, &order.AmountPaisa, &order.ExpiresAt, &order.CreatedAt, &order.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return CheckoutOrder{}, ErrConflict
	}
	if err != nil {
		return CheckoutOrder{}, err
	}
	return order, nil
}

// RegisteredCheckoutOrder returns the live registered order, or ErrNotFound
// when none exists or it has already expired.
func (s *Store) RegisteredCheckoutOrder(ctx context.Context, merchantID, orderID string) (CheckoutOrder, error) {
	var order CheckoutOrder
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, merchant_id::text, order_id, amount_paisa, expires_at, created_at, updated_at
		 FROM checkout_orders WHERE merchant_id = $1 AND order_id = $2 AND expires_at > now()`,
		merchantID, orderID).
		Scan(&order.ID, &order.MerchantID, &order.OrderID, &order.AmountPaisa, &order.ExpiresAt, &order.CreatedAt, &order.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return CheckoutOrder{}, ErrNotFound
	}
	return order, err
}

// CreateCheckoutSession opens one payment window: this order, this amount, until
// this time. The returned session carries the merchant's display fields, so the
// caller can answer without a second read.
func (s *Store) CreateCheckoutSession(ctx context.Context, merchantID, orderID string, amountPaisa int64, tokenHash []byte, expiresAt time.Time) (CheckoutSession, error) {
	var session CheckoutSession
	err := s.pool.QueryRow(ctx,
		`WITH inserted AS (
		   INSERT INTO checkout_sessions (merchant_id, order_id, expected_amount_paisa, token_hash, expires_at)
		   VALUES ($1, $2, $3, $4, $5)
		   RETURNING *
		 )
		 SELECT `+checkoutColumns+`
		 FROM inserted c JOIN merchants m ON m.id = c.merchant_id`,
		merchantID, orderID, amountPaisa, tokenHash, expiresAt).
		Scan(checkoutScanTargets(&session)...)
	if err != nil {
		return CheckoutSession{}, err
	}
	return session, nil
}

// CheckoutSessionByToken resolves a buyer's token. Only the hash is stored, so
// this is the one lookup a database read cannot replay.
func (s *Store) CheckoutSessionByToken(ctx context.Context, tokenHash []byte) (CheckoutSession, error) {
	return s.checkoutSessionBy(ctx, "c.token_hash = $1", tokenHash)
}

// CheckoutSessionByID reads one session by its own id.
func (s *Store) CheckoutSessionByID(ctx context.Context, id string) (CheckoutSession, error) {
	return s.checkoutSessionBy(ctx, "c.id = $1", id)
}

func (s *Store) checkoutSessionBy(ctx context.Context, where string, arg any) (CheckoutSession, error) {
	var session CheckoutSession
	err := s.pool.QueryRow(ctx,
		`SELECT `+checkoutColumns+`
		 FROM checkout_sessions c JOIN merchants m ON m.id = c.merchant_id
		 WHERE `+where, arg).
		Scan(checkoutScanTargets(&session)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return CheckoutSession{}, ErrNotFound
	}
	if err != nil {
		return CheckoutSession{}, err
	}
	return session, nil
}

// CompleteCheckoutSession records the one decision a session gets. The write is
// guarded on the session still being open, so two simultaneous verifies cannot
// both decide it: the second one is told ErrNotFound and reads the first result
// instead of overwriting it.
func (s *Store) CompleteCheckoutSession(ctx context.Context, id, state, provider, trxID, result, transactionID string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE checkout_sessions
		 SET state = $2, provider = NULLIF($3, ''), trx_id = NULLIF($4, ''),
		   result = NULLIF($5, ''), transaction_id = COALESCE(NULLIF($6, '')::uuid, transaction_id),
		   completed_at = now()
		 WHERE id = $1 AND state = 'OPEN'`,
		id, state, provider, trxID, result, transactionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ExpireCheckoutSession closes a window that ran out of time. It reports no
// error when the session had already been decided, because that is the outcome
// the caller wanted anyway.
func (s *Store) ExpireCheckoutSession(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE checkout_sessions SET state = 'EXPIRED', completed_at = now()
		 WHERE id = $1 AND state = 'OPEN' AND expires_at <= now()`, id)
	return err
}

// Expired reports whether an open session has run out of time as of `now`.
func (c CheckoutSession) Expired(now time.Time) bool {
	return c.State == CheckoutOpen && !c.ExpiresAt.After(now)
}
