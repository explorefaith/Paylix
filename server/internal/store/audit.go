package store

import (
	"context"
	"encoding/json"
)




func (s *Store) RecordAudit(ctx context.Context, input AuditInput) error {
	detail := input.Detail
	if detail == nil {
		detail = map[string]any{}
	}
	encoded, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx,
		`INSERT INTO audit_logs (merchant_id, actor_type, actor_id, action, subject_type, subject_id, detail)
		 VALUES (NULLIF($1, '')::uuid, $2, NULLIF($3, ''), $4, $5, NULLIF($6, ''), $7)`,
		input.MerchantID, input.ActorType, input.ActorID, input.Action, input.SubjectType, input.SubjectID, encoded)
	return err
}


func (s *Store) ListAuditForSubject(ctx context.Context, merchantID, subjectType, subjectID string, limit int) ([]AuditEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, actor_type, COALESCE(actor_id, ''), action, subject_type, COALESCE(subject_id, ''), detail, created_at
		 FROM audit_logs
		 WHERE merchant_id = $1 AND subject_type = $2 AND subject_id = $3
		 ORDER BY created_at DESC, id DESC LIMIT $4`, merchantID, subjectType, subjectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := []AuditEntry{}
	for rows.Next() {
		var entry AuditEntry
		var detail []byte
		if err := rows.Scan(&entry.ID, &entry.ActorType, &entry.ActorID, &entry.Action,
			&entry.SubjectType, &entry.SubjectID, &detail, &entry.CreatedAt); err != nil {
			return nil, err
		}
		if len(detail) > 0 {
			entry.Detail = map[string]any{}
			if err := json.Unmarshal(detail, &entry.Detail); err != nil {
				entry.Detail = nil
			}
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}



func (s *Store) ListAudit(ctx context.Context, merchantID, subjectType string, limit int) ([]AuditEntry, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, actor_type, COALESCE(actor_id, ''), action, subject_type, COALESCE(subject_id, ''), detail, created_at
		 FROM audit_logs
		 WHERE merchant_id = $1 AND ($2 = '' OR subject_type = $2)
		 ORDER BY created_at DESC LIMIT $3`, merchantID, subjectType, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := []AuditEntry{}
	for rows.Next() {
		var entry AuditEntry
		var detail []byte
		if err := rows.Scan(&entry.ID, &entry.ActorType, &entry.ActorID, &entry.Action,
			&entry.SubjectType, &entry.SubjectID, &detail, &entry.CreatedAt); err != nil {
			return nil, err
		}
		if len(detail) > 0 {
			entry.Detail = map[string]any{}
			if err := json.Unmarshal(detail, &entry.Detail); err != nil {
				entry.Detail = nil
			}
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}
