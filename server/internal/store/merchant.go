package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Store) CreateMerchant(ctx context.Context, email, passwordHash string) (Merchant, error) {
	return s.CreateMerchantWithProfile(ctx, email, passwordHash, MerchantProfile{})
}

// merchantColumns is the column list every merchant read shares, so the profile
// fields stay in one place. Nullable profile columns are coalesced so they always
// scan into plain strings.
const merchantColumns = `id::text, email,
	COALESCE(full_name, ''), COALESCE(username, ''), dob, COALESCE(gender, ''),
	COALESCE(business_type, ''), COALESCE(business_name, ''), COALESCE(whatsapp_number, ''),
	COALESCE(phone_number, ''), COALESCE(country, ''), COALESCE(city, ''),
	COALESCE(address, ''), COALESCE(website, ''), COALESCE(tax_id, ''),
	COALESCE(legal_document_name, ''), COALESCE(legal_document_type, ''),
	COALESCE(shop_logo, ''), profile_completed, created_at`

func scanMerchant(row pgx.Row) (Merchant, error) {
	var merchant Merchant
	err := row.Scan(&merchant.ID, &merchant.Email, &merchant.FullName, &merchant.Username,
		&merchant.DateOfBirth, &merchant.Gender, &merchant.BusinessType, &merchant.BusinessName,
		&merchant.WhatsAppNumber, &merchant.PhoneNumber, &merchant.Country, &merchant.City,
		&merchant.Address, &merchant.Website, &merchant.TaxID, &merchant.LegalDocName,
		&merchant.LegalDocType, &merchant.ShopLogo, &merchant.ProfileComplete, &merchant.CreatedAt)
	return merchant, err
}

func (s *Store) CreateMerchantWithProfile(ctx context.Context, email, passwordHash string, p MerchantProfile) (Merchant, error) {
	id := uuid.NewString()
	merchant, err := scanMerchant(s.pool.QueryRow(ctx,
		`INSERT INTO merchants (
			id, email, password_hash, full_name, username, dob, gender,
			business_type, business_name, whatsapp_number, phone_number,
			country, city, address, website, tax_id,
			legal_document_name, legal_document_type, shop_logo, profile_completed)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20)
		 RETURNING `+merchantColumns,
		id, email, passwordHash,
		nullString(p.FullName), nullString(p.Username), p.DateOfBirth, nullString(p.Gender),
		nullString(p.BusinessType), nullString(p.BusinessName), nullString(p.WhatsAppNumber), nullString(p.PhoneNumber),
		nullString(p.Country), nullString(p.City), nullString(p.Address), nullString(p.Website), nullString(p.TaxID),
		nullString(p.LegalDocName), nullString(p.LegalDocType), nullString(p.ShopLogo), p.FullName != ""))
	if isUniqueViolation(err) {
		return Merchant{}, ErrConflict
	}
	return merchant, err
}

// MerchantByID reads one merchant with its profile.
func (s *Store) MerchantByID(ctx context.Context, id string) (Merchant, error) {
	merchant, err := scanMerchant(s.pool.QueryRow(ctx,
		`SELECT `+merchantColumns+` FROM merchants WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Merchant{}, ErrNotFound
	}
	return merchant, err
}

// UpdateMerchantProfile replaces the profile fields. Email, password and the
// created date are handled elsewhere.
func (s *Store) UpdateMerchantProfile(ctx context.Context, id string, p MerchantProfile) (Merchant, error) {
	merchant, err := scanMerchant(s.pool.QueryRow(ctx,
		`UPDATE merchants SET
		   full_name = $2, username = $3, dob = $4, gender = $5,
		   business_type = $6, business_name = $7, whatsapp_number = $8, phone_number = $9,
		   country = $10, city = $11, address = $12, website = $13, tax_id = $14,
		   legal_document_name = $15, legal_document_type = $16, shop_logo = $17, profile_completed = $18
		 WHERE id = $1
		 RETURNING `+merchantColumns,
		id,
		nullString(p.FullName), nullString(p.Username), p.DateOfBirth, nullString(p.Gender),
		nullString(p.BusinessType), nullString(p.BusinessName), nullString(p.WhatsAppNumber), nullString(p.PhoneNumber),
		nullString(p.Country), nullString(p.City), nullString(p.Address), nullString(p.Website), nullString(p.TaxID),
		nullString(p.LegalDocName), nullString(p.LegalDocType), nullString(p.ShopLogo), p.FullName != ""))
	if errors.Is(err, pgx.ErrNoRows) {
		return Merchant{}, ErrNotFound
	}
	if isUniqueViolation(err) {
		return Merchant{}, ErrConflict
	}
	return merchant, err
}

// SetMerchantPassword replaces the owner's password hash.
func (s *Store) SetMerchantPassword(ctx context.Context, id, passwordHash string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE merchants SET password_hash = $2 WHERE id = $1`, id, passwordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetMemberPassword replaces a member's password hash and marks them active.
func (s *Store) SetMemberPassword(ctx context.Context, merchantID, memberID, passwordHash string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE merchant_members SET password_hash = $3, status = 'active', updated_at = now()
		 WHERE merchant_id = $1 AND id = $2`, merchantID, memberID, passwordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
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
