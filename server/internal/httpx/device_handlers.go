package httpx

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"swippay/server/internal/message"
	"swippay/server/internal/parser"
)







func (s *Server) uploadMessage(w http.ResponseWriter, r *http.Request) {
	device, _ := deviceFrom(r.Context())
	if !s.allow(r.Context(), "upload:"+device.ID, 120, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many messages, try again later")
		return
	}
	var input struct {
		Provider   string `json:"provider"`
		SenderID   string `json:"sender_id"`
		Body       string `json:"body"`
		ReceivedAt string `json:"received_at"`
		
		
		ConfigVersion *int   `json:"config_version"`
		AppVersion    string `json:"app_version"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	provider := strings.ToLower(strings.TrimSpace(input.Provider))
	if !parser.IsSupported(provider) {
		writeError(w, http.StatusBadRequest, "provider must be bkash, nagad or rocket")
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
		
		
		if receivedAt.After(now.Add(5*time.Minute)) || receivedAt.Before(now.Add(-s.messageMaxAge())) {
			writeError(w, http.StatusBadRequest, "received_at is outside the accepted window")
			return
		}
	}
	configVersion := device.ConfigVersion
	if input.ConfigVersion != nil && *input.ConfigVersion > 0 {
		configVersion = *input.ConfigVersion
	}
	if strings.TrimSpace(input.AppVersion) != "" {
		if err := s.store.SetDeviceMonitorState(r.Context(), device.ID, true, input.AppVersion); err != nil {
			s.internalError(w, err)
			return
		}
	}
	receipt, err := s.messages.Receive(r.Context(), device.MerchantID, device.ID, configVersion, provider, senderID, smsBody, receivedAt)
	if err != nil {
		if errors.Is(err, message.ErrSenderNotAllowed) {
			
			
			writeJSON(w, http.StatusUnprocessableEntity, receipt)
			return
		}
		if errors.Is(err, message.ErrSensitiveMessage) || errors.Is(err, message.ErrProviderDisabled) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, receipt)
}

func (s *Server) heartbeat(w http.ResponseWriter, r *http.Request) {
	device, _ := deviceFrom(r.Context())
	var input struct {
		MonitoringEnabled *bool  `json:"monitoring_enabled"`
		AppVersion        string `json:"app_version"`
		Model             string `json:"model"`
		AndroidVersion    string `json:"android_version"`
		ConfigVersion     *int   `json:"config_version"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	monitoring := true
	if input.MonitoringEnabled != nil {
		monitoring = *input.MonitoringEnabled
	}
	if err := s.store.TouchHeartbeat(r.Context(), device.ID, monitoring, input.AppVersion, input.Model, input.AndroidVersion); err != nil {
		s.internalError(w, err)
		return
	}
	configVersion, err := s.store.BumpDeviceConfigVersionIfNeeded(r.Context(), device.ID, input.ConfigVersion)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"server_time":    time.Now().UTC(),
		"config_version": configVersion,
	})
}
