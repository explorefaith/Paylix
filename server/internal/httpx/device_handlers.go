package httpx

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"paylix/server/internal/message"
)

func (s *Server) uploadMessage(w http.ResponseWriter, r *http.Request) {
	device, _ := deviceFrom(r.Context())
	if !s.limiter.allow("upload:"+device.ID, 120, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many messages, try again later")
		return
	}
	var input struct {
		Provider   string `json:"provider"`
		SenderID   string `json:"sender_id"`
		Body       string `json:"body"`
		ReceivedAt string `json:"received_at"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	provider := strings.ToLower(strings.TrimSpace(input.Provider))
	if provider != "bkash" && provider != "nagad" {
		writeError(w, http.StatusBadRequest, "provider must be bkash or nagad")
		return
	}
	senderID := strings.TrimSpace(input.SenderID)
	if !senderPattern.MatchString(senderID) {
		writeError(w, http.StatusBadRequest, "sender_id is invalid")
		return
	}
	smsBody := strings.TrimSpace(input.Body)
	if len(smsBody) < 1 || len(smsBody) > 4000 {
		writeError(w, http.StatusBadRequest, "body must be 1 to 4000 bytes")
		return
	}
	receivedAt := time.Now().UTC()
	if input.ReceivedAt != "" {
		parsed, err := time.Parse(time.RFC3339, input.ReceivedAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "received_at must be RFC3339")
			return
		}
		receivedAt = parsed.UTC()
		now := time.Now().UTC()
		if receivedAt.After(now.Add(5*time.Minute)) || receivedAt.Before(now.AddDate(0, 0, -30)) {
			writeError(w, http.StatusBadRequest, "received_at is outside the accepted window")
			return
		}
	}
	receipt, err := s.messages.Receive(r.Context(), device.MerchantID, device.ID, provider, senderID, smsBody, receivedAt)
	if err != nil {
		if errors.Is(err, message.ErrSenderNotAllowed) || errors.Is(err, message.ErrSensitiveMessage) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, receipt)
}

func (s *Server) heartbeat(w http.ResponseWriter, r *http.Request) {
	if err := decodeJSON(w, r, &struct{}{}); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "server_time": time.Now().UTC()})
}
