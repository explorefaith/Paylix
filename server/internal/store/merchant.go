package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Store) CreateMerchant(ctx context.Context, email, passwordHash string) (Merchant, error) {
	id := uuid.NewString()
	var merchant Merchant
	err := s.pool.QueryRow(ctx,
		`INSERT INTO merchants (id, email, password_hash) VALUES ($1, $2, $3)
		 RETURNING id::text, email, created_at`,
		id, email, passwordHash).Scan(&merchant.ID, &merchant.Email, &merchant.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Merchant{}, ErrConflict
	}
	return merchant, err
}

func (s *Store) MerchantByEmail(ctx context.Context, email string) (Merchant, string, error) {
	var merchant Merchant
	var passwordHash string
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, email, created_at, password_hash FROM merchants WHERE email = $1`,
		email).Scan(&merchant.ID, &merchant.Email, &merchant.CreatedAt, &passwordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return Merchant{}, "", ErrNotFound
	}
	return merchant, passwordHash, err
}

func (s *Store) CreateSession(ctx context.Context, merchantID string, tokenHash []byte, csrf string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sessions (merchant_id, token_hash, csrf_token, expires_at) VALUES ($1, $2, $3, $4)`,
		merchantID, tokenHash, csrf, expiresAt)
	return err
}

func (s *Store) SessionByToken(ctx context.Context, tokenHash []byte) (AuthSession, error) {
	var session AuthSession
	err := s.pool.QueryRow(ctx,
		`SELECT s.id::text, s.merchant_id::text, s.csrf_token, s.expires_at, m.email, m.created_at
		 FROM sessions s JOIN merchants m ON m.id = s.merchant_id
		 WHERE s.token_hash = $1 AND s.expires_at > now()`,
		tokenHash).Scan(&session.ID, &session.MerchantID, &session.CSRFToken, &session.ExpiresAt, &session.Email, &session.MerchantMade)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthSession{}, ErrNotFound
	}
	return session, err
}

func (s *Store) DeleteSession(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	return err
}
