package httpx

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"paylix/server/internal/auth"
	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	// Code is the six digit authenticator code, or a recovery code, and is only
	// needed once two-factor is enabled for the account.
	Code string `json:"code"`
}

type registerInput struct {
	Email          string `json:"email"`
	Password       string `json:"password"`
	FullName       string `json:"full_name"`
	Username       string `json:"username"`
	DateOfBirth    string `json:"dob"`
	Gender         string `json:"gender"`
	BusinessType   string `json:"business_type"`
	BusinessName   string `json:"business_name"`
	ShopLogo       string `json:"shop_logo"`
	WhatsAppNumber string `json:"whatsapp_number"`
	PhoneNumber    string `json:"phone_number"`
	Country        string `json:"country"`
	City           string `json:"city"`
	Address        string `json:"address"`
	Website        string `json:"website"`
	TaxID          string `json:"tax_id"`
	LegalDocName   string `json:"legal_document_name"`
	LegalDocType   string `json:"legal_document_type"`
}

var (
	usernameRE  = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,30}$`)
	phoneRE     = regexp.MustCompile(`^[+0-9][0-9 ()-]{6,19}$`)
	countryRE   = regexp.MustCompile(`^[A-Za-z ]{2,60}$`)
	genderSet   = map[string]bool{"male": true, "female": true, "other": true, "prefer_not_to_say": true}
	bizTypeSet  = map[string]bool{"sole_proprietorship": true, "partnership": true, "limited_company": true, "freelancer": true, "other": true}
	legalDocSet = map[string]bool{"trade_license": true, "nid": true, "passport": true, "company_registration": true, "tax_certificate": true, "other": true}
)

// parseProfile validates optional signup fields. Empty means not given.
func parseProfile(input registerInput) (store.MerchantProfile, string) {
	p := store.MerchantProfile{
		FullName:     strings.TrimSpace(input.FullName),
		Username:     strings.TrimSpace(input.Username),
		Gender:       strings.TrimSpace(input.Gender),
		BusinessType: strings.TrimSpace(input.BusinessType),
		BusinessName: strings.TrimSpace(input.BusinessName),
		PhoneNumber:  strings.TrimSpace(input.PhoneNumber),
		Country:      strings.TrimSpace(input.Country),
		City:         strings.TrimSpace(input.City),
		Address:      strings.TrimSpace(input.Address),
		Website:      strings.TrimSpace(input.Website),
		TaxID:        strings.TrimSpace(input.TaxID),
		LegalDocName: strings.TrimSpace(input.LegalDocName),
		LegalDocType: strings.TrimSpace(input.LegalDocType),
	}
	logo, logoProblem := normalizeShopLogo(input.ShopLogo)
	if logoProblem != "" {
		return p, logoProblem
	}
	p.ShopLogo = logo
	if p.Gender != "" && !genderSet[p.Gender] {
		return p, "invalid gender"
	}
	if p.BusinessType != "" && !bizTypeSet[p.BusinessType] {
		return p, "invalid business type"
	}
	if p.LegalDocType != "" && !legalDocSet[p.LegalDocType] {
		return p, "invalid legal document type"
	}
	if p.Username != "" && !usernameRE.MatchString(p.Username) {
		return p, "username must be 3-30 letters, numbers, dots, underscores or hyphens"
	}
	whatsapp := strings.TrimSpace(input.WhatsAppNumber)
	if whatsapp != "" && !phoneRE.MatchString(whatsapp) {
		return p, "invalid WhatsApp number"
	}
	p.WhatsAppNumber = whatsapp
	if p.PhoneNumber != "" && !phoneRE.MatchString(p.PhoneNumber) {
		return p, "invalid phone number"
	}
	if p.Country != "" && !countryRE.MatchString(p.Country) {
		return p, "invalid country"
	}
	if dobText := strings.TrimSpace(input.DateOfBirth); dobText != "" {
		dob, err := time.Parse("2006-01-02", dobText)
		if err != nil || dob.After(time.Now()) {
			return p, "invalid date of birth"
		}
		p.DateOfBirth = &dob
	}
	for _, item := range []struct {
		name, value string
		max         int
	}{
		{"full name", p.FullName, 120}, {"business name", p.BusinessName, 160},
		{"address", p.Address, 300}, {"website", p.Website, 200},
		{"tax id", p.TaxID, 60}, {"legal document name", p.LegalDocName, 200},
		{"city", p.City, 80},
	} {
		if len(item.value) > item.max {
			return p, item.name + " is too long"
		}
	}
	return p, ""
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if !s.allow(r.Context(), "register:"+s.clientIP(r), 5, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input registerInput
	if err := decodeJSONLimit(w, r, &input, maxProfileBody); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	email := auth.NormalizeEmail(input.Email)
	if err := auth.ValidateEmail(email); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := auth.ValidatePassword(input.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profile, badMsg := parseProfile(input)
	if badMsg != "" {
		writeError(w, http.StatusBadRequest, badMsg)
		return
	}
	passwordHash, err := crypto.HashPassword(input.Password)
	if err != nil {
		s.internalError(w, err)
		return
	}
	merchant, err := s.store.CreateMerchantWithProfile(r.Context(), email, passwordHash, profile)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			// Do not reveal whether the email exists. Same public shape as a
			// real signup, but no account and no session are created.
			writeJSON(w, http.StatusCreated, map[string]any{
				"merchant":       nil,
				"email_accepted": true,
				"email_verified": false,
				"already_exists": false,
				"message":        "If this email can be used, your account is ready. Sign in to continue.",
			})
			return
		}
		s.internalError(w, err)
		return
	}
	csrf, err := s.startSession(w, r, merchant.ID, "", store.RoleOwner)
	if err != nil {
		s.internalError(w, err)
		return
	}
	// Soft verification: the account works now, and the inbox gets a link to
	// prove itself. Mail failure must never fail a registration that succeeded.
	s.issueVerificationAfterRegister(r.Context(), principal{merchantID: merchant.ID, role: store.RoleOwner, email: email})
	writeJSON(w, http.StatusCreated, map[string]any{"merchant": merchant, "csrf_token": csrf, "role": store.RoleOwner, "email_verified": false})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if !s.allow(r.Context(), "login-ip:"+s.clientIP(r), 30, 15*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input credentials
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	email := auth.NormalizeEmail(input.Email)
	// Failed attempts are counted per email + IP pair, not per email alone, so
	// an attacker cannot lock the real owner out by failing guesses from
	// elsewhere. Only failures count; a correct password is never blocked here.
	failKey := "login-fail:" + email + ":" + s.clientIP(r)
	if s.limitReached(r.Context(), failKey, 8, 15*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	fail := func() {
		_ = s.allow(r.Context(), failKey, 8, 15*time.Minute)
	}
	if auth.ValidateEmail(email) != nil {
		crypto.VerifyPassword(input.Password, s.dummyHash)
		fail()
		writeError(w, http.StatusUnauthorized, "email or password is incorrect")
		return
	}
	who, passwordHash, err := s.findPrincipal(r, email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			crypto.VerifyPassword(input.Password, s.dummyHash)
			fail()
			writeError(w, http.StatusUnauthorized, "email or password is incorrect")
			return
		}
		s.internalError(w, err)
		return
	}
	if !crypto.VerifyPassword(input.Password, passwordHash) {
		fail()
		writeError(w, http.StatusUnauthorized, "email or password is incorrect")
		return
	}
	if !s.checkTwoFactor(w, r, who, input.Code) {
		return
	}
	merchant, err := s.store.MerchantByID(r.Context(), who.merchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	// The dashboard seeds its account cache from this response, so a field the
	// dashboard reads must be here: without it the verification banner would not
	// appear until the next full load.
	verified, err := s.store.EmailVerified(r.Context(), who.merchantID, who.memberID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	if who.memberID != "" {
		if err := s.store.TouchMemberLogin(r.Context(), who.memberID); err != nil {
			s.internalError(w, err)
			return
		}
	}
	csrf, err := s.startSession(w, r, who.merchantID, who.memberID, who.role)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"merchant":       merchant,
		"csrf_token":     csrf,
		"role":           who.role,
		"email_verified": verified,
		"user":           who.userJSON(),
	})
}

// principal is whoever is signing in: the owner (the merchants row) or a member.
type principal struct {
	merchantID string
	memberID   string
	role       string
	email      string
}

func (p principal) userJSON() map[string]any {
	return map[string]any{"email": p.email, "role": p.role, "member_id": p.memberID, "owner": p.memberID == ""}
}

// findPrincipal resolves an email to the owner or to a member. The owner is tried
// first, exactly as before members existed, so existing accounts are unaffected.
func (s *Server) findPrincipal(r *http.Request, email string) (principal, string, error) {
	merchant, passwordHash, err := s.store.MerchantByEmail(r.Context(), email)
	if err == nil {
		return principal{merchantID: merchant.ID, role: store.RoleOwner, email: merchant.Email}, passwordHash, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return principal{}, "", err
	}
	member, memberHash, err := s.store.MemberByEmail(r.Context(), email)
	if err != nil {
		return principal{}, "", err
	}
	// A member who has not accepted an invitation yet cannot sign in, and a
	// removed member does not exist as far as signing in is concerned.
	if member.Status != "active" {
		return principal{}, "", store.ErrNotFound
	}
	return principal{merchantID: member.MerchantID, memberID: member.ID, role: member.Role, email: member.Email}, memberHash, nil
}

// checkTwoFactor enforces a confirmed authenticator when one exists. It writes the
// response and returns false when the caller should stop.
func (s *Server) checkTwoFactor(w http.ResponseWriter, r *http.Request, who principal, code string) bool {
	credential, err := s.store.TOTPFor(r.Context(), who.merchantID, who.memberID)
	if errors.Is(err, store.ErrNotFound) {
		return true
	}
	if err != nil {
		s.internalError(w, err)
		return false
	}
	if credential.ConfirmedAt == nil {
		// Enrolment was started and abandoned; it does not protect anything yet.
		return true
	}
	if strings.TrimSpace(code) == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error":               "two-factor code required",
			"two_factor_required": true,
		})
		return false
	}
	secret, err := s.encryptor.Decrypt(credential.SecretEncrypted, []byte("totp-secret"))
	if err != nil {
		s.internalError(w, err)
		return false
	}
	if step, ok := auth.VerifyTOTP(secret, code, time.Now()); ok {
		accepted, err := s.store.AcceptTOTPStep(r.Context(), credential.ID, step)
		if err != nil {
			s.internalError(w, err)
			return false
		}
		if !accepted {
			writeError(w, http.StatusUnauthorized, "that two-factor code was already used")
			return false
		}
		return true
	}
	// Not a live code, so it may be a recovery code.
	used, err := s.store.ConsumeRecoveryCode(r.Context(), credential.ID, auth.HashRecoveryCode(code))
	if err != nil {
		s.internalError(w, err)
		return false
	}
	if !used {
		writeError(w, http.StatusUnauthorized, "two-factor code is incorrect")
		return false
	}
	return true
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, merchantID, memberID, role string) (string, error) {
	token, err := crypto.RandomToken(32)
	if err != nil {
		return "", err
	}
	csrf, err := crypto.RandomToken(32)
	if err != nil {
		return "", err
	}
	if err := s.store.CreateSessionRecord(r.Context(), store.SessionRecord{
		MerchantID: merchantID,
		MemberID:   memberID,
		Role:       role,
		TokenHash:  crypto.SHA256(token),
		CSRF:       csrf,
		ExpiresAt:  time.Now().Add(s.cfg.SessionTTL),
		UserAgent:  r.UserAgent(),
		IP:         s.clientIP(r),
	}); err != nil {
		return "", err
	}
	s.setSessionCookies(w, token, csrf)
	return csrf, nil
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	session, ok := sessionFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	if err := s.store.DeleteSession(r.Context(), session.ID); err != nil {
		s.internalError(w, err)
		return
	}
	s.clearSessionCookies(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	session, ok := sessionFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	merchant, err := s.store.MerchantByID(r.Context(), session.MerchantID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "sign in required")
			return
		}
		s.internalError(w, err)
		return
	}
	who := principal{merchantID: session.MerchantID, memberID: session.MemberID, role: session.Role, email: session.Email}
	verified, err := s.store.EmailVerified(r.Context(), session.MerchantID, session.MemberID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"merchant":       merchant,
		"csrf_token":     session.CSRF,
		"role":           session.Role,
		"email_verified": verified,
		"user":           who.userJSON(),
	})
}

func (s *Server) internalError(w http.ResponseWriter, err error) {
	log.Printf("request failed: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}
