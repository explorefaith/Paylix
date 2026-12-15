package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// SaveMessage stores one raw message and, when the message parsed, the
// transaction it produced. It reports whether the transaction row was newly
// created: an existing row means this TrxID was already submitted before.
func (s *Store) SaveMessage(ctx context.Context, message MessageRecord, input *TransactionInput) (string, bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO messages (id, merchant_id, device_id, provider, raw_encrypted, status, received_at, delete_after)
		 VALUES ($1, $2, NULLIF($3,'')::uuid, $4, $5, $6, $7, $8)`,
		message.ID, message.MerchantID, message.DeviceID, message.Provider,
		message.RawEncrypted, message.Status, message.ReceivedAt, message.DeleteAfter)
	if err != nil {
		return "", false, err
	}
	transactionID := ""
	created := false
	if input != nil {
		err = tx.QueryRow(ctx,
			`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, reference,
			   occurred_at, state, risk_score, risk_level, confidence, fingerprint)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NULLIF($12, ''))
			 ON CONFLICT (merchant_id, provider, trx_id) DO NOTHING
			 RETURNING id::text`,
			message.MerchantID, input.Provider, input.TrxID, input.AmountPaisa,
			input.SenderNumber, input.Reference, input.OccurredAt, defaultState(input.State),
			input.RiskScore, defaultRisk(input.RiskLevel), defaultConfidence(input.Confidence),
			input.Fingerprint).Scan(&transactionID)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx,
				`SELECT id::text FROM transactions WHERE merchant_id = $1 AND provider = $2 AND trx_id = $3`,
				message.MerchantID, input.Provider, input.TrxID).Scan(&transactionID)
		} else if err == nil {
			created = true
		}
		if err != nil {
			return "", false, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", false, err
	}
	return transactionID, created, nil
}

func (s *Store) ListTransactions(ctx context.Context, merchantID string, limit int) ([]Transaction, error) {
	return s.ListTransactionsFiltered(ctx, merchantID, "", "", limit)
}

// UpdateTransactionState moves one transaction to a new state with the risk that
// caused it. It refuses to move a verified or rejected transaction, so a retry
// cannot reopen a settled payment.
func (s *Store) UpdateTransactionState(ctx context.Context, merchantID, id, state string, riskScore int, riskLevel, confidence string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE transactions SET state = $3, risk_score = GREATEST(risk_score, $4),
		   risk_level = $5, confidence = $6
		 WHERE id = $1 AND merchant_id = $2 AND state NOT IN ('VERIFIED', 'REJECTED')`,
		id, merchantID, state, riskScore, riskLevel, confidence)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetTransactionFingerprint attaches a fingerprint to an existing transaction.
func (s *Store) SetTransactionFingerprint(ctx context.Context, id, fingerprint string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE transactions SET fingerprint = COALESCE(fingerprint, NULLIF($2, '')) WHERE id = $1`,
		id, fingerprint)
	return err
}

// TransactionByTrxID returns the transaction for a provider and TrxID.
func (s *Store) TransactionByTrxID(ctx context.Context, merchantID, provider, trxID string) (Transaction, error) {
	var item Transaction
	err := s.pool.QueryRow(ctx,
		`SELECT `+transactionColumns+` FROM transactions
		 WHERE merchant_id = $1 AND provider = $2 AND trx_id = $3`, merchantID, provider, trxID).
		Scan(transactionScanTargets(&item)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	return item, err
}

// FindFingerprintAnywhere reports whether the same payment fingerprint exists
// under a different merchant. A match is a strong reuse signal, but the caller
// only sees a boolean: another merchant's data must never leak.
func (s *Store) FindFingerprintAnywhere(ctx context.Context, fingerprint, excludeMerchantID string) (bool, error) {
	if fingerprint == "" {
		return false, nil
	}
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (
		   SELECT 1 FROM transactions
		   WHERE fingerprint = $1 AND merchant_id <> $2
		   UNION ALL
		   SELECT 1 FROM sms_evidence
		   WHERE fingerprint = $1 AND merchant_id <> $2
		 )`, fingerprint, excludeMerchantID).Scan(&exists)
	return exists, err
}

type CleanupResult struct {
	Messages   int64
	Nonces     int64
	Sessions   int64
	Evidence   int64
	Audit      int64
	Checkout   int64
	AuthTokens int64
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
	evidenceTag, err := tx.Exec(ctx, `DELETE FROM sms_evidence WHERE delete_after <= now()`)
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
	auditTag, err := tx.Exec(ctx, `DELETE FROM audit_logs WHERE created_at < now() - interval '400 days'`)
	if err != nil {
		return result, err
	}
	// A decided checkout session is a receipt the merchant may still want, so it
	// is kept for longer than it was usable: expired by a month, then gone. The
	// order and the transaction, which are the real record, are not touched.
	checkoutTag, err := tx.Exec(ctx,
		`DELETE FROM checkout_sessions WHERE expires_at < now() - interval '30 days'`)
	if err != nil {
		return CleanupResult{}, err
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM checkout_orders WHERE expires_at < now() - interval '30 days'`); err != nil {
		return CleanupResult{}, err
	}
	if err != nil {
		return result, err
	}
	// A recovery token is dead once it expires or is spent, so the row only
	// records that a link once existed. The week of grace keeps a recent
	// incident answerable without hoarding dead links for ever.
	authTokenTag, err := tx.Exec(ctx,
		`DELETE FROM auth_tokens WHERE expires_at < now() - interval '7 days'`)
	if err != nil {
		return result, err
	}
	// Rate-limit windows are periodic: yesterday's counter can never be read
	// again, so the retention job removes it with the other expired rows.
	if _, err := tx.Exec(ctx, `DELETE FROM rate_limits WHERE window_start < now() - interval '1 day'`); err != nil {
		return result, err
	}
	if err := tx.Commit(ctx); err != nil {
		return result, err
	}
	result.Messages = messageTag.RowsAffected()
	result.Evidence = evidenceTag.RowsAffected()
	result.Nonces = nonceTag.RowsAffected()
	result.Sessions = sessionTag.RowsAffected()
	result.Audit = auditTag.RowsAffected()
	result.Checkout = checkoutTag.RowsAffected()
	result.AuthTokens = authTokenTag.RowsAffected()
	return result, nil
}

func defaultState(state string) string {
	if state == "" {
		return StateSMSReceived
	}
	return state
}

func defaultRisk(level string) string {
	if level == "" {
		return RiskNone
	}
	return level
}

func defaultConfidence(confidence string) string {
	if confidence == "" {
		return ConfidenceObserved
	}
	return confidence
}
