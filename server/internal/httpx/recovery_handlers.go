package httpx

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"swippay/server/internal/auth"
	"swippay/server/internal/crypto"
	"swippay/server/internal/store"
)



const (
	passwordResetTTL   = time.Hour
	emailVerifyTTL     = 24 * time.Hour
	recoveryTokenBytes = 32
	recoveryCodeDigits = 6
)





const forgotPasswordGeneric = "If an account exists for that email, a reset link is on its way."




const invalidResetCredential = "this reset link or code is invalid or has expired. Ask for a new one from the sign-in page."

const invalidVerifyCredential = "this verification link or code is invalid or has expired. Sign in and send a new one from the dashboard."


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
	
	
	if !s.allow(r.Context(), "forgot-email-ip:"+email+":"+s.clientIP(r), 3, time.Hour) {
		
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
	
	
	raw, code, err := s.createRecoveryToken(r.Context(), who, store.AuthPurposePasswordReset, passwordResetTTL)
	if err != nil {
		
		
		log.Printf("issue password reset token: %v", err)
		writeJSON(w, http.StatusOK, map[string]string{"message": forgotPasswordGeneric})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": forgotPasswordGeneric})
	
	
	
	s.deliverRecoveryMailInBackground(r.Context(), who, store.AuthPurposePasswordReset, raw, code)
}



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
	
	
	if _, err := s.store.RevokeAllSessions(r.Context(), consumed.MerchantID, consumed.MemberID); err != nil {
		log.Printf("revoke sessions after password reset: %v", err)
	}
	
	if err := s.store.MarkEmailVerified(r.Context(), consumed.MerchantID, consumed.MemberID); err != nil {
		log.Printf("mark email verified after reset: %v", err)
	}
	s.audit(r, consumed.MerchantID, "user", consumed.MerchantID, "auth.password_reset", "merchant", consumed.MerchantID, map[string]any{
		"member_id": consumed.MemberID,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}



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





func (s *Server) issueVerificationAfterRegister(ctx context.Context, who principal) {
	raw, code, err := s.createRecoveryToken(ctx, who, store.AuthPurposeEmailVerify, emailVerifyTTL)
	if err != nil {
		log.Printf("issue verification token after register: %v", err)
		return
	}
	s.deliverRecoveryMailInBackground(ctx, who, store.AuthPurposeEmailVerify, raw, code)
}




func (s *Server) issueRecoveryToken(ctx context.Context, who principal, purpose string, ttl time.Duration) error {
	raw, code, err := s.createRecoveryToken(ctx, who, purpose, ttl)
	if err != nil {
		return err
	}
	return s.sendRecoveryMail(ctx, who, purpose, raw, code)
}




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




func (s *Server) deliverRecoveryMailInBackground(ctx context.Context, who principal, purpose, rawToken, code string) {
	ctx = context.WithoutCancel(ctx)
	go func() {
		if err := s.sendRecoveryMail(ctx, who, purpose, rawToken, code); err != nil {
			log.Printf("send %s mail: %v", purpose, err)
		}
	}()
}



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
