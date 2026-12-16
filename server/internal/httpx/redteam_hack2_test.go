package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"swippay/server/internal/store"
)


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

	
	for _, role := range []string{"owner", "admin"} {
		rec := doJSON(t, srv, "POST", "/v1/team/members/"+memberID+"/role", map[string]string{"role": role},
			requestOptions{cookies: cookies, headers: hdr})
		t.Logf("H7 viewer->%s status=%d", role, rec.Code)
		if rec.Code == http.StatusOK {
			t.Fatalf("HACK H7: viewer promoted self to %s", role)
		}
	}
	
	rec := doJSON(t, srv, "POST", "/v1/api-keys", map[string]string{"name": "x", "type": "secret"},
		requestOptions{cookies: cookies, headers: hdr})
	t.Logf("H7 viewer create-key status=%d", rec.Code)
	if rec.Code == http.StatusCreated {
		t.Fatalf("HACK H7: viewer created API key")
	}
	
	bad := doJSON(t, srv, "POST", "/v1/team/members/"+memberID+"/role", map[string]string{"role": "owner"},
		requestOptions{cookies: owner, headers: csrf(owner)})
	t.Logf("H7 owner set role=owner status=%d", bad.Code)
	if bad.Code == http.StatusOK {
		t.Fatalf("HACK H7: member became owner")
	}
	
	owner2 := registerMerchant(t, srv)
	other := doJSON(t, srv, "POST", "/v1/team/members/"+memberID+"/role", map[string]string{"role": "viewer"},
		requestOptions{cookies: owner2, headers: csrf(owner2)})
	t.Logf("H7 cross-merchant role change status=%d", other.Code)
	_ = ownerID
	if other.Code == http.StatusOK {
		t.Fatalf("HACK H7: cross-merchant member edited")
	}
}


func TestRedTeamH8_CheckoutTricks(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	secret := createKey(t, srv, owner, "secret")
	pub := createKey(t, srv, owner, "publishable")
	
	rec := doJSON(t, srv, "POST", "/v1/checkout/sessions", map[string]any{"order_id": "evil-1", "amount": 1}, bearer(pub))
	t.Logf("H8 unregistered pk status=%d", rec.Code)
	if rec.Code == http.StatusCreated {
		t.Fatalf("HACK H8: unregistered checkout created")
	}
	
	reg := doJSON(t, srv, "POST", "/v1/checkout/orders", map[string]any{"order_id": "evil-1", "amount": 1000}, bearer(secret))
	t.Logf("H8 register status=%d", reg.Code)
	rec2 := doJSON(t, srv, "POST", "/v1/checkout/sessions", map[string]any{"order_id": "evil-1", "amount": 1}, bearer(pub))
	t.Logf("H8 wrong amount status=%d", rec2.Code)
	if rec2.Code == http.StatusCreated {
		t.Fatalf("HACK H8: wrong amount accepted")
	}
	
	rec3 := doJSON(t, srv, "POST", "/v1/checkout/sessions", map[string]any{"order_id": "evil-1", "amount": 1000}, bearer(secret))
	t.Logf("H8 secret-on-sessions status=%d", rec3.Code)
	if rec3.Code == http.StatusCreated {
		t.Fatalf("HACK H8: secret used as publishable")
	}
	
	rec4 := doJSON(t, srv, "POST", "/v1/checkout/orders", map[string]any{"order_id": "evil-2", "amount": 1}, bearer(pub))
	t.Logf("H8 pub-on-orders status=%d", rec4.Code)
	if rec4.Code == http.StatusCreated {
		t.Fatalf("HACK H8: publishable registered order")
	}
	
	rec5 := doJSON(t, srv, "POST", "/v1/checkout/orders", map[string]any{"order_id": "evil-1", "amount": 9999}, bearer(secret))
	t.Logf("H8 re-register diff amount status=%d", rec5.Code)
	if rec5.Code == http.StatusCreated {
		t.Fatalf("HACK H8: re-priced registered order")
	}
}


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
	
	ctx := context.Background()
	_, err := srv.store.TOTPFor(ctx, "x", "y")
	_ = err
	_ = store.RoleAdmin
	_ = uuid.NewString()
	_ = fmt.Sprint()
}
