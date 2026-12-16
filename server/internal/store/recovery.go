package store

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)




const (
	AuthPurposeEmailVerify   = "email_verify"
	AuthPurposePasswordReset = "password_reset"
)



type PendingAuthToken struct {
	MerchantID string
	MemberID   string
	Purpose    string
	ExpiresAt  time.Time
}

func (t PendingAuthToken) IsOwner() bool { return t.MemberID == "" }





const AuthCodeAttempts = 5




func (s *Store) CreateAuthToken(ctx context.Context, merchantID, memberID, purpose string, tokenHash, codeHash []byte, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO auth_tokens (merchant_id, member_id, purpose, token_hash, code_hash, expires_at)
		 VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6)`,
		merchantID, memberID, purpose, tokenHash, codeHash, expiresAt)
	return err
}





func (s *Store) ConsumeAuthCode(ctx context.Context, merchantID, memberID, purpose string, codeHash []byte) (PendingAuthToken, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PendingAuthToken{}, err
	}
	defer tx.Rollback(ctx)

	var token PendingAuthToken
	var id string
	var storedCode []byte
	var attempts int
	err = tx.QueryRow(ctx,
		`SELECT id::text, merchant_id::text, COALESCE(member_id::text, ''), purpose, expires_at, code_hash, attempts
		 FROM auth_tokens
		 WHERE merchant_id = $1 AND purpose = $2
		   AND ((member_id IS NULL AND $3 = '') OR member_id = NULLIF($3, '')::uuid)
		   AND used_at IS NULL AND expires_at > now() AND code_hash IS NOT NULL
		 ORDER BY created_at DESC
		 LIMIT 1
		 FOR UPDATE`,
		merchantID, purpose, memberID).
		Scan(&id, &token.MerchantID, &token.MemberID, &token.Purpose, &token.ExpiresAt, &storedCode, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return PendingAuthToken{}, ErrNotFound
	}
	if err != nil {
		return PendingAuthToken{}, err
	}
	if attempts >= AuthCodeAttempts {
		return PendingAuthToken{}, ErrNotFound
	}
	if subtle.ConstantTimeCompare(storedCode, codeHash) != 1 {
		if _, err := tx.Exec(ctx, `UPDATE auth_tokens SET attempts = attempts + 1 WHERE id = $1`, id); err != nil {
			return PendingAuthToken{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return PendingAuthToken{}, err
		}
		return PendingAuthToken{}, ErrNotFound
	}
	if _, err := tx.Exec(ctx, `UPDATE auth_tokens SET used_at = now(), attempts = attempts + 1 WHERE id = $1`, id); err != nil {
		return PendingAuthToken{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PendingAuthToken{}, err
	}
	return token, nil
}





func (s *Store) ConsumeAuthToken(ctx context.Context, purpose string, tokenHash []byte) (PendingAuthToken, error) {
	var token PendingAuthToken
	err := s.pool.QueryRow(ctx,
		`UPDATE auth_tokens SET used_at = now()
		 WHERE token_hash = $1 AND purpose = $2 AND used_at IS NULL AND expires_at > now()
		 RETURNING merchant_id::text, COALESCE(member_id::text, ''), purpose, expires_at`,
		tokenHash, purpose).Scan(&token.MerchantID, &token.MemberID, &token.Purpose, &token.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return PendingAuthToken{}, ErrNotFound
	}
	if err != nil {
		return PendingAuthToken{}, err
	}
	return token, nil
}




func (s *Store) InvalidateAuthTokens(ctx context.Context, merchantID, memberID, purpose string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE auth_tokens SET used_at = now()
		 WHERE merchant_id = $1 AND purpose = $2 AND used_at IS NULL AND expires_at > now()
		   AND ((member_id IS NULL AND $3 = '') OR member_id = NULLIF($3, '')::uuid)`,
		merchantID, purpose, memberID)
	return err
}



func (s *Store) MarkEmailVerified(ctx context.Context, merchantID, memberID string) error {
	if memberID == "" {
		_, err := s.pool.Exec(ctx,
			`UPDATE merchants SET email_verified_at = COALESCE(email_verified_at, now()) WHERE id = $1`,
			merchantID)
		return err
	}
	_, err := s.pool.Exec(ctx,
		`UPDATE merchant_members SET email_verified_at = COALESCE(email_verified_at, now()), updated_at = now()
		 WHERE merchant_id = $1 AND id = $2`,
		merchantID, memberID)
	return err
}




func (s *Store) EmailVerified(ctx context.Context, merchantID, memberID string) (bool, error) {
	var verified bool
	var err error
	if memberID == "" {
		err = s.pool.QueryRow(ctx,
			`SELECT email_verified_at IS NOT NULL FROM merchants WHERE id = $1`, merchantID).Scan(&verified)
	} else {
		err = s.pool.QueryRow(ctx,
			`SELECT email_verified_at IS NOT NULL FROM merchant_members WHERE merchant_id = $1 AND id = $2`,
			merchantID, memberID).Scan(&verified)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return verified, err
}
