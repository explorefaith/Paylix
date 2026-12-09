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
		`SELECT result FROM verifications WHERE merchant_id = $1 AND order_id = $2`,
		merchantID, orderID).Scan(&existing)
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
	} else if storedAmount != amountPaisa {
		result = ResultAmountMismatch
	} else if claimedOrder != nil && *claimedOrder != orderID {
		result = ResultAlreadyUsed
	} else {
		tag, err := tx.Exec(ctx,
			`UPDATE transactions SET claimed_order_id = $1, claimed_at = now()
			 WHERE id = $2 AND (claimed_order_id IS NULL OR claimed_order_id = $1)`,
			orderID, transactionID)
		if err != nil {
			return "", err
		}
		if tag.RowsAffected() == 0 {
			result = ResultAlreadyUsed
		} else {
			result = ResultVerified
		}
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO verifications (merchant_id, order_id, provider, trx_id, amount_paisa, result)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		merchantID, orderID, provider, trxID, amountPaisa, result)
	if err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return result, nil
}
