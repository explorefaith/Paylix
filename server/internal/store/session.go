package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// SessionRecord is what is stored when somebody signs in. MemberID is empty for
// the owner, and UserAgent/IP are recorded so the dashboard can show and revoke
// sessions the way Stripe-like tools do.
type SessionRecord struct {
	MerchantID string
	MemberID   string
	Role       string
	TokenHash  []byte
	CSRF       string
	ExpiresAt  time.Time
	UserAgent  string
	IP         string
}

// SessionSummary is one row of the signed-in-sessions list.
type SessionSummary struct {
	ID         string     `json:"id"`
	MemberID   string     `json:"member_id,omitempty"`
	Email      string     `json:"email"`
	Role       string     `json:"role"`
	UserAgent  string     `json:"user_agent,omitempty"`
	IP         string     `json:"ip,omitempty"`
	Current    bool       `json:"current"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (s *Store) CreateSessionRecord(ctx context.Context, record SessionRecord) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sessions
		   (merchant_id, member_id, role, token_hash, csrf_token, expires_at, user_agent, ip, last_seen_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now())`,
		record.MerchantID, nullIfEmpty(record.MemberID), record.Role, record.TokenHash,
		record.CSRF, record.ExpiresAt, nullIfEmpty(record.UserAgent), nullIfEmpty(record.IP))
	return err
}

// SessionByToken resolves a session cookie. Revoked sessions and sessions whose
// merchant is gone do not resolve. For a member the session's stored role is
// refreshed from the live member row on every request, so demoting a member
// takes effect on the very next request instead of only after re-login. The
// owner has no member row, so its stored role (owner) is used as-is.
func (s *Store) SessionByToken(ctx context.Context, tokenHash []byte) (AuthSession, error) {
	var session AuthSession
	err := s.pool.QueryRow(ctx,
		`SELECT s.id::text, s.merchant_id::text, COALESCE(s.member_id::text, ''),
		        CASE WHEN s.member_id IS NULL THEN s.role ELSE member.role END,
		        s.csrf_token, COALESCE(member.email, m.email), m.created_at
		 FROM sessions s
		 JOIN merchants m ON m.id = s.merchant_id
		 LEFT JOIN merchant_members member ON member.id = s.member_id
		 WHERE s.token_hash = $1 AND s.expires_at > now() AND s.revoked_at IS NULL
		   AND (s.member_id IS NULL OR member.status = 'active')`,
		tokenHash).Scan(&session.ID, &session.MerchantID, &session.MemberID, &session.Role,
		&session.CSRFToken, &session.Email, &session.MerchantCreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthSession{}, ErrNotFound
	}
	return session, err
}

func (s *Store) DeleteSession(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	return err
}

// ListSessions returns a merchant's live sessions, newest first. Expired and
// revoked rows are omitted.
func (s *Store) ListSessions(ctx context.Context, merchantID string, limit int) ([]SessionSummary, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT s.id::text, COALESCE(s.member_id::text, ''), COALESCE(member.email, m.email),
		        CASE WHEN s.member_id IS NULL THEN s.role ELSE member.role END,
		        COALESCE(s.user_agent, ''), COALESCE(s.ip, ''), s.last_seen_at, s.created_at, s.expires_at
		 FROM sessions s
		 JOIN merchants m ON m.id = s.merchant_id
		 LEFT JOIN merchant_members member ON member.id = s.member_id
		 WHERE s.merchant_id = $1 AND s.expires_at > now() AND s.revoked_at IS NULL
		   AND (s.member_id IS NULL OR member.status = 'active')
		 ORDER BY s.created_at DESC
		 LIMIT $2`, merchantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sessions := make([]SessionSummary, 0, 4)
	for rows.Next() {
		var session SessionSummary
		if err := rows.Scan(&session.ID, &session.MemberID, &session.Email, &session.Role,
			&session.UserAgent, &session.IP, &session.LastSeenAt, &session.CreatedAt,
			&session.ExpiresAt); err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}
	return sessions, rows.Err()
}

// RevokeSession ends one session inside a merchant. Signing out the session you
// are using is done with DeleteSession instead.
func (s *Store) RevokeSession(ctx context.Context, merchantID, sessionID string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE sessions SET revoked_at = now()
		 WHERE merchant_id = $1 AND id = $2 AND revoked_at IS NULL`, merchantID, sessionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// RevokeOtherSessions ends every session except the one given, returning how many
// were ended. This is "sign out everywhere else".
func (s *Store) RevokeOtherSessions(ctx context.Context, merchantID, keepSessionID string) (int64, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE sessions SET revoked_at = now()
		 WHERE merchant_id = $1 AND id <> $2 AND revoked_at IS NULL AND expires_at > now()`,
		merchantID, keepSessionID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// RevokeAllSessions ends every session for one principal — the owner when
// memberID is empty, otherwise that member. A password reset does this: whoever
// holds an old session, including the person who forgot the password, has to
// sign in again with the new one.
func (s *Store) RevokeAllSessions(ctx context.Context, merchantID, memberID string) (int64, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE sessions SET revoked_at = now()
		 WHERE merchant_id = $1
		   AND ((member_id IS NULL AND $2 = '') OR member_id = NULLIF($2, '')::uuid)
		   AND revoked_at IS NULL AND expires_at > now()`,
		merchantID, memberID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// TouchSession records activity and, when it is missing, fills in the address and
// user agent the session was actually used from. It writes at most once every
// few minutes so that a busy dashboard does not turn every request into a write.
func (s *Store) TouchSession(ctx context.Context, sessionID, ip, userAgent string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE sessions
		 SET last_seen_at = now(),
		     ip = COALESCE(NULLIF(ip, ''), NULLIF($2, '')),
		     user_agent = COALESCE(NULLIF(user_agent, ''), NULLIF($3, ''))
		 WHERE id = $1 AND (last_seen_at IS NULL OR last_seen_at < now() - interval '5 minutes')`,
		sessionID, ip, userAgent)
	return err
}

// OwnerLastSeen returns the owner's most recent sign-in.
//
// The owner is the merchant row itself and has no member row, so its sessions
// are the ones with no member_id. "Last sign-in" is the newest activity across
// those, falling back to when the session was created for one that has not been
// used since. Revoked sessions still count: the sign-in did happen.
func (s *Store) OwnerLastSeen(ctx context.Context, merchantID string) (*time.Time, error) {
	var at *time.Time
	err := s.pool.QueryRow(ctx,
		`SELECT max(COALESCE(last_seen_at, created_at)) FROM sessions
		 WHERE merchant_id = $1 AND member_id IS NULL`, merchantID).Scan(&at)
	return at, err
}
