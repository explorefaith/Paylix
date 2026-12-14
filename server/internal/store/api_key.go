package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CreateAPIKey stores a new key. scopes is the purpose the key was created for
// and is enforced on every key-authenticated request.
func (s *Store) CreateAPIKey(ctx context.Context, merchantID, name, prefix string, scopes []string, keyHash []byte) (APIKey, error) {
	var key APIKey
	err := s.pool.QueryRow(ctx,
		`INSERT INTO api_keys (id, merchant_id, name, prefix, scopes, key_hash)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id::text, name, prefix, scopes, last_used_at, created_at`,
		uuid.NewString(), merchantID, name, prefix, scopes, keyHash).
		Scan(&key.ID, &key.Name, &key.Prefix, &key.Scopes, &key.LastUsedAt, &key.CreatedAt)
	return key, err
}

func (s *Store) APIKeyByHash(ctx context.Context, keyHash []byte) (APIKeyAuth, error) {
	var key APIKeyAuth
	// A key with an expiry in the past is refused exactly like a revoked one.
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, merchant_id::text, scopes FROM api_keys
		 WHERE key_hash = $1 AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now())`,
		keyHash).Scan(&key.ID, &key.MerchantID, &key.Scopes)
	if errors.Is(err, pgx.ErrNoRows) {
		return APIKeyAuth{}, ErrNotFound
	}
	return key, err
}

func (s *Store) TouchAPIKey(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE api_keys SET last_used_at = now() WHERE id = $1`, id)
	return err
}

func (s *Store) ListAPIKeys(ctx context.Context, merchantID string) ([]APIKey, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, name, prefix, scopes, last_used_at, created_at FROM api_keys
		 WHERE merchant_id = $1 AND revoked_at IS NULL ORDER BY created_at DESC`, merchantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := []APIKey{}
	for rows.Next() {
		var key APIKey
		if err := rows.Scan(&key.ID, &key.Name, &key.Prefix, &key.Scopes, &key.LastUsedAt, &key.CreatedAt); err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
}

func (s *Store) RevokeAPIKey(ctx context.Context, merchantID, id string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND merchant_id = $2 AND revoked_at IS NULL`,
		id, merchantID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
