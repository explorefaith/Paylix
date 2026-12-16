package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)



func (s *Store) OwnerPasswordHash(ctx context.Context, merchantID string) (string, error) {
	var hash string
	err := s.pool.QueryRow(ctx, `SELECT password_hash FROM merchants WHERE id = $1`, merchantID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return hash, err
}


func (s *Store) MemberPasswordHash(ctx context.Context, merchantID, memberID string) (string, error) {
	var hash string
	err := s.pool.QueryRow(ctx,
		`SELECT password_hash FROM merchant_members WHERE merchant_id = $1 AND id = $2
		   AND status <> 'revoked'`, merchantID, memberID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return hash, err
}
