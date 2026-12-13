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
	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

// memberSession creates a member of the given role through the invitation flow
// and signs in as them, returning the member and their cookies.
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

// A member signs in with their own password and only gets what their role
// allows: a viewer can read the dashboard but cannot change settings or review a
// payment.
func TestMemberRoleLimitsWhatTheDashboardAllows(t *testing.T) {
	srv := newTestServer(t)
	ownerCookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, ownerCookies)

	_, viewerCookies := memberSession(t, srv, merchantID, store.RoleViewer, "viewer-password-123")
	viewerCSRF := csrfOf(viewerCookies)

	// Reading is allowed.
	if recorder := doJSON(t, srv, "GET", "/v1/dashboard/summary", nil, requestOptions{cookies: viewerCookies}); recorder.Code != http.StatusOK {
		t.Fatalf("a viewer could not read the dashboard: %d", recorder.Code)
	}
	// Changing settings is not.
	settings := doJSON(t, srv, "POST", "/v1/api-keys", map[string]string{"name": "sneaky"},
		requestOptions{cookies: viewerCookies, headers: map[string]string{"X-CSRF-Token": viewerCSRF}})
	if settings.Code != http.StatusForbidden {
		t.Fatalf("a viewer created an API key: %d %s", settings.Code, settings.Body.String())
	}
	// Neither is reviewing a payment.
	review := doJSON(t, srv, "POST", "/v1/orders/order-1/review",
		map[string]string{"decision": "reject", "note": "no"},
		requestOptions{cookies: viewerCookies, headers: map[string]string{"X-CSRF-Token": viewerCSRF}})
	if review.Code != http.StatusForbidden {
		t.Fatalf("a viewer reviewed a payment: %d %s", review.Code, review.Body.String())
	}
	// The owner is unaffected.
	owner := doJSON(t, srv, "POST", "/v1/api-keys", map[string]string{"name": "owner key"},
		requestOptions{cookies: ownerCookies, headers: map[string]string{"X-CSRF-Token": csrfOf(ownerCookies)}})
	if owner.Code != http.StatusCreated {
		t.Fatalf("the owner could not create an API key: %d %s", owner.Code, owner.Body.String())
	}
}

// An operator may review payments but still may not change settings.
func TestOperatorCanReviewButNotChangeSettings(t *testing.T) {
	srv := newTestServer(t)
	ownerCookies := registerMerchant(t, srv)
	merchantID := ownerMerchantID(t, srv, ownerCookies)

	_, operatorCookies := memberSession(t, srv, merchantID, store.RoleOperator, "operator-password-123")
	operatorCSRF := csrfOf(operatorCookies)
	headers := map[string]string{"X-CSRF-Token": operatorCSRF}

	// Reviewing an order that does not exist is a 404, which proves the role gate
	// let the request through to the handler.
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

// Two-factor is enforced at sign-in once it is confirmed, and a code cannot be
// replayed inside its own window.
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
	// Enrolment started but not confirmed must not block sign-in.
	if recorder := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": password}, requestOptions{}); recorder.Code != http.StatusOK {
		t.Fatalf("an unconfirmed enrolment blocked sign-in: %d %s", recorder.Code, recorder.Body.String())
	}
	if err := srv.store.ConfirmTOTP(context.Background(), merchantID, member.ID, [][]byte{crypto.SHA256("recovery")}); err != nil {
		t.Fatal(err)
	}

	// Now the code is required, and the response says so.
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

	// A wrong code is refused.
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
	// The same code cannot be used again, even inside its thirty second window.
	replayed := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": password, "code": code}, requestOptions{})
	if replayed.Code != http.StatusUnauthorized {
		t.Fatalf("a replayed code was accepted: %d %s", replayed.Code, replayed.Body.String())
	}

	// A recovery code works once and then stops working.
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

// A removed member cannot keep using the session they already had.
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
