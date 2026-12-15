package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// MaxWebhooksPerMerchant caps endpoints so one account cannot grow an unbounded
// fan-out from every event. It is low on purpose; most shops need one or two.
const MaxWebhooksPerMerchant = 10

// ListWebhooks returns every endpoint of a merchant, oldest first.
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

// CreateWebhook adds one endpoint. The count check and insert are in one
// statement so two concurrent creates cannot both slip under the cap.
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

// UpdateWebhook changes one endpoint of one merchant. An empty name keeps the
// current name. The signing secret is not touched.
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

// DeleteWebhook removes one endpoint. Its delivery rows cascade away with it.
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

// RotateWebhookSecretByID replaces the signing secret of one endpoint.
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
