package httpx

import (
	"errors"
	"net/http"
	"strings"

	"paylix/server/internal/store"
	"paylix/server/internal/webhook"
)

func (s *Server) getWebhook(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	hook, err := s.hooks.Get(r.Context(), session.MerchantID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeJSON(w, http.StatusOK, map[string]any{"webhook": nil})
			return
		}
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"webhook": hook})
}

func (s *Server) saveWebhook(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	var input struct {
		URL    string `json:"url"`
		Active bool   `json:"active"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hook, secret, err := s.hooks.Set(r.Context(), session.MerchantID, strings.TrimSpace(input.URL), input.Active)
	if err != nil {
		if errors.Is(err, webhook.ErrInvalidURL) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		s.internalError(w, err)
		return
	}
	response := map[string]any{"webhook": hook}
	if secret != "" {
		response["secret"] = secret
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) rotateWebhook(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	secret, err := s.hooks.Rotate(r.Context(), session.MerchantID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "webhook is not configured")
			return
		}
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"secret": secret})
}
