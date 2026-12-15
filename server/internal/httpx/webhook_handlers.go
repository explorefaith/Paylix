package httpx

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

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

// allowWebhookWrite rate limits webhook management per merchant. Saving or
// updating an endpoint resolves DNS and writes an audit row, so a loop of calls
// must not become a free database and network amplifier.
func (s *Server) allowWebhookWrite(w http.ResponseWriter, r *http.Request, session sessionState) bool {
	if !s.allow(r.Context(), "webhooks:"+session.MerchantID, 60, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many webhook changes, try again later")
		return false
	}
	return true
}

func (s *Server) saveWebhook(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allowWebhookWrite(w, r, session) {
		return
	}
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
	if !s.allowWebhookWrite(w, r, session) {
		return
	}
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

// normalizeWebhookName trims a name and returns the fallback when it is empty.
func normalizeWebhookName(raw, fallback string) (string, bool) {
	name := strings.TrimSpace(raw)
	if name == "" {
		name = fallback
	}
	if utf8.RuneCountInString(name) > 80 {
		return "", false
	}
	return name, true
}

// listWebhooks handles GET /v1/webhooks: every endpoint of the merchant.
func (s *Server) listWebhooks(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	hooks, err := s.hooks.List(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"webhooks": hooks})
}

// createWebhook handles POST /v1/webhooks. The signing secret is in this answer
// and nowhere else.
func (s *Server) createWebhook(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allowWebhookWrite(w, r, session) {
		return
	}
	var input struct {
		Name   string `json:"name"`
		URL    string `json:"url"`
		Active *bool  `json:"active"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name, ok := normalizeWebhookName(input.Name, "Endpoint")
	if !ok {
		writeError(w, http.StatusBadRequest, "name must be at most 80 characters")
		return
	}
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	hook, secret, err := s.hooks.Create(r.Context(), session.MerchantID, name, strings.TrimSpace(input.URL), active)
	if err != nil {
		if errors.Is(err, webhook.ErrInvalidURL) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, store.ErrLimit) {
			writeError(w, http.StatusConflict, "you can add up to 10 webhook endpoints")
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "webhook.created", "webhook", hook.ID, map[string]any{"url": hook.URL, "active": hook.Active})
	writeJSON(w, http.StatusCreated, map[string]any{"webhook": hook, "secret": secret})
}

// updateWebhook handles PUT /v1/webhooks/{id}.
func (s *Server) updateWebhook(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allowWebhookWrite(w, r, session) {
		return
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "webhook not found")
		return
	}
	var input struct {
		Name   string `json:"name"`
		URL    string `json:"url"`
		Active *bool  `json:"active"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name, ok := normalizeWebhookName(input.Name, "")
	if !ok {
		writeError(w, http.StatusBadRequest, "name must be at most 80 characters")
		return
	}
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	hook, err := s.hooks.Update(r.Context(), session.MerchantID, id, name, strings.TrimSpace(input.URL), active)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "webhook not found")
			return
		}
		if errors.Is(err, webhook.ErrInvalidURL) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "webhook.updated", "webhook", hook.ID, map[string]any{"url": hook.URL, "active": hook.Active})
	writeJSON(w, http.StatusOK, map[string]any{"webhook": hook})
}

// deleteWebhook handles DELETE /v1/webhooks/{id}.
func (s *Server) deleteWebhook(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allowWebhookWrite(w, r, session) {
		return
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "webhook not found")
		return
	}
	if err := s.hooks.Delete(r.Context(), session.MerchantID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "webhook not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "webhook.deleted", "webhook", id, nil)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// rotateWebhookByID handles POST /v1/webhooks/{id}/rotate.
func (s *Server) rotateWebhookByID(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allowWebhookWrite(w, r, session) {
		return
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "webhook not found")
		return
	}
	secret, err := s.hooks.RotateByID(r.Context(), session.MerchantID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "webhook not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "webhook.secret_rotated", "webhook", id, nil)
	writeJSON(w, http.StatusOK, map[string]string{"secret": secret})
}
