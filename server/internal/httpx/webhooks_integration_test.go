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
)

// A merchant can keep several webhook endpoints. Each has its own secret and
// delivery rows, every active endpoint gets an event, and the old single-webhook
// calls keep working on the first endpoint.
func TestMultipleWebhookEndpoints(t *testing.T) {
	srv := newTestServer(t)
	ctx := context.Background()
	email := fmt.Sprintf("hooks-%s@example.test", uuid.NewString())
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
	headers := map[string]string{"X-CSRF-Token": csrfOf(cookies)}
	auth := requestOptions{cookies: cookies, headers: headers}

	create := doJSON(t, srv, "POST", "/v1/webhooks",
		map[string]any{"name": "Shop", "url": "https://example.com/swippay", "active": true}, auth)
	if create.Code != http.StatusCreated {
		t.Fatalf("create first endpoint: %d %s", create.Code, create.Body.String())
	}
	var first struct {
		Webhook struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"webhook"`
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if first.Secret == "" || first.Webhook.Name != "Shop" {
		t.Fatalf("first endpoint response is incomplete: %s", create.Body.String())
	}

	second := doJSON(t, srv, "POST", "/v1/webhooks",
		map[string]any{"name": "Backup", "url": "https://example.org/hook", "active": true}, auth)
	if second.Code != http.StatusCreated {
		t.Fatalf("create second endpoint: %d %s", second.Code, second.Body.String())
	}
	var secondBody struct {
		Webhook struct {
			ID string `json:"id"`
		} `json:"webhook"`
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &secondBody); err != nil {
		t.Fatal(err)
	}
	if secondBody.Secret == "" || secondBody.Secret == first.Secret {
		t.Fatal("each endpoint must have its own signing secret")
	}

	list := doJSON(t, srv, "GET", "/v1/webhooks", nil, requestOptions{cookies: cookies})
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), "Shop") || !strings.Contains(list.Body.String(), "Backup") {
		t.Fatalf("list endpoints: %d %s", list.Code, list.Body.String())
	}
	if strings.Contains(list.Body.String(), "secret") {
		t.Fatalf("the endpoint list leaks a secret field: %s", list.Body.String())
	}

	// A test event fans out to both active endpoints.
	if test := doJSON(t, srv, "POST", "/v1/webhook/test", map[string]any{}, auth); test.Code != http.StatusAccepted {
		t.Fatalf("test event: %d %s", test.Code, test.Body.String())
	}
	var deliveries int
	if err := srv.store.Pool().QueryRow(ctx,
		`SELECT count(*) FROM webhook_deliveries d JOIN webhooks w ON w.id = d.webhook_id WHERE w.merchant_id = $1`,
		merchant.ID).Scan(&deliveries); err != nil {
		t.Fatal(err)
	}
	if deliveries != 2 {
		t.Fatalf("one event created %d deliveries, want 2", deliveries)
	}

	// Swapping one endpoint off halves the fan-out.
	disable := doJSON(t, srv, "PUT", "/v1/webhooks/"+secondBody.Webhook.ID,
		map[string]any{"name": "Backup", "url": "https://example.org/hook", "active": false}, auth)
	if disable.Code != http.StatusOK || !strings.Contains(disable.Body.String(), `"active":false`) {
		t.Fatalf("disable second endpoint: %d %s", disable.Code, disable.Body.String())
	}
	if test := doJSON(t, srv, "POST", "/v1/webhook/test", map[string]any{}, auth); test.Code != http.StatusAccepted {
		t.Fatalf("second test event: %d %s", test.Code, test.Body.String())
	}
	if err := srv.store.Pool().QueryRow(ctx,
		`SELECT count(*) FROM webhook_deliveries d JOIN webhooks w ON w.id = d.webhook_id WHERE w.merchant_id = $1`,
		merchant.ID).Scan(&deliveries); err != nil {
		t.Fatal(err)
	}
	if deliveries != 3 {
		t.Fatalf("a disabled endpoint still received an event (%d deliveries, want 3)", deliveries)
	}

	// Per-endpoint secret rotation leaves the other secret alone.
	rotate := doJSON(t, srv, "POST", "/v1/webhooks/"+secondBody.Webhook.ID+"/rotate", map[string]any{}, auth)
	if rotate.Code != http.StatusOK || !strings.Contains(rotate.Body.String(), "secret") {
		t.Fatalf("rotate endpoint secret: %d %s", rotate.Code, rotate.Body.String())
	}

	// The legacy single-webhook read is the first endpoint, not the newest.
	legacy := doJSON(t, srv, "GET", "/v1/webhook", nil, requestOptions{cookies: cookies})
	if legacy.Code != http.StatusOK || !strings.Contains(legacy.Body.String(), first.Webhook.ID) {
		t.Fatalf("legacy webhook read does not name the first endpoint: %d %s", legacy.Code, legacy.Body.String())
	}

	// Validation and ownership: a bad URL is refused, and another merchant's
	// endpoint is not found.
	if bad := doJSON(t, srv, "POST", "/v1/webhooks", map[string]any{"name": "Bad", "url": "https://127.0.0.1/hook"}, auth); bad.Code != http.StatusBadRequest {
		t.Fatalf("a loopback webhook URL was accepted: %d", bad.Code)
	}
	otherEmail := fmt.Sprintf("hooks-other-%s@example.test", uuid.NewString())
	other, err := srv.store.CreateMerchant(ctx, otherEmail, hash)
	if err != nil {
		t.Fatal(err)
	}
	otherLogin := doJSON(t, srv, "POST", "/v1/auth/login", map[string]string{"email": otherEmail, "password": password}, requestOptions{})
	otherCookies := otherLogin.Result().Cookies()
	otherAuth := requestOptions{cookies: otherCookies, headers: map[string]string{"X-CSRF-Token": csrfOf(otherCookies)}}
	if got := doJSON(t, srv, "DELETE", "/v1/webhooks/"+first.Webhook.ID, nil, otherAuth); got.Code != http.StatusNotFound {
		t.Fatalf("another merchant deleted an endpoint: %d %s", got.Code, got.Body.String())
	}
	_ = other

	// Delete removes the endpoint and its deliveries.
	if del := doJSON(t, srv, "DELETE", "/v1/webhooks/"+secondBody.Webhook.ID, nil, auth); del.Code != http.StatusOK {
		t.Fatalf("delete endpoint: %d %s", del.Code, del.Body.String())
	}
	var remaining int
	if err := srv.store.Pool().QueryRow(ctx,
		`SELECT count(*) FROM webhooks WHERE merchant_id = $1`, merchant.ID).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 1 {
		t.Fatalf("after delete %d endpoints remain, want 1", remaining)
	}
}

// Deleting the first endpoint moves the legacy single-webhook target to the next
// remaining endpoint. Deleting every endpoint makes the legacy read return null,
// and a legacy save creates a fresh Default endpoint with a new secret.
func TestLegacyWebhookAfterEndpointDelete(t *testing.T) {
	srv := newTestServer(t)
	ctx := context.Background()
	email := fmt.Sprintf("hooks-legacy-%s@example.test", uuid.NewString())
	password := "a-perfectly-long-password"
	hash, err := crypto.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.store.CreateMerchant(ctx, email, hash); err != nil {
		t.Fatal(err)
	}
	login := doJSON(t, srv, "POST", "/v1/auth/login", map[string]string{"email": email, "password": password}, requestOptions{})
	if login.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", login.Code, login.Body.String())
	}
	cookies := login.Result().Cookies()
	auth := requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrfOf(cookies)}}

	first := doJSON(t, srv, "PUT", "/v1/webhook", map[string]any{"url": "https://example.com/first", "active": true}, auth)
	if first.Code != http.StatusOK || !strings.Contains(first.Body.String(), `"name":"Default"`) || !strings.Contains(first.Body.String(), `"secret"`) {
		t.Fatalf("legacy first save: %d %s", first.Code, first.Body.String())
	}
	var firstBody struct {
		Webhook struct {
			ID string `json:"id"`
		} `json:"webhook"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &firstBody); err != nil {
		t.Fatal(err)
	}
	second := doJSON(t, srv, "POST", "/v1/webhooks", map[string]any{"name": "Second", "url": "https://example.org/second", "active": true}, auth)
	if second.Code != http.StatusCreated {
		t.Fatalf("second endpoint: %d %s", second.Code, second.Body.String())
	}
	var secondBody struct {
		Webhook struct {
			ID string `json:"id"`
		} `json:"webhook"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &secondBody); err != nil {
		t.Fatal(err)
	}

	if del := doJSON(t, srv, "DELETE", "/v1/webhooks/"+firstBody.Webhook.ID, nil, auth); del.Code != http.StatusOK {
		t.Fatalf("delete first endpoint: %d %s", del.Code, del.Body.String())
	}
	legacy := doJSON(t, srv, "GET", "/v1/webhook", nil, requestOptions{cookies: cookies})
	if legacy.Code != http.StatusOK || !strings.Contains(legacy.Body.String(), secondBody.Webhook.ID) {
		t.Fatalf("legacy read after deleting the first endpoint: %d %s", legacy.Code, legacy.Body.String())
	}
	update := doJSON(t, srv, "PUT", "/v1/webhook", map[string]any{"url": "https://example.org/moved", "active": true}, auth)
	if update.Code != http.StatusOK || !strings.Contains(update.Body.String(), "moved") || strings.Contains(update.Body.String(), "secret") {
		t.Fatalf("legacy update of the remaining endpoint: %d %s", update.Code, update.Body.String())
	}

	if del := doJSON(t, srv, "DELETE", "/v1/webhooks/"+secondBody.Webhook.ID, nil, auth); del.Code != http.StatusOK {
		t.Fatalf("delete last endpoint: %d %s", del.Code, del.Body.String())
	}
	empty := doJSON(t, srv, "GET", "/v1/webhook", nil, requestOptions{cookies: cookies})
	if empty.Code != http.StatusOK || !strings.Contains(empty.Body.String(), `"webhook":null`) {
		t.Fatalf("legacy read with no endpoints: %d %s", empty.Code, empty.Body.String())
	}
	recreated := doJSON(t, srv, "PUT", "/v1/webhook", map[string]any{"url": "https://example.com/new", "active": true}, auth)
	if recreated.Code != http.StatusOK || !strings.Contains(recreated.Body.String(), `"name":"Default"`) || !strings.Contains(recreated.Body.String(), `"secret"`) {
		t.Fatalf("legacy save after deleting every endpoint: %d %s", recreated.Code, recreated.Body.String())
	}

	// An 80-character non-ASCII name is valid; the check counts characters, not bytes.
	banglaName := strings.Repeat("ন", 80)
	named := doJSON(t, srv, "POST", "/v1/webhooks", map[string]any{"name": banglaName, "url": "https://example.com/bangla", "active": true}, auth)
	if named.Code != http.StatusCreated {
		t.Fatalf("80-character Unicode endpoint name refused: %d %s", named.Code, named.Body.String())
	}
	tooLong := doJSON(t, srv, "POST", "/v1/webhooks", map[string]any{"name": strings.Repeat("ন", 81), "url": "https://example.com/long", "active": true}, auth)
	if tooLong.Code != http.StatusBadRequest {
		t.Fatalf("81-character endpoint name accepted: %d", tooLong.Code)
	}
}
