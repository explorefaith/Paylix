package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// MerchantMember is a person who signs in alongside the owner. The owner is the
// merchants row itself and never appears here.
type MerchantMember struct {
	ID          string     `json:"id"`
	MerchantID  string     `json:"merchant_id,omitempty"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

const memberColumns = `id::text, email, role, status, last_login_at, created_at`

func scanMember(row pgx.Row) (MerchantMember, error) {
	var member MerchantMember
	err := row.Scan(&member.ID, &member.Email, &member.Role, &member.Status, &member.LastLoginAt, &member.CreatedAt)
	return member, err
}

// ListMembers returns every member of a merchant that has not been removed.
func (s *Store) ListMembers(ctx context.Context, merchantID string, limit int) ([]MerchantMember, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+memberColumns+`
		 FROM merchant_members
		 WHERE merchant_id = $1 AND status <> 'revoked'
		 ORDER BY created_at DESC
		 LIMIT $2`, merchantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	members := make([]MerchantMember, 0, 4)
	for rows.Next() {
		member, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		member.MerchantID = merchantID
		members = append(members, member)
	}
	return members, rows.Err()
}

// MemberByEmail finds the member login for an email, with its password hash.
func (s *Store) MemberByEmail(ctx context.Context, email string) (MerchantMember, string, error) {
	var member MerchantMember
	var passwordHash string
	err := s.pool.QueryRow(ctx,
		`SELECT `+memberColumns+`, password_hash, merchant_id::text
		 FROM merchant_members
		 WHERE email = $1`, email).Scan(
		&member.ID, &member.Email, &member.Role, &member.Status, &member.LastLoginAt, &member.CreatedAt,
		&passwordHash, &member.MerchantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return MerchantMember{}, "", ErrNotFound
	}
	return member, passwordHash, err
}

// MemberByID reads one member inside a merchant.
func (s *Store) MemberByID(ctx context.Context, merchantID, memberID string) (MerchantMember, error) {
	member, err := scanMember(s.pool.QueryRow(ctx,
		`SELECT `+memberColumns+` FROM merchant_members WHERE merchant_id = $1 AND id = $2`,
		merchantID, memberID))
	if errors.Is(err, pgx.ErrNoRows) {
		return MerchantMember{}, ErrNotFound
	}
	member.MerchantID = merchantID
	return member, err
}

// TouchMemberLogin records a successful member sign-in.
func (s *Store) TouchMemberLogin(ctx context.Context, memberID string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE merchant_members SET last_login_at = now(), updated_at = now() WHERE id = $1`, memberID)
	return err
}

// SetMemberRole changes a member's role.
func (s *Store) SetMemberRole(ctx context.Context, merchantID, memberID, role string) (MerchantMember, error) {
	member, err := scanMember(s.pool.QueryRow(ctx,
		`UPDATE merchant_members SET role = $3, updated_at = now()
		 WHERE merchant_id = $1 AND id = $2 AND status <> 'revoked'
		 RETURNING `+memberColumns,
		merchantID, memberID, role))
	if errors.Is(err, pgx.ErrNoRows) {
		return MerchantMember{}, ErrNotFound
	}
	member.MerchantID = merchantID
	return member, err
}

// DeleteMember removes a member. Their sessions and two-factor credential go with
// them through the cascades; the audit log keeps the record of what they did.
func (s *Store) DeleteMember(ctx context.Context, merchantID, memberID string) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM merchant_members WHERE merchant_id = $1 AND id = $2`, merchantID, memberID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// EmailTaken reports whether an email already belongs to an owner or a member.
func (s *Store) EmailTaken(ctx context.Context, email string) (bool, error) {
	var taken bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (
		   SELECT 1 FROM merchants WHERE email = $1
		   UNION ALL
		   SELECT 1 FROM merchant_members WHERE email = $1
		 )`, email).Scan(&taken)
	return taken, err
}

// isUniqueViolation reports whether err is a duplicate key error.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
