package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// TOTPCredential is one person's two-factor state. The owner has no member row,
// so MemberID is empty for the owner's credential.
type TOTPCredential struct {
	ID              string
	MerchantID      string
	MemberID        string
	SecretEncrypted []byte
	ConfirmedAt     *time.Time
	RecoveryHashes  [][]byte
	LastUsedStep    *int64
}

// SaveTOTPSecret stores an unconfirmed secret only when the person has no
// confirmed credential yet. When one is already confirmed the existing row is
// kept untouched and ErrConflict is returned, so calling setup again can
// never silently turn a protected account back into a password-only one.
// To replace a confirmed credential the owner must first disable it with a
// live code (see the disable handler).
func (s *Store) SaveTOTPSecret(ctx context.Context, merchantID, memberID string, secretEncrypted []byte) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var confirmedAt *time.Time
	err = tx.QueryRow(ctx,
		`SELECT confirmed_at FROM totp_credentials
		 WHERE merchant_id = $1 AND member_id IS NOT DISTINCT FROM $2
		 FOR UPDATE`,
		merchantID, nullIfEmpty(memberID)).Scan(&confirmedAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil && confirmedAt != nil {
		return ErrConflict
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM totp_credentials WHERE merchant_id = $1 AND member_id IS NOT DISTINCT FROM $2`,
		merchantID, nullIfEmpty(memberID)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO totp_credentials (merchant_id, member_id, secret_encrypted)
		 VALUES ($1, $2, $3)`,
		merchantID, nullIfEmpty(memberID), secretEncrypted); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ConfirmTOTP marks the current secret confirmed and stores the hashed recovery
// codes. The caller generates and shows the codes; only their hashes are kept.
func (s *Store) ConfirmTOTP(ctx context.Context, merchantID, memberID string, recoveryHashes [][]byte) error {
	hashes := recoveryHashes
	if hashes == nil {
		hashes = [][]byte{}
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE totp_credentials
		 SET confirmed_at = now(), recovery_code_hashes = $3, last_used_step = NULL
		 WHERE merchant_id = $1 AND member_id IS NOT DISTINCT FROM $2`,
		merchantID, nullIfEmpty(memberID), hashes)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// TOTPFor reads a person's two-factor credential, confirmed or not.
func (s *Store) TOTPFor(ctx context.Context, merchantID, memberID string) (TOTPCredential, error) {
	var credential TOTPCredential
	var storedMemberID *string
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, merchant_id::text, member_id::text, secret_encrypted, confirmed_at,
		        recovery_code_hashes, last_used_step
		 FROM totp_credentials
		 WHERE merchant_id = $1 AND member_id IS NOT DISTINCT FROM $2`,
		merchantID, nullIfEmpty(memberID)).Scan(
		&credential.ID, &credential.MerchantID, &storedMemberID, &credential.SecretEncrypted,
		&credential.ConfirmedAt, &credential.RecoveryHashes, &credential.LastUsedStep)
	if errors.Is(err, pgx.ErrNoRows) {
		return TOTPCredential{}, ErrNotFound
	}
	if storedMemberID != nil {
		credential.MemberID = *storedMemberID
	}
	return credential, err
}

// DeleteTOTP removes two-factor for one person.
func (s *Store) DeleteTOTP(ctx context.Context, merchantID, memberID string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM totp_credentials WHERE merchant_id = $1 AND member_id IS NOT DISTINCT FROM $2`,
		merchantID, nullIfEmpty(memberID))
	return err
}

// AcceptTOTPStep records that a time step was used for one credential. It returns
// false when that step, or a later one, was already used, which stops a code from
// being replayed inside its own thirty-second window.
func (s *Store) AcceptTOTPStep(ctx context.Context, credentialID string, step int64) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE totp_credentials SET last_used_step = $2
		 WHERE id = $1 AND (last_used_step IS NULL OR last_used_step < $2)`,
		credentialID, step)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// ConsumeRecoveryCode spends one recovery code. It returns false when the code
// does not match, and the code cannot be used a second time.
func (s *Store) ConsumeRecoveryCode(ctx context.Context, credentialID string, codeHash []byte) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE totp_credentials SET recovery_code_hashes = array_remove(recovery_code_hashes, $2::bytea)
		 WHERE id = $1 AND $2::bytea = ANY(recovery_code_hashes)`,
		credentialID, codeHash)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
