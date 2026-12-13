package store

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ListTrustedSenders returns every trusted sender for the merchant, newest first.
//
// message_count and last_seen_at are derived from the evidence rows the messages
// actually produced rather than read from the denormalised columns on the row.
// A counter has to be incremented on every path that stores a message and
// decremented nowhere, so it drifts; the evidence table is the record. The
// columns are kept for the schema's sake and are no longer read.
func (s *Store) ListTrustedSenders(ctx context.Context, merchantID string) ([]TrustedSender, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT ts.id::text, ts.provider, ts.sender_id, ts.status, ts.source, ts.provider_confidence,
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
		 WHERE ts.merchant_id = $1
		 ORDER BY ts.provider, lower(ts.sender_id)`, merchantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	senders := []TrustedSender{}
	for rows.Next() {
		sender, err := scanTrustedSender(rows)
		if err != nil {
			return nil, err
		}
		senders = append(senders, sender)
	}
	return senders, rows.Err()
}

// TrustedSendersByAddress returns the active trusted sender rows for one
// originating address. The address is the only thing that may establish which
// provider a message came from, so the caller compares the provider it claims
// against the providers stored here.
//
// This is on the message receive path and only reads trust, so it takes the
// stored counters as they are; use ListTrustedSenders for anything shown to a
// person.
func (s *Store) TrustedSendersByAddress(ctx context.Context, merchantID, address string) ([]TrustedSender, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT ts.id::text, ts.provider, ts.sender_id, ts.status, ts.source, ts.provider_confidence,
		        COALESCE(ts.note, ''), ts.device_id::text, COALESCE(d.name, ''), ts.last_seen_at,
		        ts.message_count, ts.created_at, ts.updated_at
		 FROM trusted_senders ts
		 LEFT JOIN devices d ON d.id = ts.device_id
		 WHERE ts.merchant_id = $1 AND ts.status = 'active' AND lower(ts.sender_id) = lower($2)
		 ORDER BY ts.provider`, merchantID, strings.TrimSpace(address))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	senders := []TrustedSender{}
	for rows.Next() {
		sender, err := scanTrustedSender(rows)
		if err != nil {
			return nil, err
		}
		senders = append(senders, sender)
	}
	return senders, rows.Err()
}

// UpsertTrustedSender adds a sender or updates the metadata of an existing one.
// It reports whether a new row was created.
func (s *Store) UpsertTrustedSender(ctx context.Context, merchantID string, input TrustedSenderInput) (TrustedSender, bool, error) {
	var sender TrustedSender
	var created bool
	err := s.pool.QueryRow(ctx,
		`INSERT INTO trusted_senders (id, merchant_id, device_id, provider, sender_id, status, source, provider_confidence, note)
		 VALUES ($1, $2, $3, $4, $5, 'active', $6, $7, $8)
		 ON CONFLICT (merchant_id, provider, lower(sender_id)) DO UPDATE SET
		   status = 'active',
		   source = EXCLUDED.source,
		   provider_confidence = EXCLUDED.provider_confidence,
		   note = EXCLUDED.note,
		   device_id = COALESCE(EXCLUDED.device_id, trusted_senders.device_id),
		   updated_at = now()
		 RETURNING id::text, provider, sender_id, status, source, provider_confidence, COALESCE(note, ''),
		           device_id::text, '', last_seen_at, message_count, created_at, updated_at,
		           (xmax = 0) AS inserted`,
		uuid.NewString(), merchantID, input.DeviceID, input.Provider, strings.TrimSpace(input.SenderID),
		input.Source, input.ProviderConfidence, nullString(input.Note)).
		Scan(&sender.ID, &sender.Provider, &sender.SenderID, &sender.Status, &sender.Source,
			&sender.ProviderConfidence, &sender.Note, &sender.DeviceID, &sender.DeviceName,
			&sender.LastSeenAt, &sender.MessageCount, &sender.CreatedAt, &sender.UpdatedAt, &created)
	if err != nil {
		return TrustedSender{}, false, err
	}
	return sender, created, nil
}

// SetTrustedSenderStatus enables or disables one sender without removing it.
func (s *Store) SetTrustedSenderStatus(ctx context.Context, merchantID, id, status string) (TrustedSender, error) {
	var sender TrustedSender
	err := s.pool.QueryRow(ctx,
		`UPDATE trusted_senders SET status = $3, updated_at = now()
		 WHERE id = $1 AND merchant_id = $2
		 RETURNING id::text, provider, sender_id, status, source, provider_confidence, COALESCE(note, ''),
		           device_id::text, '', last_seen_at, message_count, created_at, updated_at`,
		id, merchantID, status).
		Scan(&sender.ID, &sender.Provider, &sender.SenderID, &sender.Status, &sender.Source,
			&sender.ProviderConfidence, &sender.Note, &sender.DeviceID, &sender.DeviceName,
			&sender.LastSeenAt, &sender.MessageCount, &sender.CreatedAt, &sender.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return TrustedSender{}, ErrNotFound
	}
	return sender, err
}

// DeleteTrustedSender removes one sender from the trusted list.
func (s *Store) DeleteTrustedSender(ctx context.Context, merchantID, id string) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM trusted_senders WHERE id = $1 AND merchant_id = $2`, id, merchantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CountTrustedSenders returns the total and the active trusted sender counts.
func (s *Store) CountTrustedSenders(ctx context.Context, merchantID string) (int64, int64, error) {
	var total, active int64
	err := s.pool.QueryRow(ctx,
		`SELECT count(*), count(*) FILTER (WHERE status = 'active')
		 FROM trusted_senders WHERE merchant_id = $1`, merchantID).Scan(&total, &active)
	return total, active, err
}

// SenderKey identifies one trusted sender by provider and address.
type SenderKey struct {
	Provider string
	SenderID string
}

// DisableTrustedSendersNotIn disables the active senders that this device added
// and that are not in the keep list. Rows are disabled rather than deleted so
// the change stays visible in the history. Senders added by a server
// administrator, and senders added by another device, are left alone.
func (s *Store) DisableTrustedSendersNotIn(ctx context.Context, merchantID, deviceID string, keep []SenderKey) (int64, error) {
	providers := make([]string, 0, len(keep))
	senders := make([]string, 0, len(keep))
	for _, key := range keep {
		providers = append(providers, strings.ToLower(key.Provider))
		senders = append(senders, strings.ToLower(key.SenderID))
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE trusted_senders SET status = 'disabled', updated_at = now()
		 WHERE merchant_id = $1 AND device_id = $2 AND status = 'active' AND source <> 'server_admin'
		   AND NOT EXISTS (
		     SELECT 1 FROM unnest($3::text[], $4::text[]) AS kept(provider, sender_id)
		     WHERE lower(trusted_senders.provider) = kept.provider
		       AND lower(trusted_senders.sender_id) = kept.sender_id)`,
		merchantID, deviceID, providers, senders)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// BumpDeviceConfigVersion increments and returns the device configuration
// version. Evidence rows record the version that produced them.
func (s *Store) BumpDeviceConfigVersion(ctx context.Context, deviceID string) (int, error) {
	var version int
	err := s.pool.QueryRow(ctx,
		`UPDATE devices SET config_version = config_version + 1, last_seen_at = now()
		 WHERE id = $1 RETURNING config_version`, deviceID).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return version, err
}

// BumpDeviceConfigVersionIfNeeded reconciles the configuration version a device
// reports with the server. The server value wins: a device that reports a lower
// version is behind, not authoritative. It returns the current version.
func (s *Store) BumpDeviceConfigVersionIfNeeded(ctx context.Context, deviceID string, reported *int) (int, error) {
	var version int
	err := s.pool.QueryRow(ctx,
		`UPDATE devices
		 SET config_version = GREATEST(config_version, COALESCE($2, 0))
		 WHERE id = $1
		 RETURNING config_version`, deviceID, reported).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return version, err
}

// SetDeviceMonitorState updates the monitoring flag mirrored from the phone.
func (s *Store) SetDeviceMonitorState(ctx context.Context, deviceID string, enabled bool, appVersion string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE devices SET monitoring_enabled = $2, app_version = COALESCE(NULLIF($3, ''), app_version)
		 WHERE id = $1`, deviceID, enabled, strings.TrimSpace(appVersion))
	return err
}

func scanTrustedSender(row pgx.Row) (TrustedSender, error) {
	var sender TrustedSender
	err := row.Scan(&sender.ID, &sender.Provider, &sender.SenderID, &sender.Status, &sender.Source,
		&sender.ProviderConfidence, &sender.Note, &sender.DeviceID, &sender.DeviceName,
		&sender.LastSeenAt, &sender.MessageCount, &sender.CreatedAt, &sender.UpdatedAt)
	return sender, err
}
