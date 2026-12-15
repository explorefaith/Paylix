package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"paylix/server/internal/auth"
	"paylix/server/internal/store"
)

func csrf(cookies []*http.Cookie) map[string]string {
	return map[string]string{"X-CSRF-Token": csrfOf(cookies)}
}

func loginCookies(t *testing.T, srv *Server, email, password string) []*http.Cookie {
	t.Helper()
	rec := doJSON(t, srv, "POST", "/v1/auth/login", map[string]string{"email": email, "password": password}, requestOptions{})
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
	}
	return rec.Result().Cookies()
}

func inviteMember(t *testing.T, srv *Server, ownerCookies []*http.Cookie, role string) (*http.Cookie, string, string) {
	t.Helper()
	email := fmt.Sprintf("member-%s@example.test", uuid.NewString())
	rec := doJSON(t, srv, "POST", "/v1/team/invites", map[string]string{"email": email, "role": role},
		requestOptions{cookies: ownerCookies, headers: csrf(ownerCookies)})
	if rec.Code != http.StatusCreated {
		t.Fatalf("invite failed: %d %s", rec.Code, rec.Body.String())
	}
	var p struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.Code == "" {
		t.Fatalf("no invite code: %s", rec.Body.String())
	}
	acc := doJSON(t, srv, "POST", "/v1/team/invites/accept", map[string]string{"code": p.Code, "password": "member-password-123"},
		requestOptions{})
	if acc.Code != http.StatusCreated {
		t.Fatalf("accept failed: %d %s", acc.Code, acc.Body.String())
	}
	var mp struct {
		Member struct {
			ID string `json:"id"`
		} `json:"member"`
	}
	_ = json.Unmarshal(acc.Body.Bytes(), &mp)
	return acc.Result().Cookies()[0], email, mp.Member.ID
}

// H2: demoted member keeps old role in live session
func TestRedTeamH2_DemotedMemberKeepsAdmin(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	mid := merchantIDOf(t, srv, owner)
	mcookie, _, memberID := inviteMember(t, srv, owner, "admin")
	cookies := []*http.Cookie{mcookie}
	// get csrf from me
	me := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	var payload struct {
		CSRF string `json:"csrf_token"`
		Role string `json:"role"`
	}
	_ = json.Unmarshal(me.Body.Bytes(), &payload)
	if payload.Role != "admin" {
		t.Fatalf("expected admin, got %s body=%s", payload.Role, me.Body.String())
	}
	// demote to viewer
	demote := doJSON(t, srv, "POST", "/v1/team/members/"+memberID+"/role", map[string]string{"role": "viewer"},
		requestOptions{cookies: owner, headers: csrf(owner)})
	if demote.Code != http.StatusOK {
		t.Fatalf("demote failed: %d %s", demote.Code, demote.Body.String())
	}
	_ = mid
	// now try settings write with the SAME old session
	rec := doJSON(t, srv, "POST", "/v1/api-keys", map[string]string{"name": "evil", "type": "secret"},
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": payload.CSRF}})
	t.Logf("H2 old session after demote: create-key status=%d body=%s", rec.Code, rec.Body.String())
	if rec.Code == http.StatusCreated {
		t.Fatalf("HACK H2 CONFIRMED: demoted member still admin")
	}
}

// H3: setup overwrites confirmed 2FA
func TestRedTeamH3_TwoFactorSetupDowngrade(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	mid := merchantIDOf(t, srv, owner)
	// setup + confirm
	setup := doJSON(t, srv, "POST", "/v1/merchant/2fa/setup", nil, requestOptions{cookies: owner, headers: csrf(owner)})
	if setup.Code != http.StatusOK {
		t.Fatalf("setup: %d %s", setup.Code, setup.Body.String())
	}
	var sp struct {
		Secret string `json:"secret"`
	}
	_ = json.Unmarshal(setup.Body.Bytes(), &sp)
	secret, err := auth.DecodeTOTPSecret(sp.Secret)
	if err != nil {
		t.Fatalf("decode secret: %v", err)
	}
	code := auth.TOTPCodeAt(secret, time.Now())
	conf := doJSON(t, srv, "POST", "/v1/merchant/2fa/confirm", map[string]string{"code": code},
		requestOptions{cookies: owner, headers: csrf(owner)})
	if conf.Code != http.StatusOK {
		t.Fatalf("confirm: %d %s", conf.Code, conf.Body.String())
	}
	// attacker with stolen session calls setup again
	setup2 := doJSON(t, srv, "POST", "/v1/merchant/2fa/setup", nil, requestOptions{cookies: owner, headers: csrf(owner)})
	t.Logf("H3 second setup status=%d", setup2.Code)
	cred, _ := srv.store.TOTPFor(context.Background(), mid, "")
	t.Logf("H3 after second setup confirmed_at=%v (nil means downgraded)", cred.ConfirmedAt)
	// now login WITHOUT code should succeed if downgraded
	email := ""
	me := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: owner})
	var mp struct {
		User struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	_ = json.Unmarshal(me.Body.Bytes(), &mp)
	email = mp.User.Email
	rec := doJSON(t, srv, "POST", "/v1/auth/login", map[string]string{"email": email, "password": "a-perfectly-long-password"}, requestOptions{})
	t.Logf("H3 login without 2FA code status=%d body=%s", rec.Code, rec.Body.String())
	if rec.Code == http.StatusOK {
		t.Fatalf("HACK H3 CONFIRMED: 2FA downgraded by setup")
	}
}

// H4: login brute force with X-Forwarded-For rotation + no proxy secret
func TestRedTeamH4_LoginBruteForceXFF(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	_ = owner
	// find email via DB? registerMerchant uses random email; instead create known one
	email := fmt.Sprintf("victim-%s@example.test", uuid.NewString())
	rec := doJSON(t, srv, "POST", "/v1/auth/register", map[string]string{"email": email, "password": "correct-horse-battery-1"}, requestOptions{})
	if rec.Code != http.StatusCreated {
		t.Fatalf("reg: %d %s", rec.Code, rec.Body.String())
	}
	blocked := false
	for i := 0; i < 40; i++ {
		ip := fmt.Sprintf("203.0.113.%d", i%250+1)
		r := doJSON(t, srv, "POST", "/v1/auth/login", map[string]string{"email": email, "password": "wrong-password-xyz"},
			requestOptions{headers: map[string]string{"X-Forwarded-For": ip}})
		if r.Code == http.StatusTooManyRequests {
			blocked = true
			t.Logf("blocked at attempt %d", i)
			break
		}
	}
	if !blocked {
		t.Fatalf("HACK H4 CONFIRMED: 40 wrong passwords with rotating XFF never blocked")
	}
}

// H4b: pair brute force - clientIP used, XFF rotation (needs real pair code? just count 429)
func TestRedTeamH4b_PairBruteForceXFF(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	_ = owner
	blocked := false
	for i := 0; i < 40; i++ {
		ip := fmt.Sprintf("198.51.100.%d", i%250+1)
		r := doJSON(t, srv, "POST", "/v1/pair", map[string]string{"code": "12345678", "device_name": "Phone"},
			requestOptions{headers: map[string]string{"X-Forwarded-For": ip}})
		if r.Code == http.StatusTooManyRequests {
			blocked = true
			t.Logf("pair blocked at attempt %d", i)
			break
		}
	}
	if !blocked {
		t.Fatalf("HACK H4b CONFIRMED: pair never blocked with rotating XFF")
	}
}

// H5: password reset code brute force - is there per-code/IP limiting beyond attempts=5?
func TestRedTeamH5_ResetCodeBruteForce(t *testing.T) {
	srv := newTestServer(t)
	email := fmt.Sprintf("reset-%s@example.test", uuid.NewString())
	rec := doJSON(t, srv, "POST", "/v1/auth/register", map[string]string{"email": email, "password": "correct-horse-battery-1"}, requestOptions{})
	if rec.Code != http.StatusCreated {
		t.Fatalf("reg: %d %s", rec.Code, rec.Body.String())
	}
	// request reset (mail fails silently in dev, but token created if account exists)
	fp := doJSON(t, srv, "POST", "/v1/auth/forgot-password", map[string]string{"email": email}, requestOptions{})
	t.Logf("forgot status=%d", fp.Code)
	blocked := false
	for i := 0; i < 30; i++ {
		r := doJSON(t, srv, "POST", "/v1/auth/reset-password",
			map[string]string{"email": email, "code": fmt.Sprintf("%06d", 100000+i), "password": "attacker-new-pass-123"}, requestOptions{})
		if r.Code == http.StatusTooManyRequests {
			blocked = true
			t.Logf("reset blocked at attempt %d", i)
			break
		}
	}
	if !blocked {
		t.Logf("H5 NOTE: reset code attempts not IP-blocked within 30 tries (per-code attempts=5 may still stop it)")
	}
}

// H6: self-service 2fa endpoints reachable by viewer member (any role)
func TestRedTeamH6_ViewerCanCall2FASetup(t *testing.T) {
	srv := newTestServer(t)
	owner := registerMerchant(t, srv)
	_, _, _ = inviteMember(t, srv, owner, "viewer")
	// viewer session
	// re-login member via cookies from invite is lost; instead invite again and capture
	mcookie, email, _ := inviteMember(t, srv, owner, "viewer")
	_ = email
	cookies := []*http.Cookie{mcookie}
	me := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	var payload struct {
		CSRF string `json:"csrf_token"`
		Role string `json:"role"`
	}
	_ = json.Unmarshal(me.Body.Bytes(), &payload)
	rec := doJSON(t, srv, "POST", "/v1/merchant/2fa/setup", nil,
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": payload.CSRF}})
	t.Logf("H6 viewer 2fa/setup status=%d role=%s body=%s", rec.Code, payload.Role, rec.Body.String())
	if rec.Code == http.StatusOK {
		t.Logf("H6 NOTE: viewer can setup own 2FA (may be intended self-service)")
	}
	_ = store.RoleViewer
}
