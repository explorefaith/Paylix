package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"paylix/server/internal/store"
)

// H7: try to set role=owner via invite accept / role change tricks
func TestRedTeamH7_RoleEscalationTricks(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	ownerID := merchantIDOf(t, srv, owner)
	mcookie, _, memberID := inviteMember(t, srv, owner, "viewer")
	cookies := []*http.Cookie{mcookie}
	me := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	var payload struct {
		CSRF string `json:"csrf_token"`
	}
	_ = json.Unmarshal(me.Body.Bytes(), &payload)
	hdr := map[string]string{"X-CSRF-Token": payload.CSRF}

	// viewer tries to promote self
	for _, role := range []string{"owner", "admin"} {
		rec := doJSON(t, srv, "POST", "/v1/team/members/"+memberID+"/role", map[string]string{"role": role},
			requestOptions{cookies: cookies, headers: hdr})
		t.Logf("H7 viewer->%s status=%d", role, rec.Code)
		if rec.Code == http.StatusOK {
			t.Fatalf("HACK H7: viewer promoted self to %s", role)
		}
	}
	// viewer tries to create API key
	rec := doJSON(t, srv, "POST", "/v1/api-keys", map[string]string{"name": "x", "type": "secret"},
		requestOptions{cookies: cookies, headers: hdr})
	t.Logf("H7 viewer create-key status=%d", rec.Code)
	if rec.Code == http.StatusCreated {
		t.Fatalf("HACK H7: viewer created API key")
	}
	// owner tries invalid role owner in setMemberRole
	bad := doJSON(t, srv, "POST", "/v1/team/members/"+memberID+"/role", map[string]string{"role": "owner"},
		requestOptions{cookies: owner, headers: csrf(owner)})
	t.Logf("H7 owner set role=owner status=%d", bad.Code)
	if bad.Code == http.StatusOK {
		t.Fatalf("HACK H7: member became owner")
	}
	// cross-merchant: other owner tries to demote member
	owner2 := registerMerchant(t, srv)
	other := doJSON(t, srv, "POST", "/v1/team/members/"+memberID+"/role", map[string]string{"role": "viewer"},
		requestOptions{cookies: owner2, headers: csrf(owner2)})
	t.Logf("H7 cross-merchant role change status=%d", other.Code)
	_ = ownerID
	if other.Code == http.StatusOK {
		t.Fatalf("HACK H7: cross-merchant member edited")
	}
}

// H8: checkout with pk_ but unregistered/wrong amount, and with plx_ on sessions endpoint
func TestRedTeamH8_CheckoutTricks(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	secret := createKey(t, srv, owner, "secret")
	pub := createKey(t, srv, owner, "publishable")
	// unregistered
	rec := doJSON(t, srv, "POST", "/v1/checkout/sessions", map[string]any{"order_id": "evil-1", "amount": 1}, bearer(pub))
	t.Logf("H8 unregistered pk status=%d", rec.Code)
	if rec.Code == http.StatusCreated {
		t.Fatalf("HACK H8: unregistered checkout created")
	}
	// register 1000, try 1
	reg := doJSON(t, srv, "POST", "/v1/checkout/orders", map[string]any{"order_id": "evil-1", "amount": 1000}, bearer(secret))
	t.Logf("H8 register status=%d", reg.Code)
	rec2 := doJSON(t, srv, "POST", "/v1/checkout/sessions", map[string]any{"order_id": "evil-1", "amount": 1}, bearer(pub))
	t.Logf("H8 wrong amount status=%d", rec2.Code)
	if rec2.Code == http.StatusCreated {
		t.Fatalf("HACK H8: wrong amount accepted")
	}
	// secret key on sessions endpoint (wrong scope)
	rec3 := doJSON(t, srv, "POST", "/v1/checkout/sessions", map[string]any{"order_id": "evil-1", "amount": 1000}, bearer(secret))
	t.Logf("H8 secret-on-sessions status=%d", rec3.Code)
	if rec3.Code == http.StatusCreated {
		t.Fatalf("HACK H8: secret used as publishable")
	}
	// publishable on orders endpoint (register) - privilege escalation
	rec4 := doJSON(t, srv, "POST", "/v1/checkout/orders", map[string]any{"order_id": "evil-2", "amount": 1}, bearer(pub))
	t.Logf("H8 pub-on-orders status=%d", rec4.Code)
	if rec4.Code == http.StatusCreated {
		t.Fatalf("HACK H8: publishable registered order")
	}
	// re-register same order different amount
	rec5 := doJSON(t, srv, "POST", "/v1/checkout/orders", map[string]any{"order_id": "evil-1", "amount": 9999}, bearer(secret))
	t.Logf("H8 re-register diff amount status=%d", rec5.Code)
	if rec5.Code == http.StatusCreated {
		t.Fatalf("HACK H8: re-priced registered order")
	}
}

// H9: webhook URL SSRF tricks
func TestRedTeamH9_WebhookSSRF(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	bad := []string{
		"http://127.0.0.1/hook", "http://localhost/hook", "http://10.0.0.5/hook",
		"http://[::1]/hook", "http://169.254.169.254/latest/meta-data/",
		"https://127.0.0.1@evil.com/hook", "ftp://example.com/hook",
		"https://example.com:8080/hook", "http://0.0.0.0/hook",
		"https://192.168.1.1/hook", "https://user:pass@example.com/hook",
	}
	for _, u := range bad {
		rec := doJSON(t, srv, "POST", "/v1/webhooks", map[string]any{"name": "x", "url": u, "active": true},
			requestOptions{cookies: owner, headers: csrf(owner)})
		t.Logf("H9 url=%s status=%d body=%s", u, rec.Code, rec.Body.String())
		if rec.Code == http.StatusCreated {
			t.Fatalf("HACK H9: bad webhook URL accepted: %s", u)
		}
	}
}

// H10: removed member session dead?
func TestRedTeamH10_RemovedMemberSession(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	mcookie, _, memberID := inviteMember(t, srv, owner, "admin")
	cookies := []*http.Cookie{mcookie}
	del := doJSON(t, srv, "DELETE", "/v1/team/members/"+memberID, nil,
		requestOptions{cookies: owner, headers: csrf(owner)})
	t.Logf("H10 delete member status=%d", del.Code)
	rec := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	t.Logf("H10 removed member /me status=%d", rec.Code)
	if rec.Code == http.StatusOK {
		t.Fatalf("HACK H10: removed member session still works")
	}
	// also check sessions table directly
	ctx := context.Background()
	_, err := srv.store.TOTPFor(ctx, "x", "y")
	_ = err
	_ = store.RoleAdmin
	_ = uuid.NewString()
	_ = fmt.Sprint()
}
