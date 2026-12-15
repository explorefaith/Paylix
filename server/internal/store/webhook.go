package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// GetWebhook is the first endpoint, kept for the single-webhook API. A merchant
// with several endpoints should use ListWebhooks.
func (s *Store) GetWebhook(ctx context.Context, merchantID string) (Webhook, error) {
	var hook Webhook
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, name, url, active, created_at FROM webhooks
		 WHERE merchant_id = $1 ORDER BY created_at, id LIMIT 1`,
		merchantID).Scan(&hook.ID, &hook.Name, &hook.URL, &hook.Active, &hook.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Webhook{}, ErrNotFound
	}
	return hook, err
}

// SaveWebhook keeps the old "one webhook" call working: it updates the first
// endpoint if one exists, and otherwise creates the first endpoint (returning a
// fresh secret).
func (s *Store) SaveWebhook(ctx context.Context, merchantID, url string, secretEncrypted []byte, active bool) (Webhook, bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Webhook{}, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Serialize legacy saves for one merchant. Without the lock, two concurrent
	// first-time PUTs both see no endpoint and both insert, leaving two defaults.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1)::bigint)`, "webhooks:"+merchantID); err != nil {
		return Webhook{}, false, err
	}
	var hook Webhook
	err = tx.QueryRow(ctx,
		`UPDATE webhooks SET url = $2, active = $3
		 WHERE id = (SELECT id FROM webhooks WHERE merchant_id = $1 ORDER BY created_at, id LIMIT 1)
		 RETURNING id::text, name, url, active, created_at`,
		merchantID, url, active).
		Scan(&hook.ID, &hook.Name, &hook.URL, &hook.Active, &hook.CreatedAt)
	if err == nil {
		if err := tx.Commit(ctx); err != nil {
			return Webhook{}, false, err
		}
		return hook, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Webhook{}, false, err
	}
	err = tx.QueryRow(ctx,
		`INSERT INTO webhooks (id, merchant_id, name, url, secret_encrypted, active)
		 SELECT $1, $2, 'Default', $3, $4, $5
		 WHERE (SELECT count(*) FROM webhooks WHERE merchant_id = $2) < $6
		 RETURNING id::text, name, url, active, created_at`,
		uuid.NewString(), merchantID, url, secretEncrypted, active, MaxWebhooksPerMerchant).
		Scan(&hook.ID, &hook.Name, &hook.URL, &hook.Active, &hook.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Webhook{}, false, ErrLimit
	}
	if err != nil {
		return Webhook{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Webhook{}, false, err
	}
	return hook, true, nil
}

// RotateWebhookSecret rotates the first endpoint's secret (the single-webhook
// API). RotateWebhookSecretByID is the per-endpoint version.
func (s *Store) RotateWebhookSecret(ctx context.Context, merchantID string, secretEncrypted []byte) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE webhooks SET secret_encrypted = $1
		 WHERE id = (SELECT id FROM webhooks WHERE merchant_id = $2 ORDER BY created_at, id LIMIT 1)`,
		secretEncrypted, merchantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) QueueDelivery(ctx context.Context, merchantID, event string, payload []byte) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO webhook_deliveries (webhook_id, event, payload)
		 SELECT id, $2, $3 FROM webhooks WHERE merchant_id = $1 AND active = true`,
		merchantID, event, payload)
	return err
}

func (s *Store) DueDeliveries(ctx context.Context, limit int) ([]Delivery, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT d.id::text, w.url, w.secret_encrypted, d.event, d.payload, d.attempt
		 FROM webhook_deliveries d JOIN webhooks w ON w.id = d.webhook_id
		 WHERE d.delivered_at IS NULL AND d.next_attempt_at <= now() AND w.active = true AND d.attempt < 5
		 ORDER BY d.next_attempt_at LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	deliveries := []Delivery{}
	for rows.Next() {
		var delivery Delivery
		if err := rows.Scan(&delivery.ID, &delivery.URL, &delivery.EncryptedSecret,
			&delivery.Event, &delivery.Payload, &delivery.Attempt); err != nil {
			return nil, err
		}
		deliveries = append(deliveries, delivery)
	}
	return deliveries, rows.Err()
}

func (s *Store) FinishDelivery(ctx context.Context, id string, statusCode, attempt int, nextAttempt time.Time, delivered bool) error {
	if delivered {
		_, err := s.pool.Exec(ctx,
			`UPDATE webhook_deliveries SET status_code = $1, attempt = $2, delivered_at = now() WHERE id = $3`,
			statusCode, attempt, id)
		return err
	}
	_, err := s.pool.Exec(ctx,
		`UPDATE webhook_deliveries SET status_code = $1, attempt = $2, next_attempt_at = $3 WHERE id = $4`,
		statusCode, attempt, nextAttempt, id)
	return err
}
