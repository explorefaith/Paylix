package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"swippay/server/internal/auth"
	"swippay/server/internal/crypto"
	"swippay/server/internal/store"
)



func memberSession(t *testing.T, srv *Server, merchantID, role, password string) (store.MerchantMember, []*http.Cookie) {
	t.Helper()
	email := fmt.Sprintf("member-%s@example.test", uuid.NewString())
	codeHash := crypto.SHA256("invite-code-" + email)
	if _, err := srv.store.CreateInvite(context.Background(), merchantID, email, role, codeHash, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	passwordHash, err := crypto.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	member, err := srv.store.ConsumeInvite(context.Background(), codeHash, passwordHash)
	if err != nil {
		t.Fatal(err)
	}
	recorder := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": password}, requestOptions{})
	if recorder.Code != http.StatusOK {
		t.Fatalf("member sign-in failed: %d %s", recorder.Code, recorder.Body.String())
	}
	var body struct {
		Role string `json:"role"`
		User struct {
			MemberID string `json:"member_id"`
			Owner    bool   `json:"owner"`
		} `json:"user"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Role != role || body.User.Owner || body.User.MemberID != member.ID {
		t.Fatalf("sign-in reported %#v for a %s member", body, role)
	}
	return member, recorder.Result().Cookies()
}

func ownerMerchantID(t *testing.T, srv *Server, cookies []*http.Cookie) string {
	t.Helper()
	recorder := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	if recorder.Code != http.StatusOK {
		t.Fatalf("/v1/auth/me returned %d", recorder.Code)
	}
	var body struct {
		Merchant struct {
			ID string `json:"id"`
		} `json:"merchant"`
		Role string `json:"role"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Role != store.RoleOwner {
		t.Fatalf("the account owner reported role %q", body.Role)
	}
	return body.Merchant.ID
}




func TestMemberRoleLimitsWhatTheDashboardAllows(t *testing.T) {
	srv := newTestServer(t)
	ownerCookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, ownerCookies)

	_, viewerCookies := memberSession(t, srv, merchantID, store.RoleViewer, "viewer-password-123")
	viewerCSRF := csrfOf(viewerCookies)

	
	if recorder := doJSON(t, srv, "GET", "/v1/dashboard/summary", nil, requestOptions{cookies: viewerCookies}); recorder.Code != http.StatusOK {
		t.Fatalf("a viewer could not read the dashboard: %d", recorder.Code)
	}
	
	settings := doJSON(t, srv, "POST", "/v1/api-keys", map[string]string{"name": "sneaky"},
		requestOptions{cookies: viewerCookies, headers: map[string]string{"X-CSRF-Token": viewerCSRF}})
	if settings.Code != http.StatusForbidden {
		t.Fatalf("a viewer created an API key: %d %s", settings.Code, settings.Body.String())
	}
	
	review := doJSON(t, srv, "POST", "/v1/orders/order-1/review",
		map[string]string{"decision": "reject", "note": "no"},
		requestOptions{cookies: viewerCookies, headers: map[string]string{"X-CSRF-Token": viewerCSRF}})
	if review.Code != http.StatusForbidden {
		t.Fatalf("a viewer reviewed a payment: %d %s", review.Code, review.Body.String())
	}
	
	owner := doJSON(t, srv, "POST", "/v1/api-keys", map[string]string{"name": "owner key"},
		requestOptions{cookies: ownerCookies, headers: map[string]string{"X-CSRF-Token": csrfOf(ownerCookies)}})
	if owner.Code != http.StatusCreated {
		t.Fatalf("the owner could not create an API key: %d %s", owner.Code, owner.Body.String())
	}
}


func TestOperatorCanReviewButNotChangeSettings(t *testing.T) {
	srv := newTestServer(t)
	ownerCookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, ownerCookies)

	_, operatorCookies := memberSession(t, srv, merchantID, store.RoleOperator, "operator-password-123")
	operatorCSRF := csrfOf(operatorCookies)
	headers := map[string]string{"X-CSRF-Token": operatorCSRF}

	
	
	review := doJSON(t, srv, "POST", "/v1/orders/does-not-exist/review",
		map[string]string{"decision": "reject", "note": "not mine"},
		requestOptions{cookies: operatorCookies, headers: headers})
	if review.Code != http.StatusNotFound {
		t.Fatalf("an operator was blocked from reviewing: %d %s", review.Code, review.Body.String())
	}
	keys := doJSON(t, srv, "POST", "/v1/api-keys", map[string]string{"name": "nope"},
		requestOptions{cookies: operatorCookies, headers: headers})
	if keys.Code != http.StatusForbidden {
		t.Fatalf("an operator created an API key: %d %s", keys.Code, keys.Body.String())
	}
}



func TestTwoFactorIsRequiredAtSignInAndCannotBeReplayed(t *testing.T) {
	srv := newTestServer(t)
	ownerCookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, ownerCookies)

	email := fmt.Sprintf("totp-%s@example.test", uuid.NewString())
	password := "totp-password-123"
	codeHash := crypto.SHA256("totp-invite-" + email)
	if _, err := srv.store.CreateInvite(context.Background(), merchantID, email, store.RoleAdmin, codeHash, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	passwordHash, err := crypto.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	member, err := srv.store.ConsumeInvite(context.Background(), codeHash, passwordHash)
	if err != nil {
		t.Fatal(err)
	}

	secret := []byte("01234567890123456789")
	encrypted, err := srv.encryptor.Encrypt(secret, []byte("totp-secret"))
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.store.SaveTOTPSecret(context.Background(), merchantID, member.ID, encrypted); err != nil {
		t.Fatal(err)
	}
	
	if recorder := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": password}, requestOptions{}); recorder.Code != http.StatusOK {
		t.Fatalf("an unconfirmed enrolment blocked sign-in: %d %s", recorder.Code, recorder.Body.String())
	}
	if err := srv.store.ConfirmTOTP(context.Background(), merchantID, member.ID, [][]byte{crypto.SHA256("recovery")}); err != nil {
		t.Fatal(err)
	}

	
	missing := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": password}, requestOptions{})
	if missing.Code != http.StatusUnauthorized {
		t.Fatalf("sign-in without a code returned %d", missing.Code)
	}
	var flagged struct {
		TwoFactorRequired bool `json:"two_factor_required"`
	}
	if err := json.Unmarshal(missing.Body.Bytes(), &flagged); err != nil {
		t.Fatal(err)
	}
	if !flagged.TwoFactorRequired {
		t.Fatalf("the refusal did not ask for a code: %s", missing.Body.String())
	}

	
	if recorder := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": password, "code": "000000"}, requestOptions{}); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("a wrong code returned %d", recorder.Code)
	}

	code := auth.TOTPCodeAt(secret, time.Now())
	accepted := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": password, "code": code}, requestOptions{})
	if accepted.Code != http.StatusOK {
		t.Fatalf("a valid code was refused: %d %s", accepted.Code, accepted.Body.String())
	}
	
	replayed := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": password, "code": code}, requestOptions{})
	if replayed.Code != http.StatusUnauthorized {
		t.Fatalf("a replayed code was accepted: %d %s", replayed.Code, replayed.Body.String())
	}

	
	recovery := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": password, "code": "recovery"}, requestOptions{})
	if recovery.Code != http.StatusOK {
		t.Fatalf("a recovery code was refused: %d %s", recovery.Code, recovery.Body.String())
	}
	again := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": password, "code": "recovery"}, requestOptions{})
	if again.Code != http.StatusUnauthorized {
		t.Fatalf("a spent recovery code was accepted: %d", again.Code)
	}
}


func TestRemovingAMemberEndsTheirSession(t *testing.T) {
	srv := newTestServer(t)
	ownerCookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, ownerCookies)

	member, memberCookies := memberSession(t, srv, merchantID, store.RoleAdmin, "removed-password-123")
	if recorder := doJSON(t, srv, "GET", "/v1/dashboard/summary", nil, requestOptions{cookies: memberCookies}); recorder.Code != http.StatusOK {
		t.Fatalf("the member could not read before removal: %d", recorder.Code)
	}
	if err := srv.store.DeleteMember(context.Background(), merchantID, member.ID); err != nil {
		t.Fatal(err)
	}
	if recorder := doJSON(t, srv, "GET", "/v1/dashboard/summary", nil, requestOptions{cookies: memberCookies}); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("a removed member still had access: %d", recorder.Code)
	}
}
