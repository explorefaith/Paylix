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
		 RETURNING id::text, name, last_seen_at, revoked_at, created_at`,
		uuid.NewString(), merchantID, name, secretEncrypted).
		Scan(&device.ID, &device.Name, &device.LastSeenAt, &device.RevokedAt, &device.CreatedAt)
	return device, err
}

func (s *Store) DeviceAuthByID(ctx context.Context, id string) (DeviceAuth, error) {
	var device DeviceAuth
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, merchant_id::text, secret_encrypted, revoked_at FROM devices WHERE id = $1`,
		id).Scan(&device.ID, &device.MerchantID, &device.SecretEncrypted, &device.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return DeviceAuth{}, ErrNotFound
	}
	return device, err
}

func (s *Store) ListDevices(ctx context.Context, merchantID string) ([]Device, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, name, last_seen_at, revoked_at, created_at FROM devices
		 WHERE merchant_id = $1 ORDER BY created_at DESC`, merchantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	devices := []Device{}
	for rows.Next() {
		var device Device
		if err := rows.Scan(&device.ID, &device.Name, &device.LastSeenAt, &device.RevokedAt, &device.CreatedAt); err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}
	return devices, rows.Err()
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

func (s *Store) ListAllowedSenders(ctx context.Context, merchantID string) ([]AllowedSender, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, provider, sender_id, created_at FROM allowed_senders
		 WHERE merchant_id = $1 ORDER BY provider, sender_id`, merchantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	senders := []AllowedSender{}
	for rows.Next() {
		var sender AllowedSender
		if err := rows.Scan(&sender.ID, &sender.Provider, &sender.SenderID, &sender.AddedAt); err != nil {
			return nil, err
		}
		senders = append(senders, sender)
	}
	return senders, rows.Err()
}

func (s *Store) AddAllowedSender(ctx context.Context, merchantID, provider, senderID string) (AllowedSender, error) {
	var sender AllowedSender
	err := s.pool.QueryRow(ctx,
		`INSERT INTO allowed_senders (id, merchant_id, provider, sender_id)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (merchant_id, provider, sender_id) DO NOTHING
		 RETURNING id::text, provider, sender_id, created_at`,
		uuid.NewString(), merchantID, provider, senderID).
		Scan(&sender.ID, &sender.Provider, &sender.SenderID, &sender.AddedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return AllowedSender{}, ErrConflict
	}
	return sender, err
}

func (s *Store) DeleteAllowedSender(ctx context.Context, merchantID, id string) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM allowed_senders WHERE id = $1 AND merchant_id = $2`, id, merchantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) SenderAllowed(ctx context.Context, merchantID, provider, senderID string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM allowed_senders
		 WHERE merchant_id = $1 AND provider = $2 AND lower(sender_id) = lower($3))`,
		merchantID, provider, strings.TrimSpace(senderID)).Scan(&exists)
	return exists, err
}
