package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// captureMailer records outgoing recovery mail instead of delivering it, and
// hands the token in each link back to the test. Registration and forgotten
// passwords send in the background, so the lock and the wait helpers below are
// what make assertions deterministic.
type captureMailer struct {
	mu       sync.Mutex
	messages []capturedMail
}

type capturedMail struct {
	to      string
	subject string
	body    string
}

func (c *captureMailer) Send(_ context.Context, to, subject, text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messages = append(c.messages, capturedMail{to: to, subject: subject, body: text})
	return nil
}

func (c *captureMailer) snapshot() []capturedMail {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]capturedMail(nil), c.messages...)
}

func (c *captureMailer) tokensFor(purposePath string) []string {
	var tokens []string
	for _, message := range c.snapshot() {
		for _, match := range tokenPattern.FindAllStringSubmatch(message.body, -1) {
			token := match[1]
			if strings.Contains(message.body, purposePath+"?token="+token) {
				tokens = append(tokens, token)
			}
		}
	}
	return tokens
}

var tokenPattern = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)
var codePattern = regexp.MustCompile(`[Yy]our code is ([0-9]{6})`)

func (c *captureMailer) lastToken(t *testing.T, purposePath string) string {
	t.Helper()
	tokens := c.waitForTokens(t, purposePath, 1)
	return tokens[len(tokens)-1]
}

func (c *captureMailer) codesFor(subject string) []string {
	var codes []string
	for _, message := range c.snapshot() {
		if !strings.HasPrefix(message.subject, subject) {
			continue
		}
		for _, match := range codePattern.FindAllStringSubmatch(message.body, -1) {
			codes = append(codes, match[1])
		}
	}
	return codes
}

func (c *captureMailer) lastCode(t *testing.T, subject string) string {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if codes := c.codesFor(subject); len(codes) > 0 {
			return codes[len(codes)-1]
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for a code in %q mail", subject)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// waitForTokens polls until at least min links of a purpose have arrived. The
// sends that happen after a response are still expected within a moment; a
// timeout is a real failure, not a reason to sleep through the test.
func (c *captureMailer) waitForTokens(t *testing.T, purposePath string, min int) []string {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if tokens := c.tokensFor(purposePath); len(tokens) >= min {
			return tokens
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d %s mail(s); got %d messages",
				min, purposePath, len(c.snapshot()))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func newRecoveryServer(t *testing.T) (*Server, *captureMailer) {
	t.Helper()
	srv := newTestServer(t)
	mailer := &captureMailer{}
	srv.mail = mailer
	return srv, mailer
}

func forgot(t *testing.T, srv *Server, email string) *httptestRecorder {
	t.Helper()
	return doJSON(t, srv, "POST", "/v1/auth/forgot-password", map[string]string{"email": email}, requestOptions{})
}

// The forgot-password answer must not reveal whether the account exists. Same
// status, same body, for a real account, a missing one, and a malformed email.
func TestForgotPasswordDoesNotEnumerateAccounts(t *testing.T) {
	srv, mail := newRecoveryServer(t)
	cookies := registerMerchant(t, srv)
	_ = cookies
	known := emailOf(t, srv, cookies)

	bodies := map[string]string{}
	for name, email := range map[string]string{
		"known":   known,
		"unknown": "nobody-" + emailSuffix() + "@example.test",
		"invalid": "not-an-email",
	} {
		recorder := forgot(t, srv, email)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: forgot returned %d %s", name, recorder.Code, recorder.Body.String())
		}
		bodies[name] = recorder.Body.String()
	}
	if bodies["known"] != bodies["unknown"] || bodies["known"] != bodies["invalid"] {
		t.Fatalf("answers differ by account state:\nknown:   %s\nunknown: %s\ninvalid: %s",
			bodies["known"], bodies["unknown"], bodies["invalid"])
	}
	// Exactly one reset mail (the known account), none for the others. The send
	// is detached from the response, so wait for it before counting.
	mail.waitForTokens(t, "/reset-password", 1)
	if got := len(mail.tokensFor("/reset-password")); got != 1 {
		t.Fatalf("reset mails sent = %d, want 1", got)
	}
}

// The whole recovery path: verify from the register mail, reset from the forgot
// mail, old sessions die, the token cannot be replayed, and a verification
// token cannot reset a password.
func TestPasswordResetAndEmailVerificationFlow(t *testing.T) {
	srv, mail := newRecoveryServer(t)
	cookies := registerMerchant(t, srv)
	email := emailOf(t, srv, cookies)

	// Register sent a verification mail (soft: the account is unverified).
	verifyToken := mail.lastToken(t, "/verify-email")
	me := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), `"email_verified":false`) {
		t.Fatalf("new account is not flagged unverified: %d %s", me.Code, me.Body.String())
	}

	// A verify token must not work as a reset token.
	wrongPurpose := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"token": verifyToken, "password": "a-brand-new-password"}, requestOptions{})
	if wrongPurpose.Code != http.StatusBadRequest {
		t.Fatalf("a verification token reset a password: %d %s", wrongPurpose.Code, wrongPurpose.Body.String())
	}

	// Verify properly, then the flag flips.
	verified := doJSON(t, srv, "POST", "/v1/auth/verify-email", map[string]string{"token": verifyToken}, requestOptions{})
	if verified.Code != http.StatusOK {
		t.Fatalf("verify failed: %d %s", verified.Code, verified.Body.String())
	}
	me = doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	if !strings.Contains(me.Body.String(), `"email_verified":true`) {
		t.Fatalf("account still unverified after verify: %s", me.Body.String())
	}
	// And the same link cannot be spent twice.
	replay := doJSON(t, srv, "POST", "/v1/auth/verify-email", map[string]string{"token": verifyToken}, requestOptions{})
	if replay.Code != http.StatusBadRequest {
		t.Fatalf("a spent verification link was accepted again: %d", replay.Code)
	}

	// Forgot -> reset mail -> reset -> old password dead, new password works,
	// and the session above is revoked.
	forgot(t, srv, email)
	resetToken := mail.lastToken(t, "/reset-password")
	reset := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"token": resetToken, "password": "a-brand-new-password"}, requestOptions{})
	if reset.Code != http.StatusOK {
		t.Fatalf("reset failed: %d %s", reset.Code, reset.Body.String())
	}
	stale := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	if stale.Code != http.StatusUnauthorized {
		t.Fatalf("the pre-reset session survived the reset: %d %s", stale.Code, stale.Body.String())
	}
	oldLogin := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": "a-perfectly-long-password"}, requestOptions{})
	if oldLogin.Code != http.StatusUnauthorized {
		t.Fatalf("the old password still signs in: %d", oldLogin.Code)
	}
	newLogin := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": "a-brand-new-password"}, requestOptions{})
	if newLogin.Code != http.StatusOK {
		t.Fatalf("the new password does not sign in: %d %s", newLogin.Code, newLogin.Body.String())
	}
	// Token reuse is refused.
	reused := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"token": resetToken, "password": "yet-another-password"}, requestOptions{})
	if reused.Code != http.StatusBadRequest {
		t.Fatalf("a spent reset token was accepted again: %d", reused.Code)
	}
}

// An expired reset token is refused, and a short password is refused before the
// token is even looked at.
func TestExpiredResetTokenIsRefused(t *testing.T) {
	srv, mail := newRecoveryServer(t)
	cookies := registerMerchant(t, srv)
	email := emailOf(t, srv, cookies)
	forgot(t, srv, email)
	token := mail.lastToken(t, "/reset-password")

	if _, err := srv.store.Pool().Exec(context.Background(),
		`UPDATE auth_tokens SET expires_at = now() - interval '1 minute' WHERE token_hash = $1`,
		sha256Of(token)); err != nil {
		t.Fatal(err)
	}
	expired := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"token": token, "password": "a-brand-new-password"}, requestOptions{})
	if expired.Code != http.StatusBadRequest {
		t.Fatalf("an expired token reset a password: %d %s", expired.Code, expired.Body.String())
	}
	short := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"token": token, "password": "short"}, requestOptions{})
	if short.Code != http.StatusBadRequest {
		t.Fatalf("a short password was accepted: %d %s", short.Code, short.Body.String())
	}
}

// Resend only works signed in, is idempotent once verified, and a newer request
// supersedes the older link.
func TestResendVerification(t *testing.T) {
	srv, mail := newRecoveryServer(t)
	cookies := registerMerchant(t, srv)

	anon := doJSON(t, srv, "POST", "/v1/auth/resend-verification", map[string]any{}, requestOptions{})
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("resend without a session returned %d", anon.Code)
	}

	// The registration mail is detached, so take its link first. After the
	// resend there are two links and arrival order is not request order.
	registerToken := mail.lastToken(t, "/verify-email")

	resent := doJSON(t, srv, "POST", "/v1/auth/resend-verification", map[string]any{},
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrfOf(cookies)}})
	if resent.Code != http.StatusOK {
		t.Fatalf("resend failed: %d %s", resent.Code, resent.Body.String())
	}
	tokens := mail.waitForTokens(t, "/verify-email", 2)
	var second string
	for _, token := range tokens {
		if token != registerToken {
			second = token
		}
	}
	if second == "" {
		t.Fatalf("resend produced no new link: %v", tokens)
	}
	stale := doJSON(t, srv, "POST", "/v1/auth/verify-email",
		map[string]string{"token": registerToken}, requestOptions{})
	if stale.Code != http.StatusBadRequest {
		t.Fatalf("a superseded verification link still worked: %d", stale.Code)
	}
	ok := doJSON(t, srv, "POST", "/v1/auth/verify-email", map[string]string{"token": second}, requestOptions{})
	if ok.Code != http.StatusOK {
		t.Fatalf("the newest verification link failed: %d %s", ok.Code, ok.Body.String())
	}
	again := doJSON(t, srv, "POST", "/v1/auth/resend-verification", map[string]any{},
		requestOptions{cookies: cookies, headers: map[string]string{"X-CSRF-Token": csrfOf(cookies)}})
	if again.Code != http.StatusOK || !strings.Contains(again.Body.String(), `"email_verified":true`) {
		t.Fatalf("resend after verification did not report verified: %d %s", again.Code, again.Body.String())
	}
}

// A member (not the owner) goes through the same recovery, and resetting their
// password ends only their sessions.
func TestMemberPasswordReset(t *testing.T) {
	srv, mail := newRecoveryServer(t)
	ownerCookies := registerMerchant(t, srv)
	ownerEmail := emailOf(t, srv, ownerCookies)
	_ = ownerEmail

	memberEmail := "member-" + emailSuffix() + "@example.test"
	invite := doJSON(t, srv, "POST", "/v1/team/invites",
		map[string]any{"email": memberEmail, "role": "operator"},
		requestOptions{cookies: ownerCookies, headers: map[string]string{"X-CSRF-Token": csrfOf(ownerCookies)}})
	if invite.Code != http.StatusCreated {
		t.Fatalf("creating the invite failed: %d %s", invite.Code, invite.Body.String())
	}
	var inviteBody struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(invite.Body.Bytes(), &inviteBody); err != nil || inviteBody.Code == "" {
		t.Fatalf("no invite code in %s", invite.Body.String())
	}
	accepted := doJSON(t, srv, "POST", "/v1/team/invites/accept",
		map[string]string{"code": inviteBody.Code, "password": "member-password-123"}, requestOptions{})
	if accepted.Code != http.StatusOK && accepted.Code != http.StatusCreated {
		t.Fatalf("accepting the invite failed: %d %s", accepted.Code, accepted.Body.String())
	}
	memberCookies := accepted.Result().Cookies()
	if len(memberCookies) == 0 {
		t.Fatalf("accepting the invite set no session cookies")
	}

	forgot(t, srv, memberEmail)
	token := mail.lastToken(t, "/reset-password")
	reset := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"token": token, "password": "member-new-password-1"}, requestOptions{})
	if reset.Code != http.StatusOK {
		t.Fatalf("member reset failed: %d %s", reset.Code, reset.Body.String())
	}
	stale := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: memberCookies})
	if stale.Code != http.StatusUnauthorized {
		t.Fatalf("the member's old session survived the reset: %d", stale.Code)
	}
	// The owner's session is untouched.
	ownerMe := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: ownerCookies})
	if ownerMe.Code != http.StatusOK {
		t.Fatalf("the owner's session was ended by a member reset: %d %s", ownerMe.Code, ownerMe.Body.String())
	}
}

// The dashboard seeds its account cache from the login response, so the
// verification flag has to be in that response. Without it the banner appears
// only after a full reload — which is exactly the bug this test pins.
func TestLoginReportsEmailVerification(t *testing.T) {
	srv, mail := newRecoveryServer(t)
	cookies := registerMerchant(t, srv)
	email := emailOf(t, srv, cookies)

	login := func() string {
		recorder := doJSON(t, srv, "POST", "/v1/auth/login",
			map[string]string{"email": email, "password": "a-perfectly-long-password"}, requestOptions{})
		if recorder.Code != http.StatusOK {
			t.Fatalf("login failed: %d %s", recorder.Code, recorder.Body.String())
		}
		return recorder.Body.String()
	}
	if body := login(); !strings.Contains(body, `"email_verified":false`) {
		t.Fatalf("login does not report the unverified inbox: %s", body)
	}
	token := mail.lastToken(t, "/verify-email")
	if verified := doJSON(t, srv, "POST", "/v1/auth/verify-email",
		map[string]string{"token": token}, requestOptions{}); verified.Code != http.StatusOK {
		t.Fatalf("verify failed: %d %s", verified.Code, verified.Body.String())
	}
	if body := login(); !strings.Contains(body, `"email_verified":true`) {
		t.Fatalf("login does not report the verified inbox: %s", body)
	}
}

// The code in the mail is a second way to spend the same reset. Typing it works,
// a wrong one is refused, and using it also kills the link from the same mail —
// one credential, two shapes.
func TestPasswordResetWithEmailCode(t *testing.T) {
	srv, mail := newRecoveryServer(t)
	cookies := registerMerchant(t, srv)
	email := emailOf(t, srv, cookies)

	forgot(t, srv, email)
	code := mail.lastCode(t, "Reset your SwipPay password")
	linkToken := mail.lastToken(t, "/reset-password")

	wrong := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"email": email, "code": wrongCode(code), "password": "a-brand-new-password"}, requestOptions{})
	if wrong.Code != http.StatusBadRequest {
		t.Fatalf("a wrong code reset the password: %d %s", wrong.Code, wrong.Body.String())
	}
	// An address with no account gets exactly the same answer and status.
	unknown := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"email": "nobody-" + emailSuffix() + "@example.test", "code": code, "password": "a-brand-new-password"}, requestOptions{})
	if unknown.Code != wrong.Code || unknown.Body.String() != wrong.Body.String() {
		t.Fatalf("the answer differs by account state: known %d %s / unknown %d %s",
			wrong.Code, wrong.Body.String(), unknown.Code, unknown.Body.String())
	}

	reset := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"email": email, "code": code, "password": "a-brand-new-password"}, requestOptions{})
	if reset.Code != http.StatusOK {
		t.Fatalf("the emailed code did not reset the password: %d %s", reset.Code, reset.Body.String())
	}
	reused := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"email": email, "code": code, "password": "yet-another-password"}, requestOptions{})
	if reused.Code != http.StatusBadRequest {
		t.Fatalf("a spent code was accepted again: %d", reused.Code)
	}
	linkSpent := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"token": linkToken, "password": "yet-another-password"}, requestOptions{})
	if linkSpent.Code != http.StatusBadRequest {
		t.Fatalf("the link survived the code being used: %d", linkSpent.Code)
	}
	oldLogin := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": "a-perfectly-long-password"}, requestOptions{})
	if oldLogin.Code != http.StatusUnauthorized {
		t.Fatalf("the old password still signs in: %d", oldLogin.Code)
	}
	newLogin := doJSON(t, srv, "POST", "/v1/auth/login",
		map[string]string{"email": email, "password": "a-brand-new-password"}, requestOptions{})
	if newLogin.Code != http.StatusOK {
		t.Fatalf("the new password does not sign in: %d %s", newLogin.Code, newLogin.Body.String())
	}
}

// Verification accepts the code too, and only once.
func TestEmailVerificationWithEmailCode(t *testing.T) {
	srv, mail := newRecoveryServer(t)
	cookies := registerMerchant(t, srv)
	email := emailOf(t, srv, cookies)

	code := mail.lastCode(t, "Verify your SwipPay email")
	verify := doJSON(t, srv, "POST", "/v1/auth/verify-email",
		map[string]string{"email": email, "code": code}, requestOptions{})
	if verify.Code != http.StatusOK {
		t.Fatalf("the emailed code did not verify the inbox: %d %s", verify.Code, verify.Body.String())
	}
	me := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	if !strings.Contains(me.Body.String(), `"email_verified":true`) {
		t.Fatalf("account still unverified after the code: %s", me.Body.String())
	}
	reuse := doJSON(t, srv, "POST", "/v1/auth/verify-email",
		map[string]string{"email": email, "code": code}, requestOptions{})
	if reuse.Code != http.StatusBadRequest {
		t.Fatalf("a spent verification code was accepted again: %d", reuse.Code)
	}
}

// The attempt counter is the reason a six-digit code is safe: five wrong guesses
// burn it, even if the right one follows.
func TestRecoveryCodeAttemptLimit(t *testing.T) {
	srv, mail := newRecoveryServer(t)
	cookies := registerMerchant(t, srv)
	email := emailOf(t, srv, cookies)

	forgot(t, srv, email)
	code := mail.lastCode(t, "Reset your SwipPay password")
	for attempt := 0; attempt < 5; attempt++ {
		wrong := doJSON(t, srv, "POST", "/v1/auth/reset-password",
			map[string]string{"email": email, "code": wrongCode(code), "password": "a-brand-new-password"}, requestOptions{})
		if wrong.Code != http.StatusBadRequest {
			t.Fatalf("attempt %d: a wrong code was accepted: %d", attempt+1, wrong.Code)
		}
	}
	afterLimit := doJSON(t, srv, "POST", "/v1/auth/reset-password",
		map[string]string{"email": email, "code": code, "password": "a-brand-new-password"}, requestOptions{})
	if afterLimit.Code != http.StatusBadRequest {
		t.Fatalf("the code still worked after five wrong attempts: %d %s", afterLimit.Code, afterLimit.Body.String())
	}
}

// wrongCode returns the same code with its last digit changed, which is the
// smallest possible miss.
func wrongCode(code string) string {
	if code == "" {
		return "000000"
	}
	last := code[len(code)-1]
	replacement := byte('0')
	if last == '0' {
		replacement = '1'
	}
	return code[:len(code)-1] + string(replacement)
}

func emailOf(t *testing.T, srv *Server, cookies []*http.Cookie) string {
	t.Helper()
	recorder := doJSON(t, srv, "GET", "/v1/auth/me", nil, requestOptions{cookies: cookies})
	if recorder.Code != http.StatusOK {
		t.Fatalf("reading the account failed: %d %s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Merchant struct {
			Email string `json:"email"`
		} `json:"merchant"`
		User struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Merchant.Email != "" {
		return payload.Merchant.Email
	}
	return payload.User.Email
}

func emailSuffix() string {
	// Enough entropy to keep test accounts apart without a uuid import cycle.
	return fmt.Sprintf("%d", time.Now().UnixNano()%100000000)
}

// httptestRecorder is an alias kept local to this file's tests.
type httptestRecorder = httptest.ResponseRecorder
