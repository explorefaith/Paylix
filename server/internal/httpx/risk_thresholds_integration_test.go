package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"paylix/server/internal/crypto"
	"paylix/server/internal/fraud"
	"paylix/server/internal/store"
	"paylix/server/internal/verify"
)

func TestRiskThresholdsChangeTheDecision(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	headers := map[string]string{"X-CSRF-Token": csrfOf(cookies)}

	read := doJSON(t, srv, "GET", "/v1/merchant/risk-thresholds", nil, requestOptions{cookies: cookies})
	if read.Code != http.StatusOK {
		t.Fatalf("read thresholds: %d %s", read.Code, read.Body.String())
	}
	var initial struct {
		Thresholds struct {
			ReviewFrom     string `json:"review_from"`
			QuarantineFrom string `json:"quarantine_from"`
		} `json:"thresholds"`
	}
	if err := json.Unmarshal(read.Body.Bytes(), &initial); err != nil {
		t.Fatal(err)
	}
	if initial.Thresholds.ReviewFrom != "low" || initial.Thresholds.QuarantineFrom != "high" {
		t.Fatalf("default thresholds = %+v, want low/high", initial.Thresholds)
	}

	// Invalid combinations are refused before anything is stored.
	for _, body := range []map[string]string{
		{"review_from": "high", "quarantine_from": "medium"},
		{"review_from": "none", "quarantine_from": "high"},
		{"review_from": "low", "quarantine_from": "none"},
		{"review_from": "critical", "quarantine_from": "critical"},
	} {
		if got := doJSON(t, srv, "PUT", "/v1/merchant/risk-thresholds", body, requestOptions{cookies: cookies, headers: headers}); got.Code != http.StatusBadRequest {
			t.Fatalf("invalid thresholds %v accepted: %d %s", body, got.Code, got.Body.String())
		}
	}

	// A payment with one earlier fraud event scores 12 (level medium): under the
	// default policy it goes to review. Raising the thresholds makes it verified.
	ctx := context.Background()
	email := fmt.Sprintf("risk-%s@example.test", uuid.NewString())
	password := "a-perfectly-long-password"
	hash, err := crypto.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	merchant, err := srv.store.CreateMerchant(ctx, email, hash)
	if err != nil {
		t.Fatal(err)
	}
	sender := "01700000000"
	// The event makes recentFraudCount return 1 for this payer.
	if _, err := srv.store.Pool().Exec(ctx,
		`INSERT INTO fraud_events (merchant_id, kind, severity, risk_score, identifier_masked, order_id)
		 VALUES ($1, 'unusual_pattern', 'medium', 12, $2, 'old-order')`, merchant.ID, fraud.MaskNumber(sender)); err != nil {
		t.Fatal(err)
	}
	insertPaid := func() string {
		t.Helper()
		trxID := "RISK" + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:8])
		if _, err := srv.store.Pool().Exec(ctx,
			`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, occurred_at, state, risk_score, risk_level)
			 VALUES ($1, 'bkash', $2, 125000, $3, now(), 'SMS_RECEIVED', 12, 'medium')`,
			merchant.ID, trxID, sender); err != nil {
			t.Fatal(err)
		}
		return trxID
	}

	before, err := srv.verify.Verify(ctx, merchant.ID, verify.Request{
		Provider: "bkash", TrxID: insertPaid(), Amount: 125000, OrderID: "order-before",
	})
	if err != nil {
		t.Fatal(err)
	}
	if before.Result != verify.ResultUnderReview {
		t.Fatalf("with default thresholds the test payment resulted in %q, want under_review", before.Result)
	}

	// Move the thresholds: only high risk is reviewed now, critical quarantined.
	update := doJSON(t, srv, "PUT", "/v1/merchant/risk-thresholds",
		map[string]string{"review_from": "high", "quarantine_from": "critical"},
		requestOptions{cookies: cookies, headers: headers})
	if update.Code != http.StatusOK || !strings.Contains(update.Body.String(), `"review_from":"high"`) {
		t.Fatalf("update thresholds: %d %s", update.Code, update.Body.String())
	}
	audit := doJSON(t, srv, "GET", "/v1/audit-logs?subject_type=merchant", nil, requestOptions{cookies: cookies})
	if audit.Code != http.StatusOK || !strings.Contains(audit.Body.String(), "merchant.risk_thresholds_updated") {
		t.Fatalf("threshold change was not audited: %s", audit.Body.String())
	}

	if _, err := srv.store.SetRiskThresholds(ctx, merchant.ID, store.RiskThresholds{
		ReviewFrom: "high", QuarantineFrom: "critical",
	}); err != nil {
		t.Fatal(err)
	}
	after, err := srv.verify.Verify(ctx, merchant.ID, verify.Request{
		Provider: "bkash", TrxID: insertPaid(), Amount: 125000, OrderID: "order-after",
	})
	if err != nil {
		t.Fatal(err)
	}
	if after.Result != verify.ResultVerified {
		t.Fatalf("with raised thresholds the same test payment resulted in %q, want verified", after.Result)
	}
}

// The database constraints and the API check must accept and refuse the same
// pairs. These probe the database directly with the pairs the API rejects and
// with a valid non-default pair.
func TestRiskThresholdDatabaseMatchesAPI(t *testing.T) {
	srv := newTestServer(t)
	ctx := context.Background()
	cookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, cookies)

	invalid := [][2]string{
		{"high", "medium"}, // review above quarantine
		{"low", "low"},     // quarantine not above review
		{"none", "high"},   // review cannot be none
		{"low", "none"},    // quarantine cannot be none
		{"critical", "high"},
	}
	for _, pair := range invalid {
		_, err := srv.store.Pool().Exec(ctx,
			`UPDATE merchants SET risk_review_from = $2, risk_quarantine_from = $3 WHERE id = $1`,
			merchantID, pair[0], pair[1])
		if err == nil {
			t.Fatalf("the database accepted invalid thresholds review=%s quarantine=%s", pair[0], pair[1])
		}
	}
	if _, err := srv.store.Pool().Exec(ctx,
		`UPDATE merchants SET risk_review_from = 'medium', risk_quarantine_from = 'critical' WHERE id = $1`, merchantID); err != nil {
		t.Fatalf("the database refused a valid pair: %v", err)
	}
	stored, err := srv.store.GetRiskThresholds(ctx, merchantID)
	if err != nil || stored.ReviewFrom != "medium" || stored.QuarantineFrom != "critical" {
		t.Fatalf("stored thresholds = %+v, err=%v", stored, err)
	}
}
