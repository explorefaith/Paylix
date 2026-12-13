package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

// uniqueCode returns a distinct invitation code hash. Invite codes are unique in
// the database, so a repeated run must not reuse a value an earlier run stored.
func uniqueCode() []byte {
	return []byte("invite-code-" + uuid.NewString())
}

// The workspace model: owners, members, one-time invitations, sessions that name
// their role, and two-factor credentials. These run against a real PostgreSQL
// database, because the guarantees under test are database guarantees (a
// conditional update consuming a code once, a partial unique index, a cascade).
func workspaceStore(t *testing.T) (*Store, Merchant) {
	t.Helper()
	databaseURL := os.Getenv("PAYLIX_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PAYLIX_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	if err := Migrate(databaseURL); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	st, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	merchant, err := st.CreateMerchant(ctx, fmt.Sprintf("workspace-%s@example.test", uuid.NewString()), "not-a-real-hash")
	if err != nil {
		t.Fatal(err)
	}
	return st, merchant
}

func TestInviteIsConsumedExactlyOnce(t *testing.T) {
	st, merchant := workspaceStore(t)
	ctx := context.Background()

	email := fmt.Sprintf("member-%s@example.test", uuid.NewString())
	codeHash := uniqueCode()
	invite, err := st.CreateInvite(ctx, merchant.ID, email, RoleOperator, codeHash, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if invite.Role != RoleOperator {
		t.Fatalf("invite role = %s", invite.Role)
	}

	// A wrong code matches nothing.
	if _, err := st.ConsumeInvite(ctx, []byte("a different code hash value 00000000000"), "hash"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a wrong invite code returned %v", err)
	}

	member, err := st.ConsumeInvite(ctx, codeHash, "member-password-hash")
	if err != nil {
		t.Fatal(err)
	}
	if member.Role != RoleOperator || member.Status != "active" || member.MerchantID != merchant.ID {
		t.Fatalf("member after accept = %#v", member)
	}
	if member.LastLoginAt == nil {
		t.Fatal("accepting an invitation should count as the first sign-in")
	}

	// The same code cannot be used twice, even though the hash still exists.
	if _, err := st.ConsumeInvite(ctx, codeHash, "second-password-hash"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a spent invite code returned %v", err)
	}

	// The email is now taken, which is what stops a second account on it.
	if taken, err := st.EmailTaken(ctx, email); err != nil || !taken {
		t.Fatalf("EmailTaken(%s) = %v, %v", email, taken, err)
	}
	if taken, err := st.EmailTaken(ctx, merchant.Email); err != nil || !taken {
		t.Fatalf("the owner's email was reported as free: %v, %v", taken, err)
	}

	members, err := st.ListMembers(ctx, merchant.ID, 10)
	if err != nil || len(members) != 1 {
		t.Fatalf("members = %#v, err %v", members, err)
	}
}

func TestExpiredAndRevokedInvitesAreRefused(t *testing.T) {
	st, merchant := workspaceStore(t)
	ctx := context.Background()

	expiredHash := uniqueCode()
	if _, err := st.CreateInvite(ctx, merchant.ID, fmt.Sprintf("late-%s@example.test", uuid.NewString()),
		RoleViewer, expiredHash, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ConsumeInvite(ctx, expiredHash, "hash"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("an expired invitation was accepted: %v", err)
	}

	liveHash := uniqueCode()
	invite, err := st.CreateInvite(ctx, merchant.ID, fmt.Sprintf("revoked-%s@example.test", uuid.NewString()),
		RoleViewer, liveHash, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.RevokeInvite(ctx, merchant.ID, invite.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ConsumeInvite(ctx, liveHash, "hash"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a revoked invitation was accepted: %v", err)
	}
	// Revoking twice is a not-found rather than a silent success.
	if err := st.RevokeInvite(ctx, merchant.ID, invite.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoking twice returned %v", err)
	}
}

func TestMemberRoleChangesAndRemoval(t *testing.T) {
	st, merchant := workspaceStore(t)
	ctx := context.Background()

	email := fmt.Sprintf("role-%s@example.test", uuid.NewString())
	member, err := st.ConsumeInvite(ctx, func() []byte {
		hash := uniqueCode()
		if _, err := st.CreateInvite(ctx, merchant.ID, email, RoleViewer, hash, time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		return hash
	}(), "hash")
	if err != nil {
		t.Fatal(err)
	}

	promoted, err := st.SetMemberRole(ctx, merchant.ID, member.ID, RoleAdmin)
	if err != nil || promoted.Role != RoleAdmin {
		t.Fatalf("promote = %#v, %v", promoted, err)
	}
	// Another merchant cannot touch this member.
	other, err := st.CreateMerchant(ctx, fmt.Sprintf("other-%s@example.test", uuid.NewString()), "hash")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetMemberRole(ctx, other.ID, member.ID, RoleViewer); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a foreign merchant changed a member: %v", err)
	}

	if err := st.DeleteMember(ctx, merchant.ID, member.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.MemberByID(ctx, merchant.ID, member.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a removed member is still readable: %v", err)
	}
	if err := st.DeleteMember(ctx, merchant.ID, member.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("removing twice returned %v", err)
	}
}

func TestSessionsCarryRoleAndCanBeRevoked(t *testing.T) {
	st, merchant := workspaceStore(t)
	ctx := context.Background()

	email := fmt.Sprintf("session-%s@example.test", uuid.NewString())
	codeHash := uniqueCode()
	if _, err := st.CreateInvite(ctx, merchant.ID, email, RoleOperator, codeHash, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	member, err := st.ConsumeInvite(ctx, codeHash, "hash")
	if err != nil {
		t.Fatal(err)
	}

	// Token hashes are unique in the database, so each run uses fresh ones.
	owner := []byte("owner-token-" + uuid.NewString())
	memberToken := []byte("member-token-" + uuid.NewString())
	expires := time.Now().Add(time.Hour)
	if err := st.CreateSessionRecord(ctx, SessionRecord{
		MerchantID: merchant.ID, Role: RoleOwner, TokenHash: owner, CSRF: "csrf-owner",
		ExpiresAt: expires, UserAgent: "test-agent", IP: "127.0.0.1",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateSessionRecord(ctx, SessionRecord{
		MerchantID: merchant.ID, MemberID: member.ID, Role: RoleOperator, TokenHash: memberToken,
		CSRF: "csrf-member", ExpiresAt: expires, UserAgent: "member-agent", IP: "127.0.0.2",
	}); err != nil {
		t.Fatal(err)
	}

	ownerSession, err := st.SessionByToken(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	if ownerSession.Role != RoleOwner || ownerSession.MemberID != "" {
		t.Fatalf("owner session = %#v", ownerSession)
	}
	memberSession, err := st.SessionByToken(ctx, memberToken)
	if err != nil {
		t.Fatal(err)
	}
	if memberSession.Role != RoleOperator || memberSession.MemberID != member.ID || memberSession.Email != email {
		t.Fatalf("member session = %#v", memberSession)
	}

	sessions, err := st.ListSessions(ctx, merchant.ID, 10)
	if err != nil || len(sessions) != 2 {
		t.Fatalf("sessions = %#v, err %v", sessions, err)
	}
	if sessions[0].Email == "" || sessions[0].Role == "" {
		t.Fatalf("a session row is missing its identity: %#v", sessions[0])
	}

	revoked, err := st.RevokeOtherSessions(ctx, merchant.ID, ownerSession.ID)
	if err != nil || revoked != 1 {
		t.Fatalf("sign out elsewhere revoked %d sessions, err %v", revoked, err)
	}
	if _, err := st.SessionByToken(ctx, memberToken); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a revoked session still resolves: %v", err)
	}

	// Removing the member takes their sessions with them.
	if err := st.DeleteMember(ctx, merchant.ID, member.ID); err != nil {
		t.Fatal(err)
	}
	if remaining, err := st.ListSessions(ctx, merchant.ID, 10); err != nil || len(remaining) != 1 {
		t.Fatalf("sessions after removing the member = %#v, err %v", remaining, err)
	}
}

// A member who was removed while signed in must not keep working, and an owner
// and a member can each have their own two-factor credential.
func TestTwoFactorCredentialLifecycle(t *testing.T) {
	st, merchant := workspaceStore(t)
	ctx := context.Background()

	email := fmt.Sprintf("totp-%s@example.test", uuid.NewString())
	codeHash := uniqueCode()
	if _, err := st.CreateInvite(ctx, merchant.ID, email, RoleAdmin, codeHash, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	member, err := st.ConsumeInvite(ctx, codeHash, "hash")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := st.TOTPFor(ctx, merchant.ID, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the owner unexpectedly has two-factor: %v", err)
	}
	if err := st.SaveTOTPSecret(ctx, merchant.ID, "", []byte("owner-secret")); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveTOTPSecret(ctx, merchant.ID, member.ID, []byte("member-secret")); err != nil {
		t.Fatal(err)
	}
	owner, err := st.TOTPFor(ctx, merchant.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	memberCredential, err := st.TOTPFor(ctx, merchant.ID, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if string(owner.SecretEncrypted) != "owner-secret" || string(memberCredential.SecretEncrypted) != "member-secret" {
		t.Fatal("the owner and the member did not get separate credentials")
	}
	if owner.ConfirmedAt != nil || memberCredential.ConfirmedAt != nil {
		t.Fatal("a fresh enrolment must start unconfirmed")
	}

	// Enrolling again replaces the pending secret rather than stacking rows.
	if err := st.SaveTOTPSecret(ctx, merchant.ID, member.ID, []byte("replacement-secret")); err != nil {
		t.Fatal(err)
	}
	if again, err := st.TOTPFor(ctx, merchant.ID, member.ID); err != nil || string(again.SecretEncrypted) != "replacement-secret" {
		t.Fatalf("re-enrolment = %#v, err %v", again, err)
	}

	if err := st.ConfirmTOTP(ctx, merchant.ID, member.ID, [][]byte{[]byte("recovery-one"), []byte("recovery-two")}); err != nil {
		t.Fatal(err)
	}
	confirmed, err := st.TOTPFor(ctx, merchant.ID, member.ID)
	if err != nil || confirmed.ConfirmedAt == nil || len(confirmed.RecoveryHashes) != 2 {
		t.Fatalf("confirmed credential = %#v, err %v", confirmed, err)
	}
	if err := st.ConfirmTOTP(ctx, merchant.ID, "00000000-0000-0000-0000-000000000000", nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("confirming for an unknown member returned %v", err)
	}

	// A step can be spent once, which is what stops a code being replayed within
	// its own thirty second window.
	if ok, err := st.AcceptTOTPStep(ctx, confirmed.ID, 100); err != nil || !ok {
		t.Fatalf("first use of a step = %v, %v", ok, err)
	}
	if ok, err := st.AcceptTOTPStep(ctx, confirmed.ID, 100); err != nil || ok {
		t.Fatalf("the same step was accepted twice: %v, %v", ok, err)
	}
	if ok, err := st.AcceptTOTPStep(ctx, confirmed.ID, 99); err != nil || ok {
		t.Fatalf("an older step was accepted: %v, %v", ok, err)
	}
	if ok, err := st.AcceptTOTPStep(ctx, confirmed.ID, 101); err != nil || !ok {
		t.Fatalf("a later step was refused: %v, %v", ok, err)
	}

	// A recovery code works once.
	if ok, err := st.ConsumeRecoveryCode(ctx, confirmed.ID, []byte("recovery-one")); err != nil || !ok {
		t.Fatalf("first recovery use = %v, %v", ok, err)
	}
	if ok, err := st.ConsumeRecoveryCode(ctx, confirmed.ID, []byte("recovery-one")); err != nil || ok {
		t.Fatalf("a recovery code was accepted twice: %v, %v", ok, err)
	}
	if ok, err := st.ConsumeRecoveryCode(ctx, confirmed.ID, []byte("not-a-real-code")); err != nil || ok {
		t.Fatalf("a wrong recovery code was accepted: %v, %v", ok, err)
	}

	if err := st.DeleteTOTP(ctx, merchant.ID, member.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.TOTPFor(ctx, merchant.ID, member.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("two-factor survived being disabled: %v", err)
	}
}
