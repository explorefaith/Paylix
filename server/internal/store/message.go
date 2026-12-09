package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Store) SaveMessage(ctx context.Context, message MessageRecord, input *TransactionInput) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO messages (id, merchant_id, device_id, provider, raw_encrypted, status, received_at, delete_after)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		message.ID, message.MerchantID, message.DeviceID, message.Provider,
		message.RawEncrypted, message.Status, message.ReceivedAt, message.DeleteAfter)
	if err != nil {
		return "", err
	}
	transactionID := ""
	if input != nil {
		err = tx.QueryRow(ctx,
			`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, reference, occurred_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 ON CONFLICT (merchant_id, provider, trx_id) DO NOTHING
			 RETURNING id::text`,
			message.MerchantID, input.Provider, input.TrxID, input.AmountPaisa,
			input.SenderNumber, input.Reference, input.OccurredAt).Scan(&transactionID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx,
				`SELECT id::text FROM transactions WHERE merchant_id = $1 AND provider = $2 AND trx_id = $3`,
				message.MerchantID, input.Provider, input.TrxID).Scan(&transactionID)
			if err != nil {
				return "", err
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return transactionID, nil
}

func (s *Store) ListTransactions(ctx context.Context, merchantID string, limit int) ([]Transaction, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, provider, trx_id, amount_paisa, sender_number, reference, occurred_at,
		        claimed_order_id, claimed_at, created_at
		 FROM transactions WHERE merchant_id = $1 ORDER BY created_at DESC LIMIT $2`,
		merchantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	transactions := []Transaction{}
	for rows.Next() {
		var item Transaction
		if err := rows.Scan(&item.ID, &item.Provider, &item.TrxID, &item.AmountPaisa, &item.SenderNumber,
			&item.Reference, &item.OccurredAt, &item.ClaimedOrderID, &item.ClaimedAt, &item.CreatedAt); err != nil {
			return nil, err
		}
		transactions = append(transactions, item)
	}
	return transactions, rows.Err()
}

type CleanupResult struct {
	Messages int64
	Nonces   int64
	Sessions int64
}

func (s *Store) Cleanup(ctx context.Context) (CleanupResult, error) {
	var result CleanupResult
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)
	messageTag, err := tx.Exec(ctx, `DELETE FROM messages WHERE delete_after <= now()`)
	if err != nil {
		return result, err
	}
	nonceTag, err := tx.Exec(ctx, `DELETE FROM nonces WHERE created_at < now() - interval '15 minutes'`)
	if err != nil {
		return result, err
	}
	sessionTag, err := tx.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= now()`)
	if err != nil {
		return result, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM pairing_codes WHERE expires_at < $1`, time.Now().Add(-24*time.Hour)); err != nil {
		return result, err
	}
	if err := tx.Commit(ctx); err != nil {
		return result, err
	}
	result.Messages = messageTag.RowsAffected()
	result.Nonces = nonceTag.RowsAffected()
	result.Sessions = sessionTag.RowsAffected()
	return result, nil
}
