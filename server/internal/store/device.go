package store

import (
	"context"
	"errors"
	"strconv"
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
		 RETURNING id::text, name, platform, COALESCE(model, ''), COALESCE(os_version, ''), COALESCE(app_version, ''),
		           config_version, monitoring_enabled, last_seen_at, last_heartbeat_at, paused_at, revoked_at,
		           created_at, (SELECT count(*) FROM trusted_senders ts WHERE ts.merchant_id = $2 AND ts.status = 'active'),
		           NULL::timestamptz`,
		uuid.NewString(), merchantID, name, secretEncrypted).
		Scan(deviceScanTargets(&device)...)
	return device, err
}

func (s *Store) DeviceAuthByID(ctx context.Context, id string) (DeviceAuth, error) {
	var device DeviceAuth
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, merchant_id::text, secret_encrypted, config_version, monitoring_enabled, paused_at, revoked_at
		 FROM devices WHERE id = $1`,
		id).Scan(&device.ID, &device.MerchantID, &device.SecretEncrypted, &device.ConfigVersion,
		&device.MonitoringEnabled, &device.PausedAt, &device.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return DeviceAuth{}, ErrNotFound
	}
	return device, err
}


func (s *Store) ListDevices(ctx context.Context, merchantID string) ([]Device, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT d.id::text, d.name, d.platform, COALESCE(d.model, ''), COALESCE(d.os_version, ''),
		        COALESCE(d.app_version, ''), d.config_version, d.monitoring_enabled, d.last_seen_at,
		        d.last_heartbeat_at, d.paused_at, d.revoked_at, d.created_at,
		        (SELECT count(*) FROM trusted_senders ts WHERE ts.merchant_id = d.merchant_id AND ts.status = 'active'),
		        (SELECT max(e.received_at) FROM sms_evidence e WHERE e.device_id = d.id)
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


func (s *Store) GetDevice(ctx context.Context, merchantID, id string) (Device, error) {
	var device Device
	err := s.pool.QueryRow(ctx,
		`SELECT d.id::text, d.name, d.platform, COALESCE(d.model, ''), COALESCE(d.os_version, ''),
		        COALESCE(d.app_version, ''), d.config_version, d.monitoring_enabled, d.last_seen_at,
		        d.last_heartbeat_at, d.paused_at, d.revoked_at, d.created_at,
		        (SELECT count(*) FROM trusted_senders ts WHERE ts.merchant_id = d.merchant_id AND ts.status = 'active'),
		        (SELECT max(e.received_at) FROM sms_evidence e WHERE e.device_id = d.id)
		 FROM devices d WHERE d.merchant_id = $1 AND d.id = $2`, merchantID, id).
		Scan(deviceScanTargets(&device)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Device{}, ErrNotFound
	}
	return device, err
}

func deviceScanTargets(d *Device) []any {
	return []any{&d.ID, &d.Name, &d.Platform, &d.Model, &d.OSVersion, &d.AppVersion, &d.ConfigVersion, &d.MonitoringEnabled,
		&d.LastSeenAt, &d.LastHeartbeatAt, &d.PausedAt, &d.RevokedAt, &d.CreatedAt, &d.TrustedSenders, &d.LastForwardedAt}
}




func (s *Store) SetDevicePaused(ctx context.Context, merchantID, id string, paused bool) (Device, error) {
	
	
	
	tag, err := s.pool.Exec(ctx,
		`UPDATE devices
		 SET paused_at = CASE WHEN $3 THEN now() ELSE NULL END
		 WHERE id = $1 AND merchant_id = $2 AND revoked_at IS NULL AND (paused_at IS NULL) = $3`,
		id, merchantID, paused)
	if err != nil {
		return Device{}, err
	}
	if tag.RowsAffected() == 0 {
		
		
		
		device, err := s.GetDevice(ctx, merchantID, id)
		if err != nil {
			return Device{}, err
		}
		if device.RevokedAt != nil {
			return Device{}, ErrConflict
		}
		return device, nil
	}
	return s.GetDevice(ctx, merchantID, id)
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


func (s *Store) TouchHeartbeat(ctx context.Context, id string, monitoringEnabled bool, appVersion, model, osVersion string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE devices SET last_seen_at = now(), last_heartbeat_at = now(),
		   monitoring_enabled = $2, app_version = COALESCE(NULLIF($3, ''), app_version),
		   model = COALESCE(NULLIF($4, ''), model),
		   os_version = COALESCE(NULLIF($5, ''), os_version)
		 WHERE id = $1`, id, monitoringEnabled, strings.TrimSpace(appVersion), strings.TrimSpace(model), strings.TrimSpace(osVersion))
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






type DeviceListQuery struct {
	Search         string
	Status         string
	Monitoring     string
	AndroidVersion string
	Sort           string
	Page           int
	Limit          int
}


func (s *Store) ListDevicesPage(ctx context.Context, merchantID string, q DeviceListQuery) ([]Device, ListMeta, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Limit <= 0 || q.Limit > 100 {
		q.Limit = 20
	}
	statusExpr := `CASE
		WHEN d.revoked_at IS NOT NULL THEN 'revoked'
		WHEN d.paused_at IS NOT NULL THEN 'paused'
		WHEN d.last_seen_at IS NULL OR d.last_seen_at < now() - interval '45 minutes' THEN 'offline'
		WHEN d.monitoring_enabled = false THEN 'needs_attention'
		ELSE 'active'
	END`
	monitoringExpr := `CASE
		WHEN d.revoked_at IS NOT NULL THEN 'not_configured'
		WHEN d.paused_at IS NOT NULL THEN 'paused'
		WHEN d.monitoring_enabled = false THEN 'permission_required'
		ELSE 'monitoring'
	END`

	where := `d.merchant_id = $1`
	args := []any{merchantID}
	arg := 2
	if strings.TrimSpace(q.Search) != "" {
		where += ` AND (d.name ILIKE $` + itoa(arg) + ` OR d.model ILIKE $` + itoa(arg) + ` OR d.platform ILIKE $` + itoa(arg) + ` OR d.id::text ILIKE $` + itoa(arg) + `)`
		args = append(args, "%"+strings.TrimSpace(q.Search)+"%")
		arg++
	}
	if strings.TrimSpace(q.Status) != "" {
		where += ` AND ` + statusExpr + ` = $` + itoa(arg)
		args = append(args, strings.TrimSpace(q.Status))
		arg++
	}
	if strings.TrimSpace(q.Monitoring) != "" {
		where += ` AND ` + monitoringExpr + ` = $` + itoa(arg)
		args = append(args, strings.TrimSpace(q.Monitoring))
		arg++
	}
	if strings.TrimSpace(q.AndroidVersion) != "" {
		where += ` AND COALESCE(d.os_version, '') = $` + itoa(arg)
		args = append(args, strings.TrimSpace(q.AndroidVersion))
		arg++
	}

	orderBy := `COALESCE(d.last_seen_at, d.created_at) DESC, d.created_at DESC`
	switch strings.ToLower(strings.TrimSpace(q.Sort)) {
	case "name":
		orderBy = `d.name ASC, d.created_at DESC`
	case "registration":
		orderBy = `d.created_at DESC`
	case "status":
		orderBy = statusExpr + ` ASC, d.created_at DESC`
	case "last_activity_asc":
		orderBy = `COALESCE(d.last_seen_at, d.created_at) ASC, d.created_at ASC`
	}

	
	countQuery := `SELECT count(*) FROM devices d WHERE ` + where
	var total int64
	if err := s.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, ListMeta{}, err
	}

	offset := (q.Page - 1) * q.Limit
	query := `SELECT d.id::text, d.name, d.platform, COALESCE(d.model, ''), COALESCE(d.os_version, ''),
		COALESCE(d.app_version, ''), d.config_version, d.monitoring_enabled, d.last_seen_at,
		d.last_heartbeat_at, d.paused_at, d.revoked_at, d.created_at,
		(SELECT count(*) FROM trusted_senders ts WHERE ts.merchant_id = d.merchant_id AND ts.status = 'active'),
		(SELECT max(e.received_at) FROM sms_evidence e WHERE e.device_id = d.id)
		FROM devices d WHERE ` + where + ` ORDER BY ` + orderBy + ` LIMIT $` + itoa(arg) + ` OFFSET $` + itoa(arg+1)
	args = append(args, q.Limit, offset)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, ListMeta{}, err
	}
	defer rows.Close()
	devices := []Device{}
	for rows.Next() {
		var device Device
		if err := rows.Scan(deviceScanTargets(&device)...); err != nil {
			return nil, ListMeta{}, err
		}
		devices = append(devices, device)
	}
	if err := rows.Err(); err != nil {
		return nil, ListMeta{}, err
	}
	totalPages := (int(total) + q.Limit - 1) / q.Limit
	if totalPages < 1 {
		totalPages = 1
	}
	meta := ListMeta{
		Total:      total,
		Page:       q.Page,
		PageSize:   q.Limit,
		TotalPages: totalPages,
		HasMore:    q.Page < totalPages,
	}
	return devices, meta, nil
}

func itoa(value int) string {
	
	if value < 10 {
		return string(rune('0' + value))
	}
	return strconv.Itoa(value)
}



func (s *Store) RenameDevice(ctx context.Context, merchantID, id, name string) (Device, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE devices SET name = $3, updated_at = now()
		 WHERE id = $1 AND merchant_id = $2`, id, merchantID, name)
	if err != nil {
		return Device{}, err
	}
	if tag.RowsAffected() == 0 {
		return Device{}, ErrNotFound
	}
	return s.GetDevice(ctx, merchantID, id)
}
