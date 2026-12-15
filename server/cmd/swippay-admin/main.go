// Command swippay-admin is the operator's tool for the jobs a seller cannot do
// from the dashboard: the path back into an account whose password AND second
// factor are both lost, and a look at the queues.
//
// Every change writes an audit_logs row with actor_type 'admin' and prints what
// it did. It talks to the same database as the API and needs DATABASE_URL from
// the environment (the same .env the API reads).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"paylix/server/internal/config"
	"paylix/server/internal/store"
)

const adminActor = "swippay-admin"

type principal struct {
	MerchantID string
	MemberID   string
	Role       string
	Email      string
}

func isOwner(p principal) bool { return p.MemberID == "" }

func resolvePrincipal(ctx context.Context, st *store.Store, email string) (principal, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return principal{}, errors.New("an account email is required")
	}
	var p principal
	err := st.Pool().QueryRow(ctx,
		`SELECT id::text, email FROM merchants WHERE email = $1`, email).Scan(&p.MerchantID, &p.Email)
	if err == nil {
		p.Role = store.RoleOwner
		return p, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return principal{}, err
	}
	err = st.Pool().QueryRow(ctx,
		`SELECT merchant_id::text, id::text, role, email FROM merchant_members WHERE email = $1`, email).
		Scan(&p.MerchantID, &p.MemberID, &p.Role, &p.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return principal{}, fmt.Errorf("no account or member with email %q", email)
	}
	if err != nil {
		return principal{}, err
	}
	return p, nil
}

func writeAudit(ctx context.Context, st *store.Store, p principal, action, subjectType, subjectID string, detail map[string]any) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = st.Pool().Exec(ctx,
		`INSERT INTO audit_logs (merchant_id, actor_type, actor_id, action, subject_type, subject_id, detail)
		 VALUES ($1, 'admin', $2, $3, $4, $5, $6::jsonb)`,
		p.MerchantID, adminActor, action, subjectType, subjectID, string(raw))
	return err
}

func subjectTypeOf(p principal) string {
	if isOwner(p) {
		return "merchant"
	}
	return "member"
}

func subjectIDOf(p principal) string {
	if isOwner(p) {
		return p.MerchantID
	}
	return p.MemberID
}

// run dispatches one command. Keeping it free of os.Exit and globals is what
// lets the integration test drive every command against a real database.
func run(ctx context.Context, st *store.Store, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "ops":
		var queue, failing, unmatched, fraud int64
		err := st.Pool().QueryRow(ctx,
			`SELECT
			   (SELECT count(*) FROM webhook_deliveries WHERE delivered_at IS NULL),
			   (SELECT count(*) FROM webhook_deliveries WHERE delivered_at IS NULL AND attempt > 0),
			   (SELECT count(*) FROM messages WHERE status = 'unparsed'),
			   (SELECT count(*) FROM fraud_events WHERE state = 'open')`).
			Scan(&queue, &failing, &unmatched, &fraud)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "webhook_queue_depth=%d\nwebhook_failing=%d\nunmatched_sms=%d\nopen_fraud_events=%d\n",
			queue, failing, unmatched, fraud)
		return nil

	case "list-members":
		if len(args) != 2 {
			return errors.New("usage: swippay-admin list-members <merchant-email-or-id>")
		}
		var merchantID string
		err := st.Pool().QueryRow(ctx,
			`SELECT id::text FROM merchants WHERE email = lower($1) OR id::text = $1`, strings.TrimSpace(args[1])).
			Scan(&merchantID)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("no merchant matches %q", args[1])
		}
		if err != nil {
			return err
		}
		rows, err := st.Pool().Query(ctx,
			`SELECT email, role, status FROM (
			   SELECT email, 'owner' AS role, 'active' AS status, created_at, 0 AS ord
			   FROM merchants WHERE id = $1
			   UNION ALL
			   SELECT email, role, status, created_at, 1 AS ord
			   FROM merchant_members WHERE merchant_id = $1
			 ) people ORDER BY ord, created_at`, merchantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var email, role, status string
			if err := rows.Scan(&email, &role, &status); err != nil {
				return err
			}
			fmt.Fprintf(out, "%s\t%s\t%s\n", role, email, status)
		}
		return rows.Err()

	case "verify-email":
		if len(args) != 2 {
			return errors.New("usage: swippay-admin verify-email <email>")
		}
		p, err := resolvePrincipal(ctx, st, args[1])
		if err != nil {
			return err
		}
		if isOwner(p) {
			_, err = st.Pool().Exec(ctx,
				`UPDATE merchants SET email_verified_at = COALESCE(email_verified_at, now()) WHERE id = $1`, p.MerchantID)
		} else {
			_, err = st.Pool().Exec(ctx,
				`UPDATE merchant_members SET email_verified_at = COALESCE(email_verified_at, now()), updated_at = now()
				 WHERE merchant_id = $1 AND id = $2`, p.MerchantID, p.MemberID)
		}
		if err != nil {
			return err
		}
		if err := writeAudit(ctx, st, p, "admin.email_verified", subjectTypeOf(p), subjectIDOf(p), map[string]any{
			"email": p.Email, "role": p.Role,
		}); err != nil {
			return err
		}
		fmt.Fprintf(out, "email verified for %s (%s)\n", p.Email, p.Role)
		return nil

	case "revoke-sessions":
		if len(args) != 2 {
			return errors.New("usage: swippay-admin revoke-sessions <email>")
		}
		p, err := resolvePrincipal(ctx, st, args[1])
		if err != nil {
			return err
		}
		tag, err := st.Pool().Exec(ctx,
			`UPDATE sessions SET revoked_at = now()
			 WHERE merchant_id = $1 AND revoked_at IS NULL AND expires_at > now()
			   AND ((member_id IS NULL AND $2 = '') OR member_id = NULLIF($2, '')::uuid)`,
			p.MerchantID, p.MemberID)
		if err != nil {
			return err
		}
		revoked := tag.RowsAffected()
		if err := writeAudit(ctx, st, p, "admin.sessions_revoked", subjectTypeOf(p), subjectIDOf(p), map[string]any{
			"email": p.Email, "sessions_revoked": revoked,
		}); err != nil {
			return err
		}
		fmt.Fprintf(out, "revoked %d live session(s) for %s (%s)\n", revoked, p.Email, p.Role)
		return nil

	case "reset-totp":
		if len(args) != 2 {
			return errors.New("usage: swippay-admin reset-totp <email>")
		}
		p, err := resolvePrincipal(ctx, st, args[1])
		if err != nil {
			return err
		}
		tag, err := st.Pool().Exec(ctx,
			`DELETE FROM totp_credentials
			 WHERE merchant_id = $1 AND ((member_id IS NULL AND $2 = '') OR member_id = NULLIF($2, '')::uuid)`,
			p.MerchantID, p.MemberID)
		if err != nil {
			return err
		}
		removed := tag.RowsAffected()
		if err := writeAudit(ctx, st, p, "admin.totp_reset", subjectTypeOf(p), subjectIDOf(p), map[string]any{
			"email": p.Email, "removed": removed,
		}); err != nil {
			return err
		}
		if removed == 0 {
			fmt.Fprintf(out, "no two-factor enrolment existed for %s (%s)\n", p.Email, p.Role)
		} else {
			fmt.Fprintf(out, "two-factor removed for %s (%s)\n", p.Email, p.Role)
		}
		return nil

	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
}

const usage = `usage: swippay-admin <command> [argument]

  ops                             queue depth, failing deliveries, unmatched SMS, open fraud events
  list-members <merchant>         list the owner and members (merchant email or id)
  verify-email <email>            mark an owner's or member's email as verified
  revoke-sessions <email>         end every live sign-in for one principal
  reset-totp <email>              remove two-factor enrolment for one principal`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if !cfg.SkipMigrate {
		if err := store.Migrate(cfg.DatabaseURL); err != nil {
			log.Fatal(err)
		}
	}
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	if err := run(ctx, st, os.Args[1:], os.Stdout); err != nil {
		log.Fatal(err)
	}
}
