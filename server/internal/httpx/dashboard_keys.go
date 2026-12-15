package httpx

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

func (s *Server) listAPIKeys(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	keys, err := s.store.ListAPIKeys(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"api_keys": keys})
}

// apiKeyTypes are the two kinds of key a merchant can create, and the purpose
// each one carries. A secret key (`plx_`) calls the verify API from the
// merchant's own server. A publishable key (`pk_`) is the opposite: it is meant
// to be readable in a shop's page, so it can open a checkout session and can do
// nothing else — not verify, not read settings, not touch a device.
var apiKeyTypes = map[string]struct {
	Prefix string
	Scopes []string
}{
	"secret":      {Prefix: "plx_", Scopes: []string{store.ScopeVerify}},
	"publishable": {Prefix: "pk_", Scopes: []string{store.ScopeCheckout}},
}

func (s *Server) createAPIKey(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "create-key:"+session.MerchantID, 10, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many API keys, try again later")
		return
	}
	var input struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name := strings.TrimSpace(input.Name)
	if len(name) < 1 || len(name) > 60 {
		writeError(w, http.StatusBadRequest, "name must be 1 to 60 characters")
		return
	}
	// An omitted type is a secret key, which is what every caller created before
	// publishable keys existed.
	keyType := strings.ToLower(strings.TrimSpace(input.Type))
	if keyType == "" {
		keyType = "secret"
	}
	spec, known := apiKeyTypes[keyType]
	if !known {
		writeError(w, http.StatusBadRequest, "type must be secret or publishable")
		return
	}
	random, err := crypto.RandomToken(32)
	if err != nil {
		s.internalError(w, err)
		return
	}
	fullKey := spec.Prefix + random
	key, err := s.store.CreateAPIKey(r.Context(), session.MerchantID, name, fullKey[:12], spec.Scopes, crypto.SHA256(fullKey))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"api_key": key, "key": fullKey})
}

func (s *Server) revokeAPIKey(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "API key not found")
		return
	}
	if err := s.store.RevokeAPIKey(r.Context(), session.MerchantID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "API key not found")
			return
		}
		s.internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
