package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
)

const fraudEventColumns = `id::text, kind, severity, risk_score, confidence,
	transaction_id::text, evidence_id::text, COALESCE(order_id, ''), COALESCE(provider, ''),
	COALESCE(identifier_masked, ''), detail, state, created_at, resolved_at,
	COALESCE(resolution_note, ''), COALESCE(resolution_actor, '')`




func (s *Store) RecordFraudEvent(ctx context.Context, input FraudEventInput) (FraudEvent, bool, error) {
	detail := input.Detail
	if detail == nil {
		detail = map[string]any{}
	}
	encoded, err := json.Marshal(detail)
	if err != nil {
		return FraudEvent{}, false, err
	}
	var event FraudEvent
	err = s.pool.QueryRow(ctx,
		`INSERT INTO fraud_events (merchant_id, kind, severity, risk_score, confidence,
		   transaction_id, evidence_id, order_id, provider, identifier_hash, identifier_masked, detail)
		 VALUES ($1,$2,$3,$4,$5,NULLIF($6,'')::uuid,NULLIF($7,'')::uuid,NULLIF($8,''),NULLIF($9,''),
		   NULLIF($10,''),NULLIF($11,''),$12)
		 ON CONFLICT (merchant_id, kind,
		   COALESCE(transaction_id, '00000000-0000-0000-0000-000000000000'::uuid),
		   COALESCE(order_id, '')) DO NOTHING
		 RETURNING `+fraudEventColumns,
		input.MerchantID, input.Kind, input.Severity, input.RiskScore, input.Confidence,
		input.TransactionID, input.EvidenceID, input.OrderID, input.Provider,
		input.IdentifierHash, input.IdentifierMasked, encoded).Scan(fraudEventScanTargets(&event)...)
	if errors.Is(err, pgx.ErrNoRows) {
		existing, err := s.fraudEventByKey(ctx, input)
		if err != nil {
			return FraudEvent{}, false, err
		}
		return existing, false, nil
	}
	if err != nil {
		return FraudEvent{}, false, err
	}
	return event, true, nil
}



func (s *Store) ListFraudEvents(ctx context.Context, merchantID, kind, state string, limit int) ([]FraudEvent, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+fraudEventColumns+` FROM fraud_events
		 WHERE merchant_id = $1 AND ($2 = '' OR kind = $2) AND ($3 = '' OR state = $3)
		 ORDER BY created_at DESC LIMIT $4`, merchantID, kind, state, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []FraudEvent{}
	for rows.Next() {
		var event FraudEvent
		if err := rows.Scan(fraudEventScanTargets(&event)...); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}



func (s *Store) ListFraudEventsForTransaction(ctx context.Context, merchantID, transactionID string, limit int) ([]FraudEvent, error) {
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	rows, err := s.pool.Query(ctx,
		`SELECT `+fraudEventColumns+` FROM fraud_events
		 WHERE merchant_id = $1 AND transaction_id = $2
		 ORDER BY created_at DESC, id DESC LIMIT $3`, merchantID, transactionID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []FraudEvent{}
	for rows.Next() {
		var event FraudEvent
		if err := rows.Scan(fraudEventScanTargets(&event)...); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}



func (s *Store) ResolveFraudEvent(ctx context.Context, merchantID, id, state, note, actor string) (FraudEvent, error) {
	var event FraudEvent
	err := s.pool.QueryRow(ctx,
		`UPDATE fraud_events SET state = $3, resolved_at = now(), resolution_note = NULLIF($4, ''),
		   resolution_actor = NULLIF($5, '')
		 WHERE id = $1 AND merchant_id = $2 AND state = 'open'
		 RETURNING `+fraudEventColumns,
		id, merchantID, state, note, actor).Scan(fraudEventScanTargets(&event)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return FraudEvent{}, ErrNotFound
	}
	return event, err
}

func (s *Store) fraudEventByKey(ctx context.Context, input FraudEventInput) (FraudEvent, error) {
	var event FraudEvent
	err := s.pool.QueryRow(ctx,
		`SELECT `+fraudEventColumns+` FROM fraud_events
		 WHERE merchant_id = $1 AND kind = $2
		   AND COALESCE(transaction_id, '00000000-0000-0000-0000-000000000000'::uuid) = COALESCE(NULLIF($3,'')::uuid, '00000000-0000-0000-0000-000000000000'::uuid)
		   AND COALESCE(order_id, '') = COALESCE($4, '')`,
		input.MerchantID, input.Kind, input.TransactionID, input.OrderID).Scan(fraudEventScanTargets(&event)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return FraudEvent{}, ErrNotFound
	}
	return event, err
}

func fraudEventScanTargets(e *FraudEvent) []any {
	return []any{&e.ID, &e.Kind, &e.Severity, &e.RiskScore, &e.Confidence,
		&e.TransactionID, &e.EvidenceID, &e.OrderID, &e.Provider,
		&e.IdentifierMasked, &e.Detail, &e.State, &e.CreatedAt, &e.ResolvedAt,
		&e.ResolutionNote, &e.ResolutionActor}
}
