package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Store) CreatePairingCode(ctx context.Context, merchantID string, codeHash []byte, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO pairing_codes (merchant_id, code_hash, expires_at) VALUES ($1, $2, $3)`,
		merchantID, codeHash, expiresAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrConflict
	}
	return err
}

func (s *Store) ConsumePairingCode(ctx context.Context, codeHash []byte) (string, error) {
	var merchantID string
	err := s.pool.QueryRow(ctx,
		`UPDATE pairing_codes SET used_at = now()
		 WHERE code_hash = $1 AND used_at IS NULL AND expires_at > now()
		 RETURNING merchant_id::text`, codeHash).Scan(&merchantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return merchantID, err
}

func (s *Store) CreateDevice(ctx context.Context, merchantID, name string, secretEncrypted []byte) (Device, error) {
	var device Device
	err := s.pool.QueryRow(ctx,
		`INSERT INTO devices (id, merchant_id, name, secret_encrypted)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id::text, name, platform, COALESCE(app_version, ''), config_version, monitoring_enabled,
		           last_seen_at, last_heartbeat_at, revoked_at, created_at, 0`,
		uuid.NewString(), merchantID, name, secretEncrypted).
		Scan(deviceScanTargets(&device)...)
	return device, err
}

func (s *Store) DeviceAuthByID(ctx context.Context, id string) (DeviceAuth, error) {
	var device DeviceAuth
	var appVersion string
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, merchant_id::text, secret_encrypted, config_version, monitoring_enabled, revoked_at
		 FROM devices WHERE id = $1`,
		id).Scan(&device.ID, &device.MerchantID, &device.SecretEncrypted, &device.ConfigVersion,
		&device.MonitoringEnabled, &device.RevokedAt)
	_ = appVersion
	if errors.Is(err, pgx.ErrNoRows) {
		return DeviceAuth{}, ErrNotFound
	}
	return device, err
}

// ListDevices returns the merchant's devices with their trusted sender count.
func (s *Store) ListDevices(ctx context.Context, merchantID string) ([]Device, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT d.id::text, d.name, d.platform, COALESCE(d.app_version, ''), d.config_version,
		        d.monitoring_enabled, d.last_seen_at, d.last_heartbeat_at, d.revoked_at, d.created_at,
		        (SELECT count(*) FROM trusted_senders ts WHERE ts.merchant_id = d.merchant_id AND ts.status = 'active')
		 FROM devices d WHERE d.merchant_id = $1 ORDER BY d.created_at DESC`, merchantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	devices := []Device{}
	for rows.Next() {
		var device Device
		if err := rows.Scan(deviceScanTargets(&device)...); err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}
	return devices, rows.Err()
}

// GetDevice returns one device owned by the merchant.
func (s *Store) GetDevice(ctx context.Context, merchantID, id string) (Device, error) {
	var device Device
	err := s.pool.QueryRow(ctx,
		`SELECT d.id::text, d.name, d.platform, COALESCE(d.app_version, ''), d.config_version,
		        d.monitoring_enabled, d.last_seen_at, d.last_heartbeat_at, d.revoked_at, d.created_at,
		        (SELECT count(*) FROM trusted_senders ts WHERE ts.merchant_id = d.merchant_id AND ts.status = 'active')
		 FROM devices d WHERE d.merchant_id = $1 AND d.id = $2`, merchantID, id).
		Scan(deviceScanTargets(&device)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	return device, err
}

func deviceScanTargets(d *Device) []any {
	return []any{&d.ID, &d.Name, &d.Platform, &d.AppVersion, &d.ConfigVersion, &d.MonitoringEnabled,
		&d.LastSeenAt, &d.LastHeartbeatAt, &d.RevokedAt, &d.CreatedAt, &d.TrustedSenders}
}

func (s *Store) RevokeDevice(ctx context.Context, merchantID, id string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE devices SET revoked_at = now() WHERE id = $1 AND merchant_id = $2 AND revoked_at IS NULL`,
		id, merchantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) TouchDevice(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE devices SET last_seen_at = now() WHERE id = $1`, id)
	return err
}

// TouchHeartbeat records a heartbeat and mirrors the phone's monitoring state.
func (s *Store) TouchHeartbeat(ctx context.Context, id string, monitoringEnabled bool, appVersion string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE devices SET last_seen_at = now(), last_heartbeat_at = now(),
		   monitoring_enabled = $2, app_version = COALESCE(NULLIF($3, ''), app_version)
		 WHERE id = $1`, id, monitoringEnabled, strings.TrimSpace(appVersion))
	return err
}

func (s *Store) UseNonce(ctx context.Context, deviceID, nonce string) error {
	tag, err := s.pool.Exec(ctx,
		`INSERT INTO nonces (device_id, nonce) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		deviceID, nonce)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrConflict
	}
	return nil
}

// The previous allowed_senders table is legacy. Trust is now read from
// trusted_senders, which is written only by a signed device request or by a
// server administrator. See trusted_sender.go.
