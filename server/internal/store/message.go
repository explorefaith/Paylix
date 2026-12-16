package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)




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
		factors := input.RiskFactors
		if factors == nil {
			factors = []RiskFactor{}
		}
		encodedFactors, err := json.Marshal(factors)
		if err != nil {
			return "", false, err
		}
		ruleVersion := input.RiskRuleVersion
		if ruleVersion == "" {
			ruleVersion = "v1"
		}
		err = tx.QueryRow(ctx,
			`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, reference,
			   occurred_at, state, risk_score, risk_level, confidence, fingerprint, risk_factors, risk_rule_version)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NULLIF($12, ''), $13::jsonb, $14)
			 ON CONFLICT (merchant_id, provider, trx_id) DO NOTHING
			 RETURNING id::text`,
			message.MerchantID, input.Provider, input.TrxID, input.AmountPaisa,
			input.SenderNumber, input.Reference, input.OccurredAt, defaultState(input.State),
			input.RiskScore, defaultRisk(input.RiskLevel), defaultConfidence(input.Confidence),
			input.Fingerprint, string(encodedFactors), ruleVersion).Scan(&transactionID)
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




func (s *Store) SetTransactionEvaluation(ctx context.Context, merchantID, id, state string, riskScore int, riskLevel, confidence string, factors []RiskFactor, ruleVersion string) error {
	if factors == nil {
		factors = []RiskFactor{}
	}
	encoded, err := json.Marshal(factors)
	if err != nil {
		return err
	}
	if ruleVersion == "" {
		ruleVersion = "v1"
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE transactions SET state = $3, risk_score = GREATEST(risk_score, $4),
		   risk_level = $5, confidence = $6, risk_factors = $7::jsonb, risk_rule_version = $8,
		   updated_at = now()
		 WHERE id = $1 AND merchant_id = $2 AND state NOT IN ('VERIFIED', 'REJECTED')`,
		id, merchantID, state, riskScore, riskLevel, confidence, string(encoded), ruleVersion)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}


func (s *Store) SetTransactionFingerprint(ctx context.Context, id, fingerprint string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE transactions SET fingerprint = COALESCE(fingerprint, NULLIF($2, '')) WHERE id = $1`,
		id, fingerprint)
	return err
}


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




func (s *Store) GetMessageRaw(ctx context.Context, merchantID, messageID string) ([]byte, string, time.Time, error) {
	var raw []byte
	var provider string
	var receivedAt time.Time
	err := s.pool.QueryRow(ctx,
		`SELECT raw_encrypted, provider, received_at FROM messages WHERE id = $1 AND merchant_id = $2`,
		messageID, merchantID).Scan(&raw, &provider, &receivedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", time.Time{}, ErrNotFound
	}
	return raw, provider, receivedAt, err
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
	
	
	
	authTokenTag, err := tx.Exec(ctx,
		`DELETE FROM auth_tokens WHERE expires_at < now() - interval '7 days'`)
	if err != nil {
		return result, err
	}
	
	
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
