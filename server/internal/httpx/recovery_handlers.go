package httpx

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"paylix/server/internal/auth"
	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

// Token lifetimes. A reset link is short because it stands in for the password;
// a verification link can be a day because all it earns is a quieter dashboard.
const (
	passwordResetTTL   = time.Hour
	emailVerifyTTL     = 24 * time.Hour
	recoveryTokenBytes = 32
	recoveryCodeDigits = 6
)

// forgotPasswordGeneric is the one answer every forgot-password request gets,
// whether the account exists or not. Anything that varies with the account —
// status, wording, timing that leaks through a missing mail send — turns this
// endpoint into an account-enumeration oracle.
const forgotPasswordGeneric = "If an account exists for that email, a reset link is on its way."

// invalidResetCredential covers both a bad link and a bad code. The wording does
// not say which one was wrong, because an attacker probing codes should not
// learn that the email exists either.
const invalidResetCredential = "this reset link or code is invalid or has expired. Ask for a new one from the sign-in page."

const invalidVerifyCredential = "this verification link or code is invalid or has expired. Sign in and send a new one from the dashboard."

// forgotPassword handles POST /v1/auth/forgot-password.
func (s *Server) forgotPassword(w http.ResponseWriter, r *http.Request) {
	if !s.allow(r.Context(), "forgot-ip:"+s.clientIP(r), 10, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input struct {
		Email string `json:"email"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	email := auth.NormalizeEmail(input.Email)
	// Count per email + IP pair so a stranger cannot exhaust the owner's reset
	// mails. The generic answer is kept either way.
	if !s.allow(r.Context(), "forgot-email-ip:"+email+":"+s.clientIP(r), 3, time.Hour) {
		// Still the generic answer: rate limiting must not become the oracle.
		writeJSON(w, http.StatusOK, map[string]string{"message": forgotPasswordGeneric})
		return
	}
	if err := auth.ValidateEmail(email); err != nil {
		writeJSON(w, http.StatusOK, map[string]string{"message": forgotPasswordGeneric})
		return
	}

	who, _, err := s.findPrincipal(r, email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeJSON(w, http.StatusOK, map[string]string{"message": forgotPasswordGeneric})
			return
		}
		s.internalError(w, err)
		return
	}
	// A member who has not accepted an invitation has no password to reset yet;
	// findPrincipal already refuses them as not found, so they land above.
	raw, code, err := s.createRecoveryToken(r.Context(), who, store.AuthPurposePasswordReset, passwordResetTTL)
	if err != nil {
		// The answer does not change. A failure is the operator's problem to
		// notice in the log, not the visitor's to learn about.
		log.Printf("issue password reset token: %v", err)
		writeJSON(w, http.StatusOK, map[string]string{"message": forgotPasswordGeneric})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": forgotPasswordGeneric})
	// The mail is the slow part, and it only happens when the account exists.
	// Sending it before the response would make response time an account oracle
	// and would make a stalled relay a reason to stop answering.
	s.deliverRecoveryMailInBackground(r.Context(), who, store.AuthPurposePasswordReset, raw, code)
}

// resetPassword handles POST /v1/auth/reset-password. Either the link token or
// the emailed code is enough; they are the same credential, so one spends both.
func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	if !s.allow(r.Context(), "reset-ip:"+s.clientIP(r), 20, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input struct {
		Token    string `json:"token"`
		Email    string `json:"email"`
		Code     string `json:"code"`
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	token := strings.TrimSpace(input.Token)
	code := strings.TrimSpace(input.Code)
	email := auth.NormalizeEmail(input.Email)
	if token == "" && (email == "" || code == "") {
		writeError(w, http.StatusBadRequest, "open the link from the email, or enter the email and the six-digit code")
		return
	}
	if err := auth.ValidatePassword(input.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	consumed, err := s.consumeResetCredential(r, token, email, code)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusBadRequest, invalidResetCredential)
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	s.applyPasswordReset(w, r, consumed, input.Password)
}

// consumeResetCredential resolves either a link token or an email + code pair
// into the principal the reset acts on. A missing or unparseable credential is
// reported as ErrNotFound so both paths answer the same way.
func (s *Server) consumeResetCredential(r *http.Request, token, email, code string) (store.PendingAuthToken, error) {
	if token != "" {
		return s.store.ConsumeAuthToken(r.Context(), store.AuthPurposePasswordReset, crypto.SHA256(token))
	}
	if !isSixDigitCode(code) || auth.ValidateEmail(email) != nil {
		return store.PendingAuthToken{}, store.ErrNotFound
	}
	who, _, err := s.findPrincipal(r, email)
	if err != nil {
		return store.PendingAuthToken{}, err
	}
	return s.store.ConsumeAuthCode(r.Context(), who.merchantID, who.memberID, store.AuthPurposePasswordReset, crypto.SHA256(code))
}

func (s *Server) applyPasswordReset(w http.ResponseWriter, r *http.Request, consumed store.PendingAuthToken, password string) {
	passwordHash, err := crypto.HashPassword(password)
	if err != nil {
		s.internalError(w, err)
		return
	}
	if consumed.IsOwner() {
		err = s.store.SetMerchantPassword(r.Context(), consumed.MerchantID, passwordHash)
	} else {
		err = s.store.SetMemberPassword(r.Context(), consumed.MerchantID, consumed.MemberID, passwordHash)
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	// Every existing session ends. Whoever forgot the password — and whoever
	// might have been holding one of those sessions — signs in again.
	if _, err := s.store.RevokeAllSessions(r.Context(), consumed.MerchantID, consumed.MemberID); err != nil {
		log.Printf("revoke sessions after password reset: %v", err)
	}
	// The inbox that received the link has also proved itself.
	if err := s.store.MarkEmailVerified(r.Context(), consumed.MerchantID, consumed.MemberID); err != nil {
		log.Printf("mark email verified after reset: %v", err)
	}
	s.audit(r, consumed.MerchantID, "user", consumed.MerchantID, "auth.password_reset", "merchant", consumed.MerchantID, map[string]any{
		"member_id": consumed.MemberID,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// verifyEmail handles POST /v1/auth/verify-email. Like reset, it accepts the
// link token or the emailed code.
func (s *Server) verifyEmail(w http.ResponseWriter, r *http.Request) {
	if !s.allow(r.Context(), "verify-email-ip:"+s.clientIP(r), 20, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input struct {
		Token string `json:"token"`
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	token := strings.TrimSpace(input.Token)
	code := strings.TrimSpace(input.Code)
	email := auth.NormalizeEmail(input.Email)
	if token == "" && (email == "" || code == "") {
		writeError(w, http.StatusBadRequest, "open the link from the email, or enter the email and the six-digit code")
		return
	}

	consumed, err := s.consumeVerifyCredential(r, token, email, code)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusBadRequest, invalidVerifyCredential)
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	if err := s.store.MarkEmailVerified(r.Context(), consumed.MerchantID, consumed.MemberID); err != nil {
		s.internalError(w, err)
		return
	}
	s.audit(r, consumed.MerchantID, "user", consumed.MerchantID, "auth.email_verified", "merchant", consumed.MerchantID, map[string]any{
		"member_id": consumed.MemberID,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "email_verified": true})
}

func (s *Server) consumeVerifyCredential(r *http.Request, token, email, code string) (store.PendingAuthToken, error) {
	if token != "" {
		return s.store.ConsumeAuthToken(r.Context(), store.AuthPurposeEmailVerify, crypto.SHA256(token))
	}
	if !isSixDigitCode(code) || auth.ValidateEmail(email) != nil {
		return store.PendingAuthToken{}, store.ErrNotFound
	}
	who, _, err := s.findPrincipal(r, email)
	if err != nil {
		return store.PendingAuthToken{}, err
	}
	return s.store.ConsumeAuthCode(r.Context(), who.merchantID, who.memberID, store.AuthPurposeEmailVerify, crypto.SHA256(code))
}

// resendVerification handles POST /v1/auth/resend-verification (session required).
func (s *Server) resendVerification(w http.ResponseWriter, r *http.Request) {
	session, ok := sessionFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	if !s.allow(r.Context(), "resend-verify:"+session.MerchantID+":"+session.MemberID, 3, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "a verification email was already sent recently")
		return
	}
	who := principal{merchantID: session.MerchantID, memberID: session.MemberID, role: session.Role, email: session.Email}
	verified, err := s.store.EmailVerified(r.Context(), who.merchantID, who.memberID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	if verified {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "email_verified": true})
		return
	}
	if err := s.issueRecoveryToken(r.Context(), who, store.AuthPurposeEmailVerify, emailVerifyTTL); err != nil {
		log.Printf("issue verification token: %v", err)
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "email_verified": false})
}

// issueVerificationAfterRegister sends the soft verification mail for a brand-new
// account. Failure here never fails the registration: the account exists and the
// dashboard can resend. The send is detached so a slow relay cannot slow down
// sign-up.
func (s *Server) issueVerificationAfterRegister(ctx context.Context, who principal) {
	raw, code, err := s.createRecoveryToken(ctx, who, store.AuthPurposeEmailVerify, emailVerifyTTL)
	if err != nil {
		log.Printf("issue verification token after register: %v", err)
		return
	}
	s.deliverRecoveryMailInBackground(ctx, who, store.AuthPurposeEmailVerify, raw, code)
}

// issueRecoveryToken creates a token and mails the link and code, waiting for
// the send. It is for requests where the visitor asked for the mail and should
// learn that it failed (resending a verification link).
func (s *Server) issueRecoveryToken(ctx context.Context, who principal, purpose string, ttl time.Duration) error {
	raw, code, err := s.createRecoveryToken(ctx, who, purpose, ttl)
	if err != nil {
		return err
	}
	return s.sendRecoveryMail(ctx, who, purpose, raw, code)
}

// createRecoveryToken supersedes older live tokens of the same purpose and
// stores a fresh one. The plaintexts are returned to the caller once and only
// their hashes reach the database.
func (s *Server) createRecoveryToken(ctx context.Context, who principal, purpose string, ttl time.Duration) (string, string, error) {
	raw, err := crypto.RandomToken(recoveryTokenBytes)
	if err != nil {
		return "", "", err
	}
	code, err := crypto.RandomDigits(recoveryCodeDigits)
	if err != nil {
		return "", "", err
	}
	if err := s.store.InvalidateAuthTokens(ctx, who.merchantID, who.memberID, purpose); err != nil {
		return "", "", err
	}
	if err := s.store.CreateAuthToken(ctx, who.merchantID, who.memberID, purpose,
		crypto.SHA256(raw), crypto.SHA256(code), time.Now().UTC().Add(ttl)); err != nil {
		return "", "", err
	}
	return raw, code, nil
}

func (s *Server) sendRecoveryMail(ctx context.Context, who principal, purpose, rawToken, code string) error {
	subject, text := recoveryMail(who, purpose, rawToken, code, s.cfg.PublicURL)
	return s.mail.Send(ctx, who.email, subject, text)
}

// deliverRecoveryMailInBackground sends the mail after the response no longer
// depends on it. The request context dies with the handler, so the send gets a
// detached context; the mailer applies its own timeout.
func (s *Server) deliverRecoveryMailInBackground(ctx context.Context, who principal, purpose, rawToken, code string) {
	ctx = context.WithoutCancel(ctx)
	go func() {
		if err := s.sendRecoveryMail(ctx, who, purpose, rawToken, code); err != nil {
			log.Printf("send %s mail: %v", purpose, err)
		}
	}()
}

// isSixDigitCode rejects anything that is not exactly the code shape we send, so
// a lookup never runs for obvious rubbish.
func isSixDigitCode(code string) bool {
	if len(code) != recoveryCodeDigits {
		return false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// recoveryMail carries the link and the code, which are the same credential in
// two forms. Someone on a desktop can click; someone reading mail on the phone
// they are trying to get back into can type the code.
func recoveryMail(who principal, purpose, rawToken, code, publicURL string) (string, string) {
	if purpose == store.AuthPurposePasswordReset {
		link := strings.TrimRight(publicURL, "/") + "/reset-password?token=" + rawToken
		return "Reset your SwipPay password",
			"Someone asked to reset the password for this SwipPay account.\n\n" +
				"Your code is " + code + ". Enter it on the reset page with this email address.\n\n" +
				"Or open this link within an hour to choose a new password:\n" + link + "\n\n" +
				"If you did not ask for this, ignore this email. Your password has not changed.\n"
	}
	link := strings.TrimRight(publicURL, "/") + "/verify-email?token=" + rawToken
	return "Verify your SwipPay email",
		"Confirm this is your inbox. Your code is " + code + ". Enter it on the verify page with this email address.\n\n" +
			"Or open this link within a day:\n" + link + "\n\n" +
			"Verifying lets SwipPay send password resets to you. Until you do, a forgotten password cannot be recovered.\n"
}
