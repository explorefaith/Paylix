package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"paylix/server/internal/store"
)

// Alerts are mailed once per event, and the settings endpoint reflects the
// merchant's choice.
func TestMerchantAlerts(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	headers := map[string]string{"X-CSRF-Token": csrfOf(cookies)}

	// Default is on, and a signed-in merchant can read it.
	read := doJSON(t, srv, "GET", "/v1/merchant/alerts", nil, requestOptions{cookies: cookies})
	if read.Code != http.StatusOK {
		t.Fatalf("read alert settings: %d %s", read.Code, read.Body.String())
	}
	var initial struct {
		AlertEmails bool `json:"alert_emails"`
	}
	if err := json.Unmarshal(read.Body.Bytes(), &initial); err != nil {
		t.Fatal(err)
	}
	if !initial.AlertEmails {
		t.Fatal("alert mail should default to on for a new account")
	}

	// A write without CSRF is refused, and a write without a value is invalid.
	if got := doJSON(t, srv, "PUT", "/v1/merchant/alerts", map[string]any{"enabled": false}, requestOptions{cookies: cookies}); got.Code != http.StatusForbidden {
		t.Fatalf("alert setting write without CSRF = %d", got.Code)
	}
	if got := doJSON(t, srv, "PUT", "/v1/merchant/alerts", map[string]any{}, requestOptions{cookies: cookies, headers: headers}); got.Code != http.StatusBadRequest {
		t.Fatalf("alert setting write without a value = %d", got.Code)
	}
	update := doJSON(t, srv, "PUT", "/v1/merchant/alerts", map[string]any{"enabled": false}, requestOptions{cookies: cookies, headers: headers})
	if update.Code != http.StatusOK || !strings.Contains(update.Body.String(), "false") {
		t.Fatalf("turn alerts off: %d %s", update.Code, update.Body.String())
	}
	audit := doJSON(t, srv, "GET", "/v1/audit-logs?subject_type=merchant", nil, requestOptions{cookies: cookies})
	if audit.Code != http.StatusOK || !strings.Contains(audit.Body.String(), "merchant.alerts_updated") {
		t.Fatalf("alert setting change was not audited: %s", audit.Body.String())
	}

	// Mail delivery is tested against a merchant created directly so the test
	// knows the address and the id it inserts rows for.
	ctx := context.Background()
	email := fmt.Sprintf("alerts-%s@example.test", uuid.NewString())
	merchant, err := srv.store.CreateMerchant(ctx, email, "not-a-real-hash")
	if err != nil {
		t.Fatal(err)
	}
	mail := &captureMailer{}
	srv.mail = mail
	recipient := store.AlertRecipient{MerchantID: merchant.ID, Email: email}

	// A payment under review sends one mail; a second tick does not repeat it.
	if _, err := srv.store.Pool().Exec(ctx,
		`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, occurred_at, state, risk_score, risk_level)
		 VALUES ($1, 'bkash', $2, 125000, '01700000000', now(), 'UNDER_REVIEW', 55, 'medium')`,
		merchant.ID, "REV"+uuid.NewString()[:8]); err != nil {
		t.Fatal(err)
	}
	// An open fraud event sends its own mail.
	if _, err := srv.store.Pool().Exec(ctx,
		`INSERT INTO fraud_events (merchant_id, kind, severity, risk_score, order_id)
		 VALUES ($1, 'unusual_pattern', 'medium', 55, 'order-42')`, merchant.ID); err != nil {
		t.Fatal(err)
	}
	// A monitoring phone that has been silent for half an hour sends a mail.
	deviceID := uuid.NewString()
	if _, err := srv.store.Pool().Exec(ctx,
		`INSERT INTO devices (id, merchant_id, name, secret_encrypted, created_at, last_seen_at, monitoring_enabled)
		 VALUES ($1, $2, 'Shop phone', '\x00', now() - interval '2 hours', now() - interval '30 minutes', true)`,
		deviceID, merchant.ID); err != nil {
		t.Fatal(err)
	}

	srv.sendAlertsFor(ctx, recipient)
	messages := mail.snapshot()
	if len(messages) != 3 {
		t.Fatalf("expected 3 alert mails, got %d: %#v", len(messages), messages)
	}
	for _, message := range messages {
		if message.to != email {
			t.Fatalf("alert went to %q, want %q", message.to, email)
		}
		if !strings.Contains(message.subject, "SwipPay alert") {
			t.Fatalf("alert subject = %q", message.subject)
		}
	}
	subjects := map[string]bool{}
	for _, message := range messages {
		subjects[message.subject] = true
		if !strings.Contains(message.body, "/dashboard") {
			t.Fatalf("alert body has no dashboard link: %s", message.body)
		}
	}
	for _, want := range []string{
		"SwipPay alert: a payment is waiting for review",
		"SwipPay alert: a fraud event needs review",
		"SwipPay alert: your phone has not synced",
	} {
		if !subjects[want] {
			t.Fatalf("missing alert %q in %#v", want, subjects)
		}
	}

	// Second pass: nothing new, so no repeat mail.
	srv.sendAlertsFor(ctx, recipient)
	if again := mail.snapshot(); len(again) != 3 {
		t.Fatalf("alerts repeated on the second pass: %d mails", len(again))
	}

	// A phone that synced after its alert and then went quiet again alerts once
	// more for the new offline period.
	if _, err := srv.store.Pool().Exec(ctx,
		`UPDATE merchant_alert_log SET created_at = now() - interval '2 hours' WHERE kind = 'device_offline'`); err != nil {
		t.Fatal(err)
	}
	srv.sendAlertsFor(ctx, recipient)
	if after := mail.snapshot(); len(after) != 4 {
		t.Fatalf("expected a second offline alert for a new offline period, got %d mails", len(after))
	}

	// Turning alerts off stops delivery for that merchant.
	if _, err := srv.store.SetAlertSettings(ctx, merchant.ID, false); err != nil {
		t.Fatal(err)
	}
	recipients, err := srv.store.AlertRecipients(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range recipients {
		if item.MerchantID == merchant.ID {
			t.Fatal("a merchant with alerts off is still an alert recipient")
		}
	}
}
