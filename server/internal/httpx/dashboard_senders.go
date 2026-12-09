package httpx

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"paylix/server/internal/store"
)

var senderPattern = regexp.MustCompile(`^[A-Za-z0-9+][A-Za-z0-9+ -]{2,31}$`)

func (s *Server) listSenders(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	senders, err := s.store.ListAllowedSenders(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"allowed_senders": senders})
}

func (s *Server) addSender(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	var input struct {
		Provider string `json:"provider"`
		SenderID string `json:"sender_id"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	provider := strings.ToLower(strings.TrimSpace(input.Provider))
	senderID := strings.TrimSpace(input.SenderID)
	if provider != "bkash" && provider != "nagad" {
		writeError(w, http.StatusBadRequest, "provider must be bkash or nagad")
		return
	}
	if !senderPattern.MatchString(senderID) {
		writeError(w, http.StatusBadRequest, "sender_id must be 3 to 32 letters, digits, spaces, plus or hyphen")
		return
	}
	sender, err := s.store.AddAllowedSender(r.Context(), session.MerchantID, provider, senderID)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			writeError(w, http.StatusConflict, "sender is already allowed")
			return
		}
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"allowed_sender": sender})
}

func (s *Server) deleteSender(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "sender not found")
		return
	}
	if err := s.store.DeleteAllowedSender(r.Context(), session.MerchantID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "sender not found")
			return
		}
		s.internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
