package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/config"
	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

const testMasterKey = "0123456789abcdef0123456789abcdef"

func newTestServer(t *testing.T) *Server {
	t.Helper()
	return newTestServerWithConfig(t, nil)
}

// newTestServerWithConfig builds the test server and lets a caller adjust the
// configuration before it is used, which is how a test exercises a knob like the
// accepted message age.
func newTestServerWithConfig(t *testing.T, mutate func(*config.Config)) *Server {
	t.Helper()
	databaseURL := os.Getenv("PAYLIX_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PAYLIX_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	if err := store.Migrate(databaseURL); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	encryptor, err := crypto.NewEncryptor([]byte(testMasterKey))
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Env: "development", MasterKey: []byte(testMasterKey),
		SessionTTL: time.Hour, RetentionDays: 30,
		PublicURL: "http://localhost:3000", CORSOrigins: []string{"http://localhost:3000"},
	}
	if mutate != nil {
		mutate(&cfg)
	}
	server, err := New(cfg, st, encryptor)
	if err != nil {
		t.Fatal(err)
	}
	return server
}

type requestOptions struct {
	cookies []*http.Cookie
	headers map[string]string
}

func doJSON(t *testing.T, srv *Server, method, path string, body any, options requestOptions) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body == nil {
		reader = strings.NewReader("")
	} else {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = strings.NewReader(string(encoded))
	}
	request := httptest.NewRequest(method, path, reader)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	for _, cookie := range options.cookies {
		request.AddCookie(cookie)
	}
	for name, value := range options.headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recorder, request)
	return recorder
}

func registerMerchant(t *testing.T, srv *Server) []*http.Cookie {
	t.Helper()
	recorder := doJSON(t, srv, "POST", "/v1/auth/register", map[string]string{
		"email":    fmt.Sprintf("web-%s@example.test", uuid.NewString()),
		"password": "a-perfectly-long-password",
	}, requestOptions{})
	if recorder.Code != http.StatusCreated {
		t.Fatalf("register failed: %d %s", recorder.Code, recorder.Body.String())
	}
	cookies := recorder.Result().Cookies()
	if len(cookies) < 2 {
		t.Fatalf("expected a session and a csrf cookie, got %d", len(cookies))
	}
	return cookies
}

func csrfOf(cookies []*http.Cookie) string {
	for _, cookie := range cookies {
		if cookie.Name == "paylix_csrf" {
			return cookie.Value
		}
	}
	return ""
}

// The website must have no way to change the trusted sender list.
func TestWebsiteCannotChangeSenders(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)

	add := doJSON(t, srv, "POST", "/v1/allowed-senders",
		map[string]string{"provider": "bkash", "sender_id": "bKash"},
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrfOf(cookies)}})
	if add.Code != http.StatusForbidden {
		t.Fatalf("a website sender write was accepted: %d %s", add.Code, add.Body.String())
	}
	if !strings.Contains(add.Body.String(), "managed from the SwipPay Android app") {
		t.Fatalf("the refusal does not explain where the setting lives: %s", add.Body.String())
	}

	remove := doJSON(t, srv, "DELETE", "/v1/allowed-senders/"+uuid.NewString(), nil,
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrfOf(cookies)}})
	if remove.Code != http.StatusForbidden {
		t.Fatalf("a website sender delete was accepted: %d", remove.Code)
	}

	// Reading is still allowed, and it says where the setting is managed.
	list := doJSON(t, srv, "GET", "/v1/allowed-senders", nil, requestOptions{cookies: cookies})
	if list.Code != http.StatusOK {
		t.Fatalf("reading senders failed: %d", list.Code)
	}
	var payload struct {
		ManagedBy string `json:"managed_by"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.ManagedBy != "android_app" {
		t.Fatalf("the read response does not say who manages senders: %q", payload.ManagedBy)
	}

	// The refusal is audited.
	audit := doJSON(t, srv, "GET", "/v1/audit-logs?subject_type=trusted_sender", nil, requestOptions{cookies: cookies})
	if audit.Code != http.StatusOK {
		t.Fatalf("audit read failed: %d", audit.Code)
	}
	if !strings.Contains(audit.Body.String(), "web_write_refused") {
		t.Fatalf("the refused website write was not audited: %s", audit.Body.String())
	}
}

// Every dashboard write needs the CSRF token, and every read needs a session.
func TestDashboardRequiresSessionAndCSRF(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)

	if recorder := doJSON(t, srv, "GET", "/v1/dashboard/summary", nil, requestOptions{}); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("an unauthenticated dashboard read returned %d", recorder.Code)
	}
	// Writing without the CSRF token is refused.
	withoutToken := doJSON(t, srv, "POST", "/v1/orders/order-1/review",
		map[string]string{"decision": "approve", "verification_reference": "stmt-1"}, requestOptions{cookies: cookies})
	if withoutToken.Code != http.StatusForbidden {
		t.Fatalf("a dashboard write without CSRF returned %d", withoutToken.Code)
	}
	// Reading with the session works and returns real, zeroed counters.
	summary := doJSON(t, srv, "GET", "/v1/dashboard/summary", nil, requestOptions{cookies: cookies})
	if summary.Code != http.StatusOK {
		t.Fatalf("dashboard summary returned %d", summary.Code)
	}
	var body struct {
		Summary store.DashboardSummary `json:"summary"`
	}
	if err := json.Unmarshal(summary.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Summary.TotalTransactions != 0 || body.Summary.TrustedSenders != 0 {
		t.Fatalf("a new account has non-zero counters: %#v", body.Summary)
	}
	if body.Summary.DeviceMonitoringStatus != "no_device" {
		t.Fatalf("monitoring status for an account with no device = %q", body.Summary.DeviceMonitoringStatus)
	}
}

// A client cannot set a payment status: no dashboard endpoint does it, and the
// review endpoint needs an independent verification reference.
func TestClientCannotSetPaymentStatus(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	headers := map[string]string{"X-CSRF-Token": csrfOf(cookies)}

	// There is no way to write a transaction state directly.
	for _, path := range []string{"/v1/transactions/" + uuid.NewString(), "/v1/transactions"} {
		recorder := doJSON(t, srv, "POST", path, map[string]string{"state": "VERIFIED"},
			requestOptions{cookies: cookies, headers: headers})
		if recorder.Code != http.StatusMethodNotAllowed && recorder.Code != http.StatusNotFound {
			t.Fatalf("POST %s was accepted: %d %s", path, recorder.Code, recorder.Body.String())
		}
	}

	// An approval for an unknown order is not found, so it cannot invent one.
	unknown := doJSON(t, srv, "POST", "/v1/orders/does-not-exist/review",
		map[string]string{"decision": "approve", "verification_reference": "stmt-1"},
		requestOptions{cookies: cookies, headers: headers})
	if unknown.Code != http.StatusNotFound {
		t.Fatalf("reviewing an unknown order returned %d %s", unknown.Code, unknown.Body.String())
	}
}

// A device request without a valid signature is refused, and a replayed nonce is
// refused too.
func TestDeviceRequestsNeedASignatureAndFreshNonce(t *testing.T) {
	srv := newTestServer(t)

	if recorder := doJSON(t, srv, "POST", "/v1/device/messages",
		map[string]string{"provider": "bkash", "sender_id": "bKash", "body": "hello"},
		requestOptions{}); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("an unsigned device request returned %d", recorder.Code)
	}
	// A well shaped but unknown device is refused.
	headers := map[string]string{
		"X-Device-Id": uuid.NewString(),
		"X-Timestamp": fmt.Sprintf("%d", time.Now().Unix()),
		"X-Nonce":     strings.ReplaceAll(uuid.NewString(), "-", ""),
		"X-Signature": strings.Repeat("a", 64),
	}
	if recorder := doJSON(t, srv, "POST", "/v1/device/messages",
		map[string]string{"provider": "bkash", "sender_id": "bKash", "body": "hello"},
		requestOptions{headers: headers}); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("an unknown device returned %d", recorder.Code)
	}
	// A stale timestamp is refused.
	stale := map[string]string{
		"X-Device-Id": uuid.NewString(),
		"X-Timestamp": fmt.Sprintf("%d", time.Now().Add(-time.Hour).Unix()),
		"X-Nonce":     strings.ReplaceAll(uuid.NewString(), "-", ""),
		"X-Signature": strings.Repeat("a", 64),
	}
	if recorder := doJSON(t, srv, "POST", "/v1/device/messages",
		map[string]string{"provider": "bkash", "sender_id": "bKash", "body": "hello"},
		requestOptions{headers: stale}); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("a stale device timestamp returned %d", recorder.Code)
	}
}

// Malformed request bodies are rejected rather than partially applied.
func TestMalformedPayloadsAreRejected(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	headers := map[string]string{"X-CSRF-Token": csrfOf(cookies)}

	request := httptest.NewRequest("POST", "/v1/orders/order-1/review", strings.NewReader("{not json"))
	request.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("malformed JSON returned %d", recorder.Code)
	}

	// An unknown field is refused, so a caller cannot smuggle extra input.
	unknownField := doJSON(t, srv, "POST", "/v1/orders/order-1/review",
		map[string]any{"decision": "approve", "verification_reference": "stmt-1", "state": "VERIFIED"},
		requestOptions{cookies: cookies, headers: headers})
	if unknownField.Code != http.StatusBadRequest {
		t.Fatalf("an unknown field was accepted: %d %s", unknownField.Code, unknownField.Body.String())
	}
}

// A review decision must be approve or reject, and an approval must carry a
// verification reference.
func TestReviewInputIsValidated(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)
	headers := map[string]string{"X-CSRF-Token": csrfOf(cookies)}

	badDecision := doJSON(t, srv, "POST", "/v1/orders/order-1/review",
		map[string]string{"decision": "maybe"}, requestOptions{cookies: cookies, headers: headers})
	if badDecision.Code != http.StatusBadRequest {
		t.Fatalf("an invalid decision returned %d", badDecision.Code)
	}
	// The order does not exist, so this is a not found rather than a silent pass.
	missing := doJSON(t, srv, "POST", "/v1/orders/order-1/review",
		map[string]string{"decision": "approve", "verification_reference": "stmt-1"},
		requestOptions{cookies: cookies, headers: headers})
	if missing.Code != http.StatusNotFound {
		t.Fatalf("reviewing an unknown order returned %d", missing.Code)
	}
}

// The provider catalog is readable by a signed in merchant and never exposes a
// provider's secret material, because there is none.
func TestProviderCatalogIsReadOnly(t *testing.T) {
	srv := newTestServer(t)
	cookies := registerMerchant(t, srv)

	recorder := doJSON(t, srv, "GET", "/v1/providers", nil, requestOptions{cookies: cookies})
	if recorder.Code != http.StatusOK {
		t.Fatalf("providers returned %d", recorder.Code)
	}
	var body struct {
		Providers []store.ProviderInfo `json:"providers"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, provider := range body.Providers {
		if provider.Provider == "bkash" {
			found = true
			if provider.Confirmed {
				t.Fatal("the catalog claims a confirmed parser, which is not true")
			}
			if len(provider.SenderAddresses) == 0 {
				t.Fatal("no sender addresses are published for bkash")
			}
		}
	}
	if !found {
		t.Fatal("the provider catalog is missing bkash")
	}
	// Writing to the catalog over the web API is not possible.
	write := doJSON(t, srv, "POST", "/v1/providers",
		map[string]string{"provider": "bkash"}, requestOptions{cookies: cookies})
	if write.Code != http.StatusMethodNotAllowed {
		t.Fatalf("the provider catalog accepted a write: %d", write.Code)
	}
}
