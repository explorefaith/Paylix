package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// evidenceSelect is the shared projection for evidence rows. Device and message
// identifiers are joined so the dashboard can show which phone produced a claim.
const evidenceSelect = `SELECT e.id::text, e.provider, e.sender_address, COALESCE(e.trx_id, ''),
	COALESCE(e.amount_paisa, 0), COALESCE(e.payer_number, ''), e.reference,
	e.occurred_at, e.received_at, COALESCE(e.fingerprint, ''), COALESCE(e.config_version, 0),
	e.device_signature_verified, e.sender_trusted, e.address_provider_match,
	e.parse_status, COALESCE(e.rejection_reason, ''), e.risk_score, e.risk_level, e.confidence, e.state,
	e.device_id::text, COALESCE(d.name, ''), e.transaction_id::text, e.message_id::text,
	e.created_at, e.delete_after
	FROM sms_evidence e
	LEFT JOIN devices d ON d.id = e.device_id`

// SaveEvidence stores one device claim. A repeated fingerprint is not stored
// twice: the existing row is returned and created is false, so the caller can
// raise a duplicate fraud event.
func (s *Store) SaveEvidence(ctx context.Context, input EvidenceInput) (Evidence, bool, error) {
	input.State = defaultState(input.State)
	input.RiskLevel = defaultRisk(input.RiskLevel)
	input.Confidence = defaultConfidence(input.Confidence)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Evidence{}, false, err
	}
	defer tx.Rollback(ctx)

	var evidence Evidence
	err = tx.QueryRow(ctx,
		`INSERT INTO sms_evidence (id, merchant_id, device_id, message_id, provider, sender_address,
		   trx_id, amount_paisa, payer_number, reference, occurred_at, received_at, fingerprint,
		   config_version, device_signature_verified, sender_trusted, address_provider_match,
		   parse_status, rejection_reason, risk_score, risk_level, confidence, state, delete_after)
		 VALUES ($1,$2,NULLIF($3,'')::uuid,NULLIF($4,'')::uuid,$5,$6,NULLIF($7,''),NULLIF($8,0),NULLIF($9,''),
		   $10,$11,$12,NULLIF($13,''),NULLIF($14,0),$15,$16,$17,$18,NULLIF($19,''),$20,$21,$22,$23,$24)
		 ON CONFLICT (merchant_id, fingerprint) WHERE fingerprint IS NOT NULL DO NOTHING
		 RETURNING id::text`,
		input.ID, input.MerchantID, input.DeviceID, input.MessageID, input.Provider, input.SenderAddress,
		input.TrxID, input.AmountPaisa, input.PayerNumber, input.Reference, input.OccurredAt, input.ReceivedAt,
		input.Fingerprint, input.ConfigVersion, input.DeviceSignatureVerified, input.SenderTrusted,
		input.AddressProviderMatch, input.ParseStatus, input.RejectionReason, input.RiskScore,
		input.RiskLevel, input.Confidence, input.State, input.DeleteAfter).Scan(&evidence.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		existing, err := s.evidenceByFingerprint(ctx, tx, input.MerchantID, input.Fingerprint)
		if err != nil {
			return Evidence{}, false, err
		}
		if err := tx.Commit(ctx); err != nil {
			return Evidence{}, false, err
		}
		return existing, false, nil
	}
	if err != nil {
		return Evidence{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Evidence{}, false, err
	}
	full, err := s.GetEvidence(ctx, input.MerchantID, evidence.ID)
	if err != nil {
		return Evidence{}, false, err
	}
	return full, true, nil
}

// UpdateEvidenceDecision records the server-side verdict on one evidence row.
func (s *Store) UpdateEvidenceDecision(ctx context.Context, id, state, riskLevel, confidence, rejectionReason string, riskScore int) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE sms_evidence SET state = $2, risk_level = $3, confidence = $4,
		   rejection_reason = NULLIF($5, ''), risk_score = $6
		 WHERE id = $1`, id, state, riskLevel, confidence, rejectionReason, riskScore)
	return err
}

// AttachEvidenceTransaction links evidence to the transaction it produced.
func (s *Store) AttachEvidenceTransaction(ctx context.Context, evidenceID, transactionID string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE sms_evidence SET transaction_id = NULLIF($2, '')::uuid WHERE id = $1`, evidenceID, transactionID)
	return err
}

// GetEvidence returns one evidence row for the merchant.
func (s *Store) GetEvidence(ctx context.Context, merchantID, id string) (Evidence, error) {
	var evidence Evidence
	err := s.pool.QueryRow(ctx, evidenceSelect+` WHERE e.id = $1 AND e.merchant_id = $2`, id, merchantID).
		Scan(evidenceScanTargets(&evidence)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Evidence{}, ErrNotFound
	}
	return evidence, err
}

// ListEvidenceForTransaction returns the evidence rows behind one transaction.
func (s *Store) ListEvidenceForTransaction(ctx context.Context, merchantID, transactionID string) ([]Evidence, error) {
	return s.queryEvidence(ctx, evidenceSelect+
		` WHERE e.merchant_id = $1 AND e.transaction_id = $2 ORDER BY e.created_at DESC`, merchantID, transactionID)
}

// ListEvidence returns recent evidence, optionally filtered by state, parse
// status or originating address. An empty filter means no filter; the sender
// match is case-insensitive because provider addresses are not case-stable.
func (s *Store) ListEvidence(ctx context.Context, merchantID, state, parseStatus, sender string, limit int) ([]Evidence, error) {
	return s.queryEvidence(ctx, evidenceSelect+
		` WHERE e.merchant_id = $1 AND ($2 = '' OR e.state = $2) AND ($3 = '' OR e.parse_status = $3)
		  AND ($4 = '' OR lower(e.sender_address) = lower($4))
		  ORDER BY e.created_at DESC LIMIT $5`, merchantID, state, parseStatus, sender, limit)
}

// ListDeviceEvidence returns the latest evidence produced by one device.
func (s *Store) ListDeviceEvidence(ctx context.Context, merchantID, deviceID string, limit int) ([]Evidence, error) {
	return s.queryEvidence(ctx, evidenceSelect+
		` WHERE e.merchant_id = $1 AND e.device_id = $2 ORDER BY e.created_at DESC LIMIT $3`,
		merchantID, deviceID, limit)
}

// FindEvidenceByFingerprint returns the evidence row for a fingerprint, if any.
func (s *Store) FindEvidenceByFingerprint(ctx context.Context, merchantID, fingerprint string) (Evidence, error) {
	var evidence Evidence
	err := s.pool.QueryRow(ctx, evidenceSelect+
		` WHERE e.merchant_id = $1 AND e.fingerprint = $2`, merchantID, fingerprint).
		Scan(evidenceScanTargets(&evidence)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Evidence{}, ErrNotFound
	}
	return evidence, err
}

func (s *Store) queryEvidence(ctx context.Context, query string, args ...any) ([]Evidence, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Evidence{}
	for rows.Next() {
		var evidence Evidence
		if err := rows.Scan(evidenceScanTargets(&evidence)...); err != nil {
			return nil, err
		}
		items = append(items, evidence)
	}
	return items, rows.Err()
}

func (s *Store) evidenceByFingerprint(ctx context.Context, tx pgx.Tx, merchantID, fingerprint string) (Evidence, error) {
	row := tx.QueryRow(ctx,
		`SELECT e.id::text, e.provider, e.sender_address, COALESCE(e.trx_id, ''),
			COALESCE(e.amount_paisa, 0), COALESCE(e.payer_number, ''), e.reference,
			e.occurred_at, e.received_at, COALESCE(e.fingerprint, ''), COALESCE(e.config_version, 0),
			e.device_signature_verified, e.sender_trusted, e.address_provider_match,
			e.parse_status, COALESCE(e.rejection_reason, ''), e.risk_score, e.risk_level, e.confidence, e.state,
			e.device_id::text, '', e.transaction_id::text, e.message_id::text,
			e.created_at, e.delete_after
		 FROM sms_evidence e WHERE e.merchant_id = $1 AND e.fingerprint = $2`, merchantID, fingerprint)
	var evidence Evidence
	if err := row.Scan(evidenceScanTargets(&evidence)...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Evidence{}, ErrNotFound
		}
		return Evidence{}, err
	}
	return evidence, nil
}

func evidenceScanTargets(e *Evidence) []any {
	return []any{&e.ID, &e.Provider, &e.SenderAddress, &e.TrxID, &e.AmountPaisa, &e.PayerNumber,
		&e.Reference, &e.OccurredAt, &e.ReceivedAt, &e.Fingerprint, &e.ConfigVersion,
		&e.DeviceSignatureVerified, &e.SenderTrusted, &e.AddressProviderMatch, &e.ParseStatus,
		&e.RejectionReason, &e.RiskScore, &e.RiskLevel, &e.Confidence, &e.State,
		&e.DeviceID, &e.DeviceName, &e.TransactionID, &e.MessageID, &e.CreatedAt, &e.DeleteAfter}
}
