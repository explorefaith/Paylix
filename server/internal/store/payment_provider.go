package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)


type MerchantProvider struct {
	ID             string         `json:"id"`
	MerchantID     string         `json:"merchant_id"`
	Provider       string         `json:"provider"`
	DisplayName    string         `json:"display_name"`
	Enabled        bool           `json:"enabled"`
	ParserVersion  string         `json:"parser_version"`
	Config         map[string]any `json:"config"`
	LastTestedAt   *time.Time     `json:"last_tested_at"`
	LastTestStatus string         `json:"last_test_status"`
	LastTestDetail map[string]any `json:"last_test_detail"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`

	TrustedSenderCount  int        `json:"trusted_sender_count"`
	TrustedSenderActive int        `json:"trusted_sender_active"`
	TransactionCount    int64      `json:"transaction_count"`
	LastActivityAt      *time.Time `json:"last_activity_at"`
	Status              string     `json:"status"`
}


type ProviderCatalogEntry = ProviderInfo

func (s *Store) ListMerchantProviders(ctx context.Context, merchantID string) ([]MerchantProvider, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT mp.id::text, mp.merchant_id::text, mp.provider, mp.display_name, mp.enabled,
		       mp.parser_version, mp.config, mp.last_tested_at, COALESCE(mp.last_test_status, ''),
		       mp.last_test_detail, mp.created_at, mp.updated_at,
		       COALESCE(ts.total, 0), COALESCE(ts.active, 0),
		       COALESCE(tx.count, 0), tx.last_activity
		FROM merchant_providers mp
		LEFT JOIN (
			SELECT merchant_id, provider, count(*)::int AS total,
			       count(*) FILTER (WHERE status = 'active')::int AS active
			FROM trusted_senders
			GROUP BY merchant_id, provider
		) ts ON ts.merchant_id = mp.merchant_id AND ts.provider = mp.provider
		LEFT JOIN (
			SELECT merchant_id, provider, count(*)::bigint AS count, max(created_at) AS last_activity
			FROM transactions
			GROUP BY merchant_id, provider
		) tx ON tx.merchant_id = mp.merchant_id AND tx.provider = mp.provider
		WHERE mp.merchant_id = $1
		ORDER BY mp.created_at, mp.provider`, merchantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []MerchantProvider{}
	for rows.Next() {
		item, err := scanMerchantProvider(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetMerchantProvider(ctx context.Context, merchantID, provider string) (MerchantProvider, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT mp.id::text, mp.merchant_id::text, mp.provider, mp.display_name, mp.enabled,
		       mp.parser_version, mp.config, mp.last_tested_at, COALESCE(mp.last_test_status, ''),
		       mp.last_test_detail, mp.created_at, mp.updated_at,
		       COALESCE(ts.total, 0), COALESCE(ts.active, 0),
		       COALESCE(tx.count, 0), tx.last_activity
		FROM merchant_providers mp
		LEFT JOIN (
			SELECT merchant_id, provider, count(*)::int AS total,
			       count(*) FILTER (WHERE status = 'active')::int AS active
			FROM trusted_senders
			GROUP BY merchant_id, provider
		) ts ON ts.merchant_id = mp.merchant_id AND ts.provider = mp.provider
		LEFT JOIN (
			SELECT merchant_id, provider, count(*)::bigint AS count, max(created_at) AS last_activity
			FROM transactions
			GROUP BY merchant_id, provider
		) tx ON tx.merchant_id = mp.merchant_id AND tx.provider = mp.provider
		WHERE mp.merchant_id = $1 AND mp.provider = $2`, merchantID, provider)
	if err != nil {
		return MerchantProvider{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return MerchantProvider{}, ErrNotFound
	}
	item, err := scanMerchantProvider(rows)
	if err != nil {
		return MerchantProvider{}, err
	}
	return item, rows.Err()
}

func (s *Store) AddMerchantProvider(ctx context.Context, merchantID, provider, displayName string) (MerchantProvider, bool, error) {
	if displayName == "" {
		info, err := s.GetProvider(ctx, provider)
		if err != nil {
			return MerchantProvider{}, false, err
		}
		displayName = info.DisplayName
	}
	var id string
	var created bool
	err := s.pool.QueryRow(ctx, `
		INSERT INTO merchant_providers (id, merchant_id, provider, display_name)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (merchant_id, provider) DO NOTHING
		RETURNING id::text, (xmax = 0) AS inserted`,
		uuid.NewString(), merchantID, provider, displayName).Scan(&id, &created)
	if errors.Is(err, pgx.ErrNoRows) {
		
		item, getErr := s.GetMerchantProvider(ctx, merchantID, provider)
		return item, false, getErr
	}
	if err != nil {
		return MerchantProvider{}, false, err
	}
	item, err := s.GetMerchantProvider(ctx, merchantID, provider)
	return item, created, err
}

func (s *Store) SetMerchantProviderEnabled(ctx context.Context, merchantID, provider string, enabled bool) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE merchant_providers
		SET enabled = $3, updated_at = now()
		WHERE merchant_id = $1 AND provider = $2`, merchantID, provider, enabled)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) UpdateMerchantProvider(ctx context.Context, merchantID, provider, displayName string, config map[string]any) error {
	var encoded []byte
	if config != nil {
		b, err := json.Marshal(config)
		if err != nil {
			return err
		}
		encoded = b
	}
	display := displayName
	if display == "" {
		display = displayName
	}
	var configArg any
	if encoded != nil {
		configArg = string(encoded)
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE merchant_providers
		SET display_name = COALESCE(NULLIF($3, ''), display_name),
		    config = COALESCE($4::jsonb, config),
		    updated_at = now()
		WHERE merchant_id = $1 AND provider = $2`, merchantID, provider, display, configArg)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) RecordMerchantProviderTest(ctx context.Context, merchantID, provider, status string, detail map[string]any) error {
	encoded := []byte("{}")
	if detail != nil {
		b, err := json.Marshal(detail)
		if err != nil {
			return err
		}
		encoded = b
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE merchant_providers
		SET last_tested_at = now(),
		    last_test_status = $3,
		    last_test_detail = $4::jsonb,
		    updated_at = now()
		WHERE merchant_id = $1 AND provider = $2`, merchantID, provider, status, string(encoded))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListTrustedSendersByProvider(ctx context.Context, merchantID, provider string) ([]TrustedSender, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ts.id::text, ts.provider, ts.sender_id, ts.status, ts.source, ts.provider_confidence,
		       COALESCE(ts.note, ''), ts.device_id::text, COALESCE(d.name, ''), produced.last_seen_at,
		       produced.message_count, ts.created_at, ts.updated_at
		FROM trusted_senders ts
		LEFT JOIN devices d ON d.id = ts.device_id
		LEFT JOIN LATERAL (
			SELECT count(*)::int AS message_count, max(e.received_at) AS last_seen_at
			FROM sms_evidence e
			WHERE e.merchant_id = ts.merchant_id
			  AND e.provider = ts.provider
			  AND lower(e.sender_address) = lower(ts.sender_id)
		) produced ON TRUE
		WHERE ts.merchant_id = $1 AND ts.provider = $2
		ORDER BY lower(ts.sender_id)`, merchantID, provider)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []TrustedSender{}
	for rows.Next() {
		sender, err := scanTrustedSender(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, sender)
	}
	return items, rows.Err()
}

func (s *Store) GetTrustedSender(ctx context.Context, merchantID, id string) (TrustedSender, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ts.id::text, ts.provider, ts.sender_id, ts.status, ts.source, ts.provider_confidence,
		       COALESCE(ts.note, ''), ts.device_id::text, COALESCE(d.name, ''), produced.last_seen_at,
		       produced.message_count, ts.created_at, ts.updated_at
		FROM trusted_senders ts
		LEFT JOIN devices d ON d.id = ts.device_id
		LEFT JOIN LATERAL (
			SELECT count(*)::int AS message_count, max(e.received_at) AS last_seen_at
			FROM sms_evidence e
			WHERE e.merchant_id = ts.merchant_id
			  AND e.provider = ts.provider
			  AND lower(e.sender_address) = lower(ts.sender_id)
		) produced ON TRUE
		WHERE ts.merchant_id = $1 AND ts.id = $2::uuid`, merchantID, id)
	if err != nil {
		return TrustedSender{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return TrustedSender{}, ErrNotFound
	}
	sender, err := scanTrustedSender(rows)
	if err != nil {
		return TrustedSender{}, err
	}
	return sender, rows.Err()
}

func (s *Store) UpdateTrustedSender(ctx context.Context, merchantID, id, senderID, note string) (TrustedSender, error) {
	senderID = strings.TrimSpace(senderID)
	if senderID == "" {
		return TrustedSender{}, errors.New("sender_id is required")
	}
	var sender TrustedSender
	err := s.pool.QueryRow(ctx, `
		UPDATE trusted_senders
		SET sender_id = $3, note = $4, updated_at = now()
		WHERE id = $1 AND merchant_id = $2
		RETURNING id::text, provider, sender_id, status, source, provider_confidence, COALESCE(note, ''),
		          device_id::text, '', last_seen_at, message_count, created_at, updated_at`,
		id, merchantID, senderID, nullString(note)).Scan(
		&sender.ID, &sender.Provider, &sender.SenderID, &sender.Status, &sender.Source,
		&sender.ProviderConfidence, &sender.Note, &sender.DeviceID, &sender.DeviceName,
		&sender.LastSeenAt, &sender.MessageCount, &sender.CreatedAt, &sender.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return TrustedSender{}, ErrNotFound
	}
	if err != nil {
		return TrustedSender{}, err
	}
	
	full, err := s.GetTrustedSender(ctx, merchantID, id)
	if err == nil {
		sender = full
	}
	return sender, err
}

func (s *Store) ListProviderActivity(ctx context.Context, merchantID, provider string, limit int) ([]AuditEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, actor_type, COALESCE(actor_id, ''), action, subject_type, COALESCE(subject_id, ''),
		       detail, created_at
		FROM audit_logs
		WHERE merchant_id = $1
		  AND (
		    (subject_type = 'provider' AND subject_id = $2)
		    OR (subject_type = 'trusted_sender' AND detail->>'provider' = $2)
		  )
		ORDER BY created_at DESC, id DESC
		LIMIT $3`, merchantID, provider, limit)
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

func scanMerchantProvider(row pgx.Row) (MerchantProvider, error) {
	var item MerchantProvider
	var configBytes, detailBytes []byte
	var lastTested *time.Time
	var lastActivity *time.Time
	err := row.Scan(&item.ID, &item.MerchantID, &item.Provider, &item.DisplayName, &item.Enabled,
		&item.ParserVersion, &configBytes, &lastTested, &item.LastTestStatus,
		&detailBytes, &item.CreatedAt, &item.UpdatedAt,
		&item.TrustedSenderCount, &item.TrustedSenderActive,
		&item.TransactionCount, &lastActivity)
	if err != nil {
		return MerchantProvider{}, err
	}
	item.LastTestedAt = lastTested
	item.LastActivityAt = lastActivity
	item.Config = map[string]any{}
	if len(configBytes) > 0 {
		_ = json.Unmarshal(configBytes, &item.Config)
	}
	item.LastTestDetail = map[string]any{}
	if len(detailBytes) > 0 {
		_ = json.Unmarshal(detailBytes, &item.LastTestDetail)
	}
	
	if !item.Enabled {
		item.Status = "inactive"
	} else if item.TrustedSenderActive == 0 {
		item.Status = "setup_required"
	} else if item.LastTestStatus == "failure" {
		item.Status = "needs_attention"
	} else {
		item.Status = "active"
	}
	return item, nil
}
