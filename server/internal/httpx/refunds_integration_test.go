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
	"paylix/server/internal/store"
	"paylix/server/internal/verify"
)

// A merchant can record a refund against a verified payment. The record does not
// move money or change the transaction state, the payment shows as refunded,
// and a fully refunded TrxID cannot settle another order.
func TestRefundRecordsAndBlocksReuse(t *testing.T) {
	srv := newTestServer(t)
	ctx := context.Background()
	email := fmt.Sprintf("refund-%s@example.test", uuid.NewString())
	password := "a-perfectly-long-password"
	hash, err := crypto.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	merchant, err := srv.store.CreateMerchant(ctx, email, hash)
	if err != nil {
		t.Fatal(err)
	}
	login := doJSON(t, srv, "POST", "/v1/auth/login", map[string]string{"email": email, "password": password}, requestOptions{})
	if login.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", login.Code, login.Body.String())
	}
	cookies := login.Result().Cookies()
	auth := requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrfOf(cookies)}}

	trxID := "REFUND" + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:8])
	var transactionID string
	if err := srv.store.Pool().QueryRow(ctx,
		`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, occurred_at, state, risk_score, risk_level)
		 VALUES ($1, 'bkash', $2, 125000, '01700000000', now(), 'VERIFIED', 0, 'none')
		 RETURNING id::text`, merchant.ID, trxID).Scan(&transactionID); err != nil {
		t.Fatal(err)
	}
	// A verified payment carries its claim, as a real approve does.
	if _, err := srv.store.Pool().Exec(ctx,
		`UPDATE transactions SET claimed_order_id = 'order-1', claimed_at = now() WHERE id = $1`, transactionID); err != nil {
		t.Fatal(err)
	}

	// A reference is required.
	missing := doJSON(t, srv, "POST", "/v1/transactions/"+transactionID+"/refunds",
		map[string]any{"amount_paisa": 125000, "reason": "Customer returned the item", "reference": ""}, auth)
	if missing.Code != http.StatusBadRequest {
		t.Fatalf("refund without a reference: %d %s", missing.Code, missing.Body.String())
	}
	// More than the payment is refused.
	tooMuch := doJSON(t, srv, "POST", "/v1/transactions/"+transactionID+"/refunds",
		map[string]any{"amount_paisa": 125001, "reason": "Customer returned the item", "reference": "REF-1"}, auth)
	if tooMuch.Code != http.StatusBadRequest {
		t.Fatalf("refund above the payment: %d %s", tooMuch.Code, tooMuch.Body.String())
	}

	full := doJSON(t, srv, "POST", "/v1/transactions/"+transactionID+"/refunds",
		map[string]any{"amount_paisa": 125000, "reason": "Customer returned the item", "reference": "REF-1"}, auth)
	if full.Code != http.StatusCreated {
		t.Fatalf("record refund: %d %s", full.Code, full.Body.String())
	}
	var created struct {
		Refund struct {
			ID        string `json:"id"`
			Reference string `json:"reference"`
			ActorID   string `json:"actor_id"`
		} `json:"refund"`
	}
	if err := json.Unmarshal(full.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Refund.ID == "" || created.Refund.Reference != "REF-1" || created.Refund.ActorID == "" {
		t.Fatalf("refund response is incomplete: %s", full.Body.String())
	}
	// The record is listed and the transaction state did not change.
	list := doJSON(t, srv, "GET", "/v1/transactions/"+transactionID+"/refunds", nil, requestOptions{cookies: cookies})
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), "REF-1") {
		t.Fatalf("list refunds: %d %s", list.Code, list.Body.String())
	}
	detail := doJSON(t, srv, "GET", "/v1/transactions/"+transactionID, nil, requestOptions{cookies: cookies})
	if detail.Code != http.StatusOK || !strings.Contains(detail.Body.String(), `"refunded_paisa":125000`) || !strings.Contains(detail.Body.String(), `"state":"VERIFIED"`) {
		t.Fatalf("payment detail after refund: %s", detail.Body.String())
	}
	audit := doJSON(t, srv, "GET", "/v1/audit-logs?subject_type=transaction", nil, requestOptions{cookies: cookies})
	if audit.Code != http.StatusOK || !strings.Contains(audit.Body.String(), "refund.recorded") {
		t.Fatalf("refund was not audited: %s", audit.Body.String())
	}

	// The fully refunded TrxID cannot settle another order.
	result, err := srv.verify.Verify(ctx, merchant.ID, verify.Request{
		Provider: "bkash", TrxID: trxID, Amount: 125000, OrderID: "order-2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Result != verify.ResultAlreadyUsed {
		t.Fatalf("fully refunded TrxID settled a new order with result %q, want already_used", result.Result)
	}
	// A second refund that would exceed the payment is refused.
	again := doJSON(t, srv, "POST", "/v1/transactions/"+transactionID+"/refunds",
		map[string]any{"amount_paisa": 1, "reason": "Duplicate entry", "reference": "REF-2"}, auth)
	if again.Code != http.StatusBadRequest {
		t.Fatalf("refund after a full refund: %d %s", again.Code, again.Body.String())
	}
}

// A payment that is not verified cannot be recorded as refunded.
func TestRefundRequiresVerifiedPayment(t *testing.T) {
	srv := newTestServer(t)
	ctx := context.Background()
	email := fmt.Sprintf("refund-open-%s@example.test", uuid.NewString())
	password := "a-perfectly-long-password"
	hash, err := crypto.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	merchant, err := srv.store.CreateMerchant(ctx, email, hash)
	if err != nil {
		t.Fatal(err)
	}
	login := doJSON(t, srv, "POST", "/v1/auth/login", map[string]string{"email": email, "password": password}, requestOptions{})
	if login.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", login.Code, login.Body.String())
	}
	cookies := login.Result().Cookies()
	auth := requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrfOf(cookies)}}
	var transactionID string
	if err := srv.store.Pool().QueryRow(ctx,
		`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, occurred_at, state, risk_score, risk_level)
		 VALUES ($1, 'bkash', $2, 50000, '01700000000', now(), 'UNDER_REVIEW', 40, 'elevated')
		 RETURNING id::text`, merchant.ID, "OPEN"+strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:8])).Scan(&transactionID); err != nil {
		t.Fatal(err)
	}
	response := doJSON(t, srv, "POST", "/v1/transactions/"+transactionID+"/refunds",
		map[string]any{"amount_paisa": 50000, "reason": "Customer returned the item", "reference": "REF-3"}, auth)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("refund on a payment under review: %d %s", response.Code, response.Body.String())
	}
}

// Recording a refund is an accounting action. An operator reviews payments but
// cannot add a refund; only an owner or an admin can.
func TestRefundRequiresOwnerOrAdmin(t *testing.T) {
	srv := newTestServer(t)
	ctx := context.Background()
	ownerCookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, ownerCookies)

	var transactionID string
	trxID := "ROLE" + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:8])
	if err := srv.store.Pool().QueryRow(ctx,
		`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, occurred_at, state, risk_score, risk_level)
		 VALUES ($1, 'bkash', $2, 40000, '01700000000', now(), 'VERIFIED', 0, 'none')
		 RETURNING id::text`, merchantID, trxID).Scan(&transactionID); err != nil {
		t.Fatal(err)
	}
	body := map[string]any{"amount_paisa": 40000, "reason": "Customer returned the item", "reference": "ROLE-1"}

	_, operatorCookies := memberSession(t, srv, merchantID, store.RoleOperator, "operator-password-123")
	operatorAuth := requestOptions{cookies: operatorCookies, headers: map[string]string{"X-CSRF-Token": csrfOf(operatorCookies)}}
	denied := doJSON(t, srv, "POST", "/v1/transactions/"+transactionID+"/refunds", body, operatorAuth)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("an operator recorded a refund: %d %s", denied.Code, denied.Body.String())
	}

	ownerAuth := requestOptions{cookies: ownerCookies, headers: map[string]string{"X-CSRF-Token": csrfOf(ownerCookies)}}
	allowed := doJSON(t, srv, "POST", "/v1/transactions/"+transactionID+"/refunds", body, ownerAuth)
	if allowed.Code != http.StatusCreated {
		t.Fatalf("the owner could not record a refund: %d %s", allowed.Code, allowed.Body.String())
	}
}
