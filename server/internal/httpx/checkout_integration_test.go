package httpx

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

// createKey creates one API key over the dashboard API and returns the token the
// dashboard revealed. kind is "secret" or "publishable".
func createKey(t *testing.T, srv *Server, cookies []*http.Cookie, kind string) string {
	t.Helper()
	body := map[string]string{"name": kind + " key for " + uuid.NewString()[:8]}
	if kind != "" {
		body["type"] = kind
	}
	recorder := doJSON(t, srv, "POST", "/v1/api-keys", body,
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrfOf(cookies)}})
	if recorder.Code != http.StatusCreated {
		t.Fatalf("creating a %s key failed: %d %s", kind, recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	return payload.Key
}

func bearer(token string) requestOptions {
	return requestOptions{headers: map[string]string{"Authorization": "Bearer " + token}}
}

type checkoutPayload struct {
	Session struct {
		Reference       string     `json:"reference"`
		OrderID         string     `json:"order_id"`
		AmountPaisa     int64      `json:"amount_paisa"`
		State           string     `json:"state"`
		Result          string     `json:"result"`
		Provider        string     `json:"provider"`
		ProviderName    string     `json:"provider_name"`
		TrxID           string     `json:"trx_id"`
		Payer           string     `json:"payer"`
		Merchant        string     `json:"merchant"`
		MerchantPhone   string     `json:"merchant_phone"`
		MerchantLogo    string     `json:"merchant_logo"`
		MerchantAddress string     `json:"merchant_address"`
		MerchantWebsite string     `json:"merchant_website"`
		ExpiresAt       time.Time  `json:"expires_at"`
		CompletedAt     *time.Time `json:"completed_at"`
	} `json:"session"`
	Result    string `json:"result"`
	Message   string `json:"message"`
	Token     string `json:"token"`
	Providers []struct {
		Provider    string `json:"provider"`
		DisplayName string `json:"display_name"`
	} `json:"providers"`
}

// A publishable key may open a checkout session and nothing else; a secret key
// may verify and nothing else. Both refusals are 403, because the key is real and
// the caller needs to hear that it is the wrong kind.
func TestCheckoutScopesAreEnforced(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	secret := createKey(t, srv, cookies, "secret")
	publishable := createKey(t, srv, cookies, "publishable")

	if !strings.HasPrefix(secret, "plx_") || !strings.HasPrefix(publishable, "pk_") {
		t.Fatalf("unexpected key prefixes: %q %q", secret[:4], publishable[:4])
	}

	sessionBody := map[string]any{"order_id": "order-scope-1", "amount": 125000}

	// The publishable key cannot verify a payment itself.
	verify := doJSON(t, srv, "POST", "/v1/verify",
		map[string]any{"provider": "bkash", "trx_id": "SCOPE00001", "amount": 125000, "order_id": "order-scope-1"},
		bearer(publishable))
	if verify.Code != http.StatusForbidden {
		t.Fatalf("a publishable key verified a payment: %d %s", verify.Code, verify.Body.String())
	}

	// The secret key cannot open a session.
	open := doJSON(t, srv, "POST", "/v1/checkout/sessions", sessionBody, bearer(secret))
	if open.Code != http.StatusForbidden {
		t.Fatalf("a secret key opened a checkout session: %d %s", open.Code, open.Body.String())
	}

	// A publishable key alone cannot pick an order and amount.
	unregistered := doJSON(t, srv, "POST", "/v1/checkout/sessions", sessionBody, bearer(publishable))
	if unregistered.Code != http.StatusForbidden {
		t.Fatalf("an unregistered order opened a session: %d %s", unregistered.Code, unregistered.Body.String())
	}
	// The merchant's server registers the order with the secret key first.
	registerOrder(t, srv, secret, "order-scope-1", 125000)
	// A different amount for the same order is still refused.
	wrongAmount := doJSON(t, srv, "POST", "/v1/checkout/sessions",
		map[string]any{"order_id": "order-scope-1", "amount": 1}, bearer(publishable))
	if wrongAmount.Code != http.StatusForbidden {
		t.Fatalf("a wrong amount opened a session: %d %s", wrongAmount.Code, wrongAmount.Body.String())
	}
	// The publishable key can now open it.
	created := doJSON(t, srv, "POST", "/v1/checkout/sessions", sessionBody, bearer(publishable))
	if created.Code != http.StatusCreated {
		t.Fatalf("opening a session failed: %d %s", created.Code, created.Body.String())
	}

	// An unknown key of either family is still just invalid.
	unknown := doJSON(t, srv, "POST", "/v1/checkout/sessions", sessionBody, bearer("pk_"+strings.Repeat("a", 43)))
	if unknown.Code != http.StatusUnauthorized {
		t.Fatalf("an unknown publishable key returned %d", unknown.Code)
	}
}

// The whole buyer path: open a session, fail to find the payment, find it, and
// get a receipt. The amount and the order come from the session, so the popup
// cannot ask for a cheaper payment.
func TestCheckoutSessionLifecycle(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	merchantID := merchantIDOf(t, srv, cookies)
	secret := createKey(t, srv, cookies, "secret")
	publishable := createKey(t, srv, cookies, "publishable")
	registerOrder(t, srv, secret, "order-checkout-1", 125000)
	token := openSession(t, srv, publishable, "order-checkout-1", 125000)

	// The public read needs no key at all and hides the merchant's identifiers.
	read := doJSON(t, srv, "GET", "/v1/checkout/sessions/"+token, nil, requestOptions{})
	if read.Code != http.StatusOK {
		t.Fatalf("reading the session failed: %d %s", read.Code, read.Body.String())
	}
	var opened checkoutPayload
	if err := json.Unmarshal(read.Body.Bytes(), &opened); err != nil {
		t.Fatal(err)
	}
	if opened.Session.OrderID != "order-checkout-1" || opened.Session.AmountPaisa != 125000 {
		t.Fatalf("the session does not carry the merchant's order: %#v", opened.Session)
	}
	if opened.Session.State != store.CheckoutOpen {
		t.Fatalf("a new session is %s", opened.Session.State)
	}
	if opened.Session.Reference == "" || !strings.HasPrefix(opened.Session.Reference, "PLX-") {
		t.Fatalf("no checkout reference: %q", opened.Session.Reference)
	}
	if len(opened.Providers) == 0 {
		t.Fatal("the session offers no providers to pay with")
	}
	for _, provider := range opened.Providers {
		if provider.DisplayName == "" {
			t.Fatalf("provider %s has no display name", provider.Provider)
		}
	}
	encoded := read.Body.String()
	if strings.Contains(encoded, merchantID) || strings.Contains(encoded, "merchant_id") {
		t.Fatalf("the public session leaks the merchant id: %s", encoded)
	}

	// A payment the server has not seen is not a verdict and the session stays
	// open, so the buyer can try again in a few seconds.
	missing := doJSON(t, srv, "POST", "/v1/checkout/sessions/"+token+"/verify",
		map[string]any{"provider": "bkash", "trx_id": "CHECKOUT01"}, requestOptions{})
	if missing.Code != http.StatusOK {
		t.Fatalf("a not_found attempt returned %d %s", missing.Code, missing.Body.String())
	}
	var pending checkoutPayload
	if err := json.Unmarshal(missing.Body.Bytes(), &pending); err != nil {
		t.Fatal(err)
	}
	if pending.Result != store.ResultNotFound || pending.Session.State != store.CheckoutOpen {
		t.Fatalf("a payment that has not arrived is not retryable: %#v", pending)
	}

	// The payment arrives from the merchant's phone.
	insertCheckoutTransaction(t, srv, merchantID, "CHECKOUT01", 125000)

	verified := doJSON(t, srv, "POST", "/v1/checkout/sessions/"+token+"/verify",
		map[string]any{"provider": "bkash", "trx_id": "CHECKOUT01"}, requestOptions{})
	if verified.Code != http.StatusOK {
		t.Fatalf("verifying failed: %d %s", verified.Code, verified.Body.String())
	}
	var receipt checkoutPayload
	if err := json.Unmarshal(verified.Body.Bytes(), &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Result != store.ResultVerified || receipt.Session.State != store.CheckoutVerified {
		t.Fatalf("the payment did not verify: %#v", receipt)
	}
	if receipt.Session.TrxID != "CHECKOUT01" || receipt.Session.ProviderName != "bKash" {
		t.Fatalf("the receipt does not name the payment: %#v", receipt.Session)
	}
	// The payer is masked, so a receipt never turns into a list of numbers.
	payer := receipt.Session.Payer
	if !strings.HasPrefix(payer, "0170") || !strings.HasSuffix(payer, "00") || !strings.Contains(payer, "*") {
		t.Fatalf("the receipt does not show a masked payer: %q", payer)
	}
	if payer == "01700000000" {
		t.Fatal("the receipt shows the payer's number in full")
	}
	if receipt.Session.CompletedAt == nil {
		t.Fatal("a verified session has no completion time")
	}

	// The decision cannot be replayed or reopened.
	replay := doJSON(t, srv, "POST", "/v1/checkout/sessions/"+token+"/verify",
		map[string]any{"provider": "bkash", "trx_id": "CHECKOUT01"}, requestOptions{})
	if replay.Code != http.StatusConflict {
		t.Fatalf("a decided session accepted a second verify: %d %s", replay.Code, replay.Body.String())
	}
	// A reload still shows the receipt.
	reloaded := doJSON(t, srv, "GET", "/v1/checkout/sessions/"+token, nil, requestOptions{})
	if reloaded.Code != http.StatusOK || !strings.Contains(reloaded.Body.String(), `"state":"VERIFIED"`) {
		t.Fatalf("a decided session does not read back: %d %s", reloaded.Code, reloaded.Body.String())
	}
}

// The merchant's shop name, logo and contact details are saved on the profile and
// carried to the public checkout so the buyer sees who they are paying.
func TestCheckoutCarriesMerchantShopBranding(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	publishable := createKey(t, srv, cookies, "publishable")
	logo := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
	csrf := map[string]string{"X-CSRF-Token": csrfOf(cookies)}

	// A logo format that can carry script is refused before it reaches the database.
	bad := doJSON(t, srv, "PUT", "/v1/merchant/profile", map[string]any{
		"full_name": "Shop Owner", "shop_logo": "data:image/svg+xml;base64,PHN2Zz48L3N2Zz4=",
	}, requestOptions{cookies: cookies, headers: csrf})
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("an SVG logo was accepted: %d %s", bad.Code, bad.Body.String())
	}

	saved := doJSON(t, srv, "PUT", "/v1/merchant/profile", map[string]any{
		"full_name":     "Shop Owner",
		"business_name": "Dhaka Threads",
		"phone_number":  "01711000000",
		"address":       "12 Dhanmondi, Dhaka",
		"website":       "https://dhakathreads.example",
		"shop_logo":     logo,
	}, requestOptions{cookies: cookies, headers: csrf})
	if saved.Code != http.StatusOK {
		t.Fatalf("saving the shop branding failed: %d %s", saved.Code, saved.Body.String())
	}
	var profile struct {
		Merchant struct {
			BusinessName string `json:"business_name"`
			ShopLogo     string `json:"shop_logo"`
		} `json:"merchant"`
	}
	if err := json.Unmarshal(saved.Body.Bytes(), &profile); err != nil {
		t.Fatal(err)
	}
	if profile.Merchant.BusinessName != "Dhaka Threads" || profile.Merchant.ShopLogo != logo {
		t.Fatalf("the shop branding was not saved: %#v", profile.Merchant)
	}

	secret := createKey(t, srv, cookies, "secret")
	registerOrder(t, srv, secret, "order-checkout-branding", 125000)
	token := openSession(t, srv, publishable, "order-checkout-branding", 125000)
	read := doJSON(t, srv, "GET", "/v1/checkout/sessions/"+token, nil, requestOptions{})
	if read.Code != http.StatusOK {
		t.Fatalf("reading the branded session failed: %d %s", read.Code, read.Body.String())
	}
	var opened checkoutPayload
	if err := json.Unmarshal(read.Body.Bytes(), &opened); err != nil {
		t.Fatal(err)
	}
	if opened.Session.Merchant != "Dhaka Threads" || opened.Session.MerchantLogo != logo {
		t.Fatalf("the checkout does not show the shop name and logo: %#v", opened.Session)
	}
	if opened.Session.MerchantPhone != "01711000000" || opened.Session.MerchantAddress != "12 Dhanmondi, Dhaka" ||
		opened.Session.MerchantWebsite != "https://dhakathreads.example" {
		t.Fatalf("the checkout does not show the shop details: %#v", opened.Session)
	}
}

// An amount that does not match the session closes it as failed, even though the
// TrxID is real.
func TestCheckoutAmountMismatchFailsTheSession(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	merchantID := merchantIDOf(t, srv, cookies)
	secret := createKey(t, srv, cookies, "secret")
	publishable := createKey(t, srv, cookies, "publishable")
	registerOrder(t, srv, secret, "order-checkout-amount", 125000)
	token := openSession(t, srv, publishable, "order-checkout-amount", 125000)
	insertCheckoutTransaction(t, srv, merchantID, "CHECKOUT02", 100)

	recorder := doJSON(t, srv, "POST", "/v1/checkout/sessions/"+token+"/verify",
		map[string]any{"provider": "bkash", "trx_id": "CHECKOUT02"}, requestOptions{})
	if recorder.Code != http.StatusOK {
		t.Fatalf("the mismatch did not answer: %d %s", recorder.Code, recorder.Body.String())
	}
	var payload checkoutPayload
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Result != store.ResultAmountMismatch || payload.Session.State != store.CheckoutFailed {
		t.Fatalf("a wrong amount did not fail the session: %#v", payload)
	}
}

// A link that has run out of time is refused, and says so in the buyer's words.
func TestExpiredCheckoutSessionIsRefused(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	secret := createKey(t, srv, cookies, "secret")
	publishable := createKey(t, srv, cookies, "publishable")
	registerOrder(t, srv, secret, "order-checkout-expired", 125000)
	token := openSession(t, srv, publishable, "order-checkout-expired", 125000)

	if _, err := srv.store.Pool().Exec(context.Background(),
		`UPDATE checkout_sessions SET expires_at = now() - interval '1 minute' WHERE token_hash = $1`,
		sha256Of(token)); err != nil {
		t.Fatal(err)
	}

	// The buyer submits first, while the session is still open but out of time.
	verify := doJSON(t, srv, "POST", "/v1/checkout/sessions/"+token+"/verify",
		map[string]any{"provider": "bkash", "trx_id": "CHECKOUT03"}, requestOptions{})
	if verify.Code != http.StatusGone {
		t.Fatalf("an expired link accepted a verify: %d %s", verify.Code, verify.Body.String())
	}
	read := doJSON(t, srv, "GET", "/v1/checkout/sessions/"+token, nil, requestOptions{})
	if read.Code != http.StatusGone {
		t.Fatalf("an expired link returned %d %s", read.Code, read.Body.String())
	}
	if !strings.Contains(read.Body.String(), "expired") {
		t.Fatalf("the refusal does not explain itself: %s", read.Body.String())
	}
	// A submit that arrives after the link was already closed says the same thing
	// rather than "already decided", which would leave the buyer guessing.
	late := doJSON(t, srv, "POST", "/v1/checkout/sessions/"+token+"/verify",
		map[string]any{"provider": "bkash", "trx_id": "CHECKOUT03"}, requestOptions{})
	if late.Code != http.StatusGone {
		t.Fatalf("a closed link answered a verify with %d %s", late.Code, late.Body.String())
	}

	// The session is closed as expired rather than left open for ever.
	var state string
	if err := srv.store.Pool().QueryRow(context.Background(),
		`SELECT state FROM checkout_sessions WHERE token_hash = $1`, sha256Of(token)).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != store.CheckoutExpired {
		t.Fatalf("an expired session is stored as %s", state)
	}
}

// An unknown or malformed token is a 404 with no hint that a session might exist.
func TestUnknownCheckoutTokenIsNotFound(t *testing.T) {
	srv := newTestServer(t)
	for _, token := range []string{"short", strings.Repeat("x", 43)} {
		recorder := doJSON(t, srv, "GET", "/v1/checkout/sessions/"+token, nil, requestOptions{})
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("token %q returned %d", token, recorder.Code)
		}
	}
}

// registerOrder declares an order on the server with a secret key, which is
// what a publishable key needs before it may open a checkout for that order.
func registerOrder(t *testing.T, srv *Server, secretKey, orderID string, amount int64) {
	t.Helper()
	recorder := doJSON(t, srv, "POST", "/v1/checkout/orders",
		map[string]any{"order_id": orderID, "amount": amount}, bearer(secretKey))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("registering checkout order failed: %d %s", recorder.Code, recorder.Body.String())
	}
}

// openSession creates a session over the API and returns its token.
func openSession(t *testing.T, srv *Server, key, orderID string, amount int64) string {
	t.Helper()
	recorder := doJSON(t, srv, "POST", "/v1/checkout/sessions",
		map[string]any{"order_id": orderID, "amount": amount}, bearer(key))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("opening a session failed: %d %s", recorder.Code, recorder.Body.String())
	}
	var payload checkoutPayload
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Token == "" {
		t.Fatalf("no token in %s", recorder.Body.String())
	}
	// Only the hash may be stored.
	var stored []byte
	if err := srv.store.Pool().QueryRow(context.Background(),
		`SELECT token_hash FROM checkout_sessions WHERE token_hash = $1`, sha256Of(payload.Token)).Scan(&stored); err != nil {
		t.Fatalf("the session stores no hash of its token: %v", err)
	}
	var leaked int64
	if err := srv.store.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM checkout_sessions WHERE encode(token_hash, 'escape') = $1`, payload.Token).Scan(&leaked); err != nil {
		t.Fatal(err)
	}
	if leaked != 0 {
		t.Fatal("the raw token was stored")
	}
	return payload.Token
}

func merchantIDOf(t *testing.T, srv *Server, cookies []*http.Cookie) string {
	t.Helper()
	recorder := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	if recorder.Code != http.StatusOK {
		t.Fatalf("reading the session failed: %d %s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Merchant struct {
			ID string `json:"id"`
		} `json:"merchant"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Merchant.ID == "" {
		t.Fatalf("no merchant id in %s", recorder.Body.String())
	}
	return payload.Merchant.ID
}

func insertCheckoutTransaction(t *testing.T, srv *Server, merchantID, trxID string, amountPaisa int64) {
	t.Helper()
	_, err := srv.store.Pool().Exec(context.Background(),
		`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, occurred_at)
		 VALUES ($1, 'bkash', $2, $3, '01700000000', $4)`,
		merchantID, trxID, amountPaisa, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
}

func sha256Of(value string) []byte {
	return crypto.SHA256(value)
}
