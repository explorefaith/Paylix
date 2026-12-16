package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)



const MaxWebhooksPerMerchant = 10


func (s *Store) ListWebhooks(ctx context.Context, merchantID string) ([]Webhook, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, name, url, active, created_at FROM webhooks
		 WHERE merchant_id = $1 ORDER BY created_at, id`, merchantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hooks := []Webhook{}
	for rows.Next() {
		var hook Webhook
		if err := rows.Scan(&hook.ID, &hook.Name, &hook.URL, &hook.Active, &hook.CreatedAt); err != nil {
			return nil, err
		}
		hooks = append(hooks, hook)
	}
	return hooks, rows.Err()
}



func (s *Store) CreateWebhook(ctx context.Context, merchantID, name, url string, secretEncrypted []byte, active bool) (Webhook, error) {
	var hook Webhook
	err := s.pool.QueryRow(ctx,
		`INSERT INTO webhooks (id, merchant_id, name, url, secret_encrypted, active)
		 SELECT $1, $2, $3, $4, $5, $6
		 WHERE (SELECT count(*) FROM webhooks WHERE merchant_id = $2) < $7
		 RETURNING id::text, name, url, active, created_at`,
		uuid.NewString(), merchantID, name, url, secretEncrypted, active, MaxWebhooksPerMerchant).
		Scan(&hook.ID, &hook.Name, &hook.URL, &hook.Active, &hook.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Webhook{}, ErrLimit
	}
	return hook, err
}



func (s *Store) UpdateWebhook(ctx context.Context, merchantID, id, name, url string, active bool) (Webhook, error) {
	var hook Webhook
	err := s.pool.QueryRow(ctx,
		`UPDATE webhooks SET name = COALESCE(NULLIF($3, ''), name), url = $4, active = $5
		 WHERE id = $1 AND merchant_id = $2
		 RETURNING id::text, name, url, active, created_at`,
		id, merchantID, name, url, active).
		Scan(&hook.ID, &hook.Name, &hook.URL, &hook.Active, &hook.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Webhook{}, ErrNotFound
	}
	return hook, err
}


func (s *Store) DeleteWebhook(ctx context.Context, merchantID, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM webhooks WHERE id = $1 AND merchant_id = $2`, id, merchantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}


func (s *Store) RotateWebhookSecretByID(ctx context.Context, merchantID, id string, secretEncrypted []byte) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE webhooks SET secret_encrypted = $1 WHERE id = $2 AND merchant_id = $3`,
		secretEncrypted, id, merchantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
