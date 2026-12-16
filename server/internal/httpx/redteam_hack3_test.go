package httpx

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)





func TestRedTeamH11_FakeProxyHeaders(t *testing.T) {
	srv := newTestServer(t)
	email := fmt.Sprintf("victim2-%s@example.test", uuid.NewString())
	rec := doJSON(t, srv, "POST", "/v1/auth/register", map[string]string{"email": email, "password": "correct-horse-battery-1"}, requestOptions{})
	if rec.Code != http.StatusCreated {
		t.Fatalf("reg: %d %s", rec.Code, rec.Body.String())
	}
	blocked := false
	for i := 0; i < 40; i++ {
		hdr := map[string]string{
			"X-SwipPay-Proxy-Secret": "fake-secret",
			"X-SwipPay-Client-IP":    fmt.Sprintf("203.0.113.%d", i%250+1),
			"X-Forwarded-For":        fmt.Sprintf("198.51.100.%d", i%250+1),
			"X-Real-Ip":              fmt.Sprintf("192.0.2.%d", i%250+1),
		}
		r := doJSON(t, srv, "POST", "/v1/auth/login", map[string]string{"email": email, "password": "wrong-password-xyz"},
			requestOptions{headers: hdr})
		if r.Code == http.StatusTooManyRequests {
			blocked = true
			t.Logf("blocked at attempt %d", i)
			break
		}
	}
	if !blocked {
		t.Fatalf("HACK H11: fake proxy headers bypassed login limit")
	}
}


func TestRedTeamH12_InjectionInputs(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	queries := []string{
		"/v1/transactions?q=" + "%27%20OR%20%271%27%3D%271",
		"/v1/transactions?q=" + "%27%3B%20DROP%20TABLE%20merchants%3B--",
		"/v1/orders?q=" + "%25%27%20UNION%20SELECT%20*%20FROM%20merchants--",
		"/v1/transactions?limit=999999",
		"/v1/transactions?limit=-1&sort=" + "%27",
		"/v1/transactions/" + "%27%20OR%201=1--",
		"/v1/orders/" + uuid.NewString() + "%27",
	}
	for _, path := range queries {
		rec := doJSON(t, srv, "GET", path, nil, requestOptions{cookies: owner})
		t.Logf("H12 %s status=%d", path, rec.Code)
		if rec.Code == http.StatusInternalServerError {
			t.Fatalf("HACK H12: 500 on injection input %s body=%s", path, rec.Body.String())
		}
		
		if strings.Contains(rec.Body.String(), "$argon") || strings.Contains(rec.Body.String(), "password_hash") {
			t.Fatalf("HACK H12: hash leaked on %s", path)
		}
	}
}


func TestRedTeamH13_VerifyWithoutTransaction(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	secret := createKey(t, srv, owner, "secret")
	pub := createKey(t, srv, owner, "publishable")
	
	r1 := doJSON(t, srv, "POST", "/v1/verify", map[string]any{"provider": "bkash", "trx_id": "ABC12345", "amount": 1000, "order_id": "o1"}, bearer(pub))
	t.Logf("H13 pk verify status=%d", r1.Code)
	if r1.Code == http.StatusOK {
		t.Fatalf("HACK H13: publishable verified payment")
	}
	
	r2 := doJSON(t, srv, "POST", "/v1/verify", map[string]any{"provider": "bkash", "trx_id": "FAKE9999", "amount": 1000, "order_id": "o1"}, bearer(secret))
	t.Logf("H13 secret fake trx status=%d body=%s", r2.Code, r2.Body.String())
	if strings.Contains(r2.Body.String(), `"verified"`) {
		t.Fatalf("HACK H13: fake trx verified")
	}
	
	r3 := doJSON(t, srv, "POST", "/v1/verify", map[string]any{"provider": "bkash", "trx_id": "FAKE9999", "amount": 1000, "order_id": "o1"}, requestOptions{})
	t.Logf("H13 no-key verify status=%d", r3.Code)
	if r3.Code == http.StatusOK {
		t.Fatalf("HACK H13: no-key verify ok")
	}
}


func TestRedTeamH14_CSRFAndOrigin(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	
	r1 := doJSON(t, srv, "POST", "/v1/api-keys", map[string]string{"name": "evil", "type": "secret"},
		requestOptions{cookies: owner, headers: map[string]string{"Origin": "https://evil.com"}})
	t.Logf("H14 no-csrf evil-origin status=%d", r1.Code)
	if r1.Code == http.StatusCreated {
		t.Fatalf("HACK H14: CSRF write accepted")
	}
	
	r2 := doJSON(t, srv, "POST", "/v1/api-keys", map[string]string{"name": "evil2", "type": "secret"},
		requestOptions{cookies: owner, headers: map[string]string{"X-CSRF-Token": csrfOf(owner), "Origin": "https://evil.com"}})
	t.Logf("H14 csrf+evil-origin status=%d body=%s", r2.Code, r2.Body.String())
	
	r3 := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: []*http.Cookie{{Name: "swippay_session", Value: "fake-token-1234567890"}}})
	t.Logf("H14 fake session status=%d", r3.Code)
	if r3.Code == http.StatusOK {
		t.Fatalf("HACK H14: fake session accepted")
	}
}
