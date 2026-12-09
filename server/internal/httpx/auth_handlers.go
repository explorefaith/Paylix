package httpx

import (
	"errors"
	"log"
	"strings"
	"time"

	"net/http"

	"paylix/server/internal/auth"
	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.allow("register:"+s.clientIP(r), 5, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}
	var input credentials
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
	passwordHash, err := crypto.HashPassword(input.Password)
	if err != nil {
		s.internalError(w, err)
		return
	}
	merchant, err := s.store.CreateMerchant(r.Context(), email, passwordHash)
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
	merchant := store.Merchant{ID: session.MerchantID, Email: session.Email, CreatedAt: session.CreatedAt}
	writeJSON(w, http.StatusOK, map[string]any{"merchant": merchant, "csrf_token": session.CSRF})
}

func (s *Server) internalError(w http.ResponseWriter, err error) {
	log.Printf("request failed: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func cleanName(value string) string {
	return strings.TrimSpace(value)
}
