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
	return s.CreateMerchantWithProfile(ctx, email, passwordHash, MerchantProfile{})
}

func (s *Store) CreateMerchantWithProfile(ctx context.Context, email, passwordHash string, p MerchantProfile) (Merchant, error) {
	id := uuid.NewString()
	var merchant Merchant
	err := s.pool.QueryRow(ctx,
		`INSERT INTO merchants (
			id, email, password_hash, full_name, username, dob, gender,
			business_type, business_name, whatsapp_number, phone_number,
			country, city, address, website, tax_id,
			legal_document_name, legal_document_type, profile_completed)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
		 RETURNING id::text, email,
			COALESCE(full_name, ''), COALESCE(username, ''), dob, COALESCE(gender, ''),
			COALESCE(business_type, ''), COALESCE(business_name, ''), COALESCE(whatsapp_number, ''),
			COALESCE(phone_number, ''), COALESCE(country, ''), COALESCE(city, ''),
			COALESCE(address, ''), COALESCE(website, ''), COALESCE(tax_id, ''),
			COALESCE(legal_document_name, ''), COALESCE(legal_document_type, ''),
			profile_completed, created_at`,
		id, email, passwordHash,
		nullString(p.FullName), nullString(p.Username), p.DateOfBirth, nullString(p.Gender),
		nullString(p.BusinessType), nullString(p.BusinessName), nullString(p.WhatsAppNumber), nullString(p.PhoneNumber),
		nullString(p.Country), nullString(p.City), nullString(p.Address), nullString(p.Website), nullString(p.TaxID),
		nullString(p.LegalDocName), nullString(p.LegalDocType), p.FullName != "").Scan(
		&merchant.ID, &merchant.Email, &merchant.FullName, &merchant.Username,
		&merchant.DateOfBirth, &merchant.Gender, &merchant.BusinessType, &merchant.BusinessName,
		&merchant.WhatsAppNumber, &merchant.PhoneNumber, &merchant.Country, &merchant.City,
		&merchant.Address, &merchant.Website, &merchant.TaxID, &merchant.LegalDocName,
		&merchant.LegalDocType, &merchant.ProfileComplete, &merchant.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Merchant{}, ErrConflict
	}
	return merchant, err
}

func nullString(value string) any {
	if value == "" {
		return nil
	}
	return value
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
		`SELECT s.id::text, s.merchant_id::text, s.csrf_token, m.email, m.created_at
		 FROM sessions s JOIN merchants m ON m.id = s.merchant_id
		 WHERE s.token_hash = $1 AND s.expires_at > now()`,
		tokenHash).Scan(&session.ID, &session.MerchantID, &session.CSRFToken, &session.Email, &session.MerchantCreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthSession{}, ErrNotFound
	}
	return session, err
}

func (s *Store) DeleteSession(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	return err
}
