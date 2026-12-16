package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)




type MemberInvite struct {
	ID         string     `json:"id"`
	Email      string     `json:"email"`
	Role       string     `json:"role"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

const inviteColumns = `id::text, email, role, expires_at, accepted_at, revoked_at, created_at`

func scanInvite(row pgx.Row) (MemberInvite, error) {
	var invite MemberInvite
	err := row.Scan(&invite.ID, &invite.Email, &invite.Role, &invite.ExpiresAt,
		&invite.AcceptedAt, &invite.RevokedAt, &invite.CreatedAt)
	return invite, err
}



func (s *Store) CreateInvite(ctx context.Context, merchantID, email, role string, codeHash []byte, expiresAt time.Time) (MemberInvite, error) {
	invite, err := scanInvite(s.pool.QueryRow(ctx,
		`INSERT INTO member_invites (merchant_id, email, role, code_hash, expires_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING `+inviteColumns,
		merchantID, email, role, codeHash, expiresAt))
	if isUniqueViolation(err) {
		return MemberInvite{}, ErrConflict
	}
	return invite, err
}



func (s *Store) ListInvites(ctx context.Context, merchantID string, limit int) ([]MemberInvite, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+inviteColumns+`
		 FROM member_invites
		 WHERE merchant_id = $1
		 ORDER BY created_at DESC
		 LIMIT $2`, merchantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	invites := make([]MemberInvite, 0, 4)
	for rows.Next() {
		invite, err := scanInvite(rows)
		if err != nil {
			return nil, err
		}
		invites = append(invites, invite)
	}
	return invites, rows.Err()
}


func (s *Store) RevokeInvite(ctx context.Context, merchantID, inviteID string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE member_invites SET revoked_at = now()
		 WHERE merchant_id = $1 AND id = $2 AND accepted_at IS NULL AND revoked_at IS NULL`,
		merchantID, inviteID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}




func (s *Store) ConsumeInvite(ctx context.Context, codeHash []byte, passwordHash string) (MerchantMember, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return MerchantMember{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var inviteID, merchantID, email, role string
	err = tx.QueryRow(ctx,
		`UPDATE member_invites SET accepted_at = now()
		 WHERE code_hash = $1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now()
		 RETURNING id::text, merchant_id::text, email, role`,
		codeHash).Scan(&inviteID, &merchantID, &email, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return MerchantMember{}, ErrNotFound
	}
	if err != nil {
		return MerchantMember{}, err
	}

	member, err := scanMember(tx.QueryRow(ctx,
		`INSERT INTO merchant_members (merchant_id, email, password_hash, role, status, last_login_at)
		 VALUES ($1, $2, $3, $4, 'active', now())
		 RETURNING `+memberColumns,
		merchantID, email, passwordHash, role))
	if isUniqueViolation(err) {
		return MerchantMember{}, ErrConflict
	}
	if err != nil {
		return MerchantMember{}, err
	}
	member.MerchantID = merchantID

	if err := tx.Commit(ctx); err != nil {
		return MerchantMember{}, err
	}
	return member, nil
}
