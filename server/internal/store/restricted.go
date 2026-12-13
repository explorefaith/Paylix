package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const restrictedColumns = `id::text, kind, value_masked, reason, severity, source_event_id::text,
	created_at, lifted_at, COALESCE(lifted_by, ''), COALESCE(lift_note, '')`

// IsIdentifierRestricted reports whether an identifier is currently restricted
// for this merchant. An identifier whose restriction was lifted is not.
func (s *Store) IsIdentifierRestricted(ctx context.Context, merchantID, kind, valueHash string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM restricted_identifiers
		 WHERE merchant_id = $1 AND kind = $2 AND value_hash = $3 AND lifted_at IS NULL)`,
		merchantID, kind, valueHash).Scan(&exists)
	return exists, err
}

// RestrictIdentifier restricts a payer identifier. Only a keyed hash and a
// masked display form are stored. A repeated restriction for the same value
// updates the reason instead of adding a row.
func (s *Store) RestrictIdentifier(ctx context.Context, merchantID, kind, valueHash, masked, reason, severity, sourceEventID string) (RestrictedIdentifier, error) {
	var identifier RestrictedIdentifier
	err := s.pool.QueryRow(ctx,
		`INSERT INTO restricted_identifiers (merchant_id, kind, value_hash, value_masked, reason, severity, source_event_id)
		 VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,'')::uuid)
		 ON CONFLICT (merchant_id, kind, value_hash) DO UPDATE SET
		   reason = EXCLUDED.reason,
		   severity = EXCLUDED.severity,
		   value_masked = EXCLUDED.value_masked,
		   source_event_id = COALESCE(EXCLUDED.source_event_id, restricted_identifiers.source_event_id),
		   lifted_at = NULL, lifted_by = NULL, lift_note = NULL
		 RETURNING `+restrictedColumns,
		merchantID, kind, valueHash, masked, reason, severity, sourceEventID).
		Scan(restrictedScanTargets(&identifier)...)
	if err != nil {
		return RestrictedIdentifier{}, err
	}
	return identifier, nil
}

// ListRestrictedIdentifiers returns restricted identifiers. By default only the
// active ones are returned.
func (s *Store) ListRestrictedIdentifiers(ctx context.Context, merchantID string, includeLifted bool, limit int) ([]RestrictedIdentifier, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+restrictedColumns+` FROM restricted_identifiers
		 WHERE merchant_id = $1 AND ($2 OR lifted_at IS NULL)
		 ORDER BY created_at DESC LIMIT $3`, merchantID, includeLifted, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RestrictedIdentifier{}
	for rows.Next() {
		var identifier RestrictedIdentifier
		if err := rows.Scan(restrictedScanTargets(&identifier)...); err != nil {
			return nil, err
		}
		items = append(items, identifier)
	}
	return items, rows.Err()
}

// LiftRestriction removes a restriction so the identifier can be matched again.
// The lift is recorded with the actor and the note.
func (s *Store) LiftRestriction(ctx context.Context, merchantID, id, actor, note string) (RestrictedIdentifier, error) {
	var identifier RestrictedIdentifier
	err := s.pool.QueryRow(ctx,
		`UPDATE restricted_identifiers SET lifted_at = now(), lifted_by = NULLIF($3, ''), lift_note = NULLIF($4, '')
		 WHERE id = $1 AND merchant_id = $2 AND lifted_at IS NULL
		 RETURNING `+restrictedColumns,
		id, merchantID, actor, note).Scan(restrictedScanTargets(&identifier)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return RestrictedIdentifier{}, ErrNotFound
	}
	return identifier, err
}

func restrictedScanTargets(r *RestrictedIdentifier) []any {
	return []any{&r.ID, &r.Kind, &r.ValueMasked, &r.Reason, &r.Severity, &r.SourceEventID,
		&r.CreatedAt, &r.LiftedAt, &r.LiftedBy, &r.LiftNote}
}
