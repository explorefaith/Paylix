package httpx

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/crypto"
)

// The daily summary is built from real counts, renders in English and Bangla,
// and is sent once per merchant per day.
func TestDailySummaryMail(t *testing.T) {
	srv := newTestServer(t)
	ctx := context.Background()
	mail := &captureMailer{}
	srv.mail = mail

	email := fmt.Sprintf("summary-%s@example.test", uuid.NewString())
	hash, err := crypto.HashPassword("a-perfectly-long-password")
	if err != nil {
		t.Fatal(err)
	}
	merchant, err := srv.store.CreateMerchant(ctx, email, hash)
	if err != nil {
		t.Fatal(err)
	}
	// Only a verified inbox receives alert mail.
	if _, err := srv.store.Pool().Exec(ctx, `UPDATE merchants SET email_verified_at = now() WHERE id = $1`, merchant.ID); err != nil {
		t.Fatal(err)
	}
	unverifiedEmail := fmt.Sprintf("summary-unverified-%s@example.test", uuid.NewString())
	if _, err := srv.store.CreateMerchant(ctx, unverifiedEmail, hash); err != nil {
		t.Fatal(err)
	}

	start, end, date := summaryDateWindow(time.Now())
	at := start.Add(2 * time.Hour)
	if at.After(end) {
		t.Fatal("test window is invalid")
	}
	insert := func(trxID, state string, amount int64) {
		t.Helper()
		if _, err := srv.store.Pool().Exec(ctx,
			`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, occurred_at, state, risk_score, risk_level, created_at)
			 VALUES ($1, 'bkash', $2, $3, '01700000000', $4, $5, 0, 'none', $4)`,
			merchant.ID, trxID, amount, at, state); err != nil {
			t.Fatal(err)
		}
	}
	suffix := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:8])
	insert("SUM1"+suffix, "VERIFIED", 125000)
	insert("SUM2"+suffix, "VERIFIED", 50000)
	insert("SUM3"+suffix, "UNDER_REVIEW", 30000)
	insert("SUM4"+suffix, "REJECTED", 20000)
	insert("SUM5"+suffix, "FRAUD_SUSPECTED", 10000)
	if _, err := srv.store.Pool().Exec(ctx,
		`INSERT INTO devices (id, merchant_id, name, secret_encrypted, created_at, last_seen_at, monitoring_enabled)
		 VALUES ($1, $2, 'Shop phone', '\x00', now() - interval '2 hours', now() - interval '30 minutes', true)`,
		uuid.NewString(), merchant.ID); err != nil {
		t.Fatal(err)
	}

	srv.sendDailySummaries(ctx)
	var found *capturedMail
	for _, message := range mail.snapshot() {
		if message.to == email {
			copy := message
			found = &copy
		}
	}
	if found == nil {
		t.Fatal("no daily summary mail was sent to the merchant")
	}
	for _, want := range []string{
		"SwipPay daily summary for " + date,
		"Verified payments: 2 (Tk 1750.00)",
		"Under review: 1",
		"Rejected: 1",
		"Suspicious: 1",
		"Offline phones: 1",
		"দৈনিক সারসংক্ষেপ",
		"যাচাই হয়েছে: 2টি (৳ 1750.00)",
		"অফলাইন ফোন: 1টি",
	} {
		if !strings.Contains(found.body, want) {
			t.Fatalf("daily summary is missing %q:\n%s", want, found.body)
		}
	}

	// A second run the same day does not send a second copy.
	srv.sendDailySummaries(ctx)
	count := 0
	for _, message := range mail.snapshot() {
		if message.to == email {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("daily summary sent %d times in one day, want 1", count)
	}
	for _, message := range mail.snapshot() {
		if message.to == unverifiedEmail {
			t.Fatal("a daily summary was mailed to an unverified inbox")
		}
	}
}
