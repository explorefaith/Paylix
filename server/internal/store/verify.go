package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const (
	ResultVerified       = "verified"
	ResultNotFound       = "not_found"
	ResultAmountMismatch = "amount_mismatch"
	ResultAlreadyUsed    = "already_used"
)

// ProvisionalResult is the one result an order may move on from. A payment that
// has not arrived yet is not a verdict: the merchant's checkout asks again a few
// seconds later, by which time the phone may have uploaded the SMS. Every other
// stored result is a decision and is never replaced.
const ProvisionalResult = ResultNotFound

// RecordVerification stores the result for an order. A repeat keeps the first
// decision, so an order that has been decided cannot be decided again. The one
// exception is a provisional `not_found`, which a real outcome replaces — that is
// what lets an order verify on a later attempt once the payment is known.
func (s *Store) RecordVerification(ctx context.Context, merchantID, orderID, provider, trxID string, amountPaisa int64, result string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO verifications (merchant_id, order_id, provider, trx_id, amount_paisa, result)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (merchant_id, order_id) DO UPDATE
		   SET provider = EXCLUDED.provider, trx_id = EXCLUDED.trx_id,
		       amount_paisa = EXCLUDED.amount_paisa, result = EXCLUDED.result
		   WHERE verifications.result = $7 AND EXCLUDED.result <> $7`,
		merchantID, orderID, provider, trxID, amountPaisa, result, ProvisionalResult)
	return err
}

// VerificationResult returns the decision stored for an order, if one exists. A
// provisional `not_found` is not a decision, so it reads as absent and the caller
// falls back to the order's own state.
func (s *Store) VerificationResult(ctx context.Context, merchantID, orderID string) (string, error) {
	var result string
	err := s.pool.QueryRow(ctx,
		`SELECT result FROM verifications
		 WHERE merchant_id = $1 AND order_id = $2 AND result <> $3`,
		merchantID, orderID, ProvisionalResult).Scan(&result)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return result, err
}

func (s *Store) ClaimVerification(ctx context.Context, merchantID, provider, trxID, orderID string, amountPaisa int64) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended($1 || ':' || $2, 0))`,
		merchantID, orderID); err != nil {
		return "", err
	}
	var existing string
	err = tx.QueryRow(ctx,
		`SELECT result FROM verifications
		 WHERE merchant_id = $1 AND order_id = $2 AND result <> $3`,
		merchantID, orderID, ProvisionalResult).Scan(&existing)
	if err == nil {
		if err := tx.Commit(ctx); err != nil {
			return "", err
		}
		return existing, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	result := ""
	var transactionID string
	var storedAmount int64
	var claimedOrder *string
	err = tx.QueryRow(ctx,
		`SELECT id::text, amount_paisa, claimed_order_id FROM transactions
		 WHERE merchant_id = $1 AND provider = $2 AND trx_id = $3 FOR UPDATE`,
		merchantID, provider, trxID).Scan(&transactionID, &storedAmount, &claimedOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		result = ResultNotFound
	} else if err != nil {
		return "", err
	} else {
		// A payment that was fully refunded can never settle an order again,
		// even when the old claim is still the one on record.
		var refunded int64
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE(SUM(amount_paisa), 0) FROM refunds WHERE transaction_id = $1`,
			transactionID).Scan(&refunded); err != nil {
			return "", err
		}
		if storedAmount != amountPaisa {
			result = ResultAmountMismatch
		} else if refunded >= amountPaisa {
			result = ResultAlreadyUsed
		} else if claimedOrder != nil && *claimedOrder != orderID {
			result = ResultAlreadyUsed
		} else {
			tag, err := tx.Exec(ctx,
				`UPDATE transactions SET claimed_order_id = $1, claimed_at = now(), state = $3
			 WHERE id = $2 AND (claimed_order_id IS NULL OR claimed_order_id = $1)`,
				orderID, transactionID, StateVerified)
			if err != nil {
				return "", err
			}
			if tag.RowsAffected() == 0 {
				result = ResultAlreadyUsed
			} else {
				result = ResultVerified
			}
		}
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO verifications (merchant_id, order_id, provider, trx_id, amount_paisa, result)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (merchant_id, order_id) DO UPDATE
		   SET provider = EXCLUDED.provider, trx_id = EXCLUDED.trx_id,
		       amount_paisa = EXCLUDED.amount_paisa, result = EXCLUDED.result
		   WHERE verifications.result = $7 AND EXCLUDED.result <> $7`,
		merchantID, orderID, provider, trxID, amountPaisa, result, ProvisionalResult)
	if err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return result, nil
}
