package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"paylix/server/internal/store"
)

func TestAdminCommands(t *testing.T) {
	databaseURL := os.Getenv("PAYLIX_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PAYLIX_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	if err := store.Migrate(databaseURL); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	st, err := store.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	ownerEmail := fmt.Sprintf("owner-%s@example.test", uuid.NewString())
	memberEmail := fmt.Sprintf("member-%s@example.test", uuid.NewString())
	merchant, err := st.CreateMerchant(ctx, ownerEmail, "not-a-real-hash")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = st.Pool().Exec(context.Background(), `DELETE FROM merchants WHERE id = $1`, merchant.ID)
	})
	memberID := uuid.NewString()
	if _, err := st.Pool().Exec(ctx,
		`INSERT INTO merchant_members (id, merchant_id, email, password_hash, role, status)
		 VALUES ($1, $2, $3, 'not-a-real-hash', 'operator', 'active')`,
		memberID, merchant.ID, memberEmail); err != nil {
		t.Fatal(err)
	}
	ownerSession, memberSession := uuid.NewString(), uuid.NewString()
	for _, item := range []struct {
		id       string
		memberID any
	}{
		{ownerSession, nil},
		{memberSession, memberID},
	} {
		if _, err := st.Pool().Exec(ctx,
			`INSERT INTO sessions (id, merchant_id, member_id, token_hash, csrf_token, expires_at)
			 VALUES ($1, $2, $3::uuid, $4, 'csrf', now() + interval '1 day')`,
			item.id, merchant.ID, item.memberID, []byte(uuid.NewString())); err != nil {
			t.Fatal(err)
		}
	}
	ownerTOTP, memberTOTP := uuid.NewString(), uuid.NewString()
	if _, err := st.Pool().Exec(ctx,
		`INSERT INTO totp_credentials (id, merchant_id, secret_encrypted) VALUES ($1, $2, '\x00')`,
		ownerTOTP, merchant.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Pool().Exec(ctx,
		`INSERT INTO totp_credentials (id, merchant_id, member_id, secret_encrypted) VALUES ($1, $2, $3, '\x00')`,
		memberTOTP, merchant.ID, memberID); err != nil {
		t.Fatal(err)
	}

	exec := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := run(ctx, st, args, &out); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return out.String()
	}

	ops := exec("ops")
	for _, want := range []string{"webhook_queue_depth=", "webhook_failing=", "unmatched_sms=", "open_fraud_events="} {
		if !strings.Contains(ops, want) {
			t.Fatalf("ops output is missing %q: %s", want, ops)
		}
	}

	list := exec("list-members", ownerEmail)
	if !strings.Contains(list, ownerEmail) || !strings.Contains(list, memberEmail) || !strings.Contains(list, "operator") {
		t.Fatalf("member list is incomplete: %s", list)
	}
	byID := exec("list-members", merchant.ID)
	if !strings.Contains(byID, memberEmail) {
		t.Fatalf("member list by merchant id is incomplete: %s", byID)
	}

	// Verifying each principal marks the right row.
	if out := exec("verify-email", ownerEmail); !strings.Contains(out, "verified") {
		t.Fatalf("verify-email output: %s", out)
	}
	if out := exec("verify-email", memberEmail); !strings.Contains(out, "verified") {
		t.Fatalf("verify-email member output: %s", out)
	}
	verified, err := st.EmailVerified(ctx, merchant.ID, "")
	if err != nil || !verified {
		t.Fatalf("owner email is not verified: %v, %v", verified, err)
	}
	verified, err = st.EmailVerified(ctx, merchant.ID, memberID)
	if err != nil || !verified {
		t.Fatalf("member email is not verified: %v, %v", verified, err)
	}

	// Revoking the member ends only the member's session.
	memberRevoke := exec("revoke-sessions", memberEmail)
	if !strings.Contains(memberRevoke, "1 live session") {
		t.Fatalf("revoke-sessions output: %s", memberRevoke)
	}
	var ownerRevoked, memberRevoked bool
	if err := st.Pool().QueryRow(ctx, `SELECT revoked_at IS NOT NULL FROM sessions WHERE id = $1`, ownerSession).Scan(&ownerRevoked); err != nil {
		t.Fatal(err)
	}
	if err := st.Pool().QueryRow(ctx, `SELECT revoked_at IS NOT NULL FROM sessions WHERE id = $1`, memberSession).Scan(&memberRevoked); err != nil {
		t.Fatal(err)
	}
	if ownerRevoked || !memberRevoked {
		t.Fatalf("revoke-sessions touched the wrong sessions: owner=%v member=%v", ownerRevoked, memberRevoked)
	}

	// Resetting the owner's second factor must not remove the member's.
	if out := exec("reset-totp", ownerEmail); !strings.Contains(out, "two-factor removed") {
		t.Fatalf("reset-totp owner output: %s", out)
	}
	var ownerTOTPExists, memberTOTPExists bool
	if err := st.Pool().QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM totp_credentials WHERE id = $1)`, ownerTOTP).Scan(&ownerTOTPExists); err != nil {
		t.Fatal(err)
	}
	if ownerTOTPExists {
		t.Fatal("resetting the owner's two-factor left the owner's enrolment in place")
	}
	if err := st.Pool().QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM totp_credentials WHERE id = $1)`, memberTOTP).Scan(&memberTOTPExists); err != nil {
		t.Fatal(err)
	}
	if !memberTOTPExists {
		t.Fatal("resetting the owner's two-factor removed the member's enrolment")
	}
	if out := exec("reset-totp", memberEmail); !strings.Contains(out, "two-factor removed") {
		t.Fatalf("reset-totp member output: %s", out)
	}
	if err := st.Pool().QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM totp_credentials WHERE id = $1)`, memberTOTP).Scan(&memberTOTPExists); err != nil {
		t.Fatal(err)
	}
	if memberTOTPExists {
		t.Fatal("resetting the member's two-factor left the enrolment in place")
	}

	// Every action left an admin audit row.
	var audits int
	if err := st.Pool().QueryRow(ctx,
		`SELECT count(*) FROM audit_logs WHERE merchant_id = $1 AND actor_type = 'admin' AND actor_id = $2
		   AND action IN ('admin.email_verified', 'admin.sessions_revoked', 'admin.totp_reset')`,
		merchant.ID, adminActor).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 5 {
		t.Fatalf("admin audit rows = %d, want 5 (2 verify, 1 revoke, 2 reset)", audits)
	}

	if _, err := resolvePrincipal(ctx, st, "nobody-"+uuid.NewString()+"@example.test"); err == nil {
		t.Fatal("an unknown email resolved to a principal")
	}
}
