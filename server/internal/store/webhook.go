package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Store) GetWebhook(ctx context.Context, merchantID string) (Webhook, error) {
	var hook Webhook
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, url, active, created_at FROM webhooks WHERE merchant_id = $1`,
		merchantID).Scan(&hook.ID, &hook.URL, &hook.Active, &hook.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Webhook{}, ErrNotFound
	}
	return hook, err
}

func (s *Store) SaveWebhook(ctx context.Context, merchantID, url string, secretEncrypted []byte, active bool) (Webhook, bool, error) {
	var hook Webhook
	var created bool
	err := s.pool.QueryRow(ctx,
		`INSERT INTO webhooks (id, merchant_id, url, secret_encrypted, active)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (merchant_id) DO UPDATE SET url = EXCLUDED.url, active = EXCLUDED.active
		 RETURNING id::text, url, active, created_at, (xmax = 0) AS created`,
		uuid.NewString(), merchantID, url, secretEncrypted, active).
		Scan(&hook.ID, &hook.URL, &hook.Active, &hook.CreatedAt, &created)
	return hook, created, err
}

func (s *Store) RotateWebhookSecret(ctx context.Context, merchantID string, secretEncrypted []byte) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE webhooks SET secret_encrypted = $1 WHERE merchant_id = $2`,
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
		`SELECT d.id::text, w.id::text, w.url, w.secret_encrypted, d.event, d.payload, d.attempt, d.next_attempt_at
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
		if err := rows.Scan(&delivery.ID, &delivery.WebhookID, &delivery.URL, &delivery.Secret,
			&delivery.Event, &delivery.Payload, &delivery.Attempt, &delivery.NextAttemptAt); err != nil {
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
