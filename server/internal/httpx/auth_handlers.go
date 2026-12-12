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
	if !s.limiter.allow("register:"+s.clientIP(r), 5, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input registerInput
	if err := decodeJSON(w, r, &input); err != nil {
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
			writeError(w, http.StatusConflict, "an account with this email already exists")
			return
		}
		s.internalError(w, err)
		return
	}
	csrf, err := s.startSession(w, r, merchant.ID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"merchant": merchant, "csrf_token": csrf})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.allow("login-ip:"+s.clientIP(r), 30, 15*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input credentials
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	email := auth.NormalizeEmail(input.Email)
	if !s.limiter.allow("login-email:"+email, 8, 15*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	if auth.ValidateEmail(email) != nil {
		crypto.VerifyPassword(input.Password, s.dummyHash)
		writeError(w, http.StatusUnauthorized, "email or password is incorrect")
		return
	}
	merchant, passwordHash, err := s.store.MerchantByEmail(r.Context(), email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			crypto.VerifyPassword(input.Password, s.dummyHash)
			writeError(w, http.StatusUnauthorized, "email or password is incorrect")
			return
		}
		s.internalError(w, err)
		return
	}
	if !crypto.VerifyPassword(input.Password, passwordHash) {
		writeError(w, http.StatusUnauthorized, "email or password is incorrect")
		return
	}
	csrf, err := s.startSession(w, r, merchant.ID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"merchant": merchant, "csrf_token": csrf})
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, merchantID string) (string, error) {
	token, err := crypto.RandomToken(32)
	if err != nil {
		return "", err
	}
	csrf, err := crypto.RandomToken(32)
	if err != nil {
		return "", err
	}
	expiresAt := time.Now().Add(s.cfg.SessionTTL)
	if err := s.store.CreateSession(r.Context(), merchantID, crypto.SHA256(token), csrf, expiresAt); err != nil {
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
	merchant := store.Merchant{ID: session.MerchantID, Email: session.Email, CreatedAt: session.MerchantCreatedAt}
	writeJSON(w, http.StatusOK, map[string]any{"merchant": merchant, "csrf_token": session.CSRF})
}

func (s *Server) internalError(w http.ResponseWriter, err error) {
	log.Printf("request failed: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}
