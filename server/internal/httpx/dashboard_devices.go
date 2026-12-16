package httpx

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"swippay/server/internal/auth"
	"swippay/server/internal/device"
	"swippay/server/internal/store"
)

func (s *Server) listDevices(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	page := 1
	if value := strings.TrimSpace(r.URL.Query().Get("page")); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			page = parsed
		}
	}
	limit := 20
	if value := strings.TrimSpace(r.URL.Query().Get("limit")); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	devices, meta, err := s.store.ListDevicesPage(r.Context(), session.MerchantID, store.DeviceListQuery{
		Search:         strings.TrimSpace(r.URL.Query().Get("search")),
		Status:         strings.TrimSpace(r.URL.Query().Get("status")),
		Monitoring:     strings.TrimSpace(r.URL.Query().Get("monitoring")),
		AndroidVersion: strings.TrimSpace(r.URL.Query().Get("android_version")),
		Sort:           strings.TrimSpace(r.URL.Query().Get("sort")),
		Page:           page,
		Limit:          limit,
	})
	if err != nil {
		s.internalError(w, err)
		return
	}
	all, _ := s.store.ListDevices(r.Context(), session.MerchantID)
	summary := map[string]int{"total": len(all), "monitoring": 0, "paused": 0, "needs_attention": 0}
	for _, device := range all {
		if device.RevokedAt != nil {
			continue
		}
		if device.PausedAt != nil {
			summary["paused"]++
			continue
		}
		if !device.MonitoringEnabled {
			summary["needs_attention"]++
			continue
		}
		lastSeen := device.LastSeenAt
		if lastSeen == nil || time.Since(*lastSeen) > 45*time.Minute {
			summary["needs_attention"]++
			continue
		}
		summary["monitoring"]++
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices, "pagination": meta, "summary": summary})
}

func (s *Server) renameDevice(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "device not found")
		return
	}
	var input struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := auth.ValidateDeviceName(input.Name); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	device, err := s.store.RenameDevice(r.Context(), session.MerchantID, id, strings.TrimSpace(input.Name))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "device not found")
		} else {
			s.internalError(w, err)
		}
		return
	}
	s.auditAs(r, session, "device.renamed", "device", id, map[string]any{"name": device.Name})
	writeJSON(w, http.StatusOK, map[string]any{"device": device})
}

func (s *Server) deviceActivity(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "device not found")
		return
	}
	entries, err := s.store.ListAuditForSubject(r.Context(), session.MerchantID, "device", id, pathLimit(r))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"activity": entries})
}

func (s *Server) createPairing(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "pairing-create:"+session.MerchantID, 20, 10*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many pairing codes, try again later")
		return
	}
	pairing, err := s.devices.CreatePairing(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"pairing": pairing})
}

func (s *Server) revokeDevice(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "device not found")
		return
	}
	if err := s.store.RevokeDevice(r.Context(), session.MerchantID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "device not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "device.revoked", "device", id, nil)
	w.WriteHeader(http.StatusNoContent)
}




func (s *Server) setDeviceStatus(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "device not found")
		return
	}
	var input struct {
		Paused *bool `json:"paused"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if input.Paused == nil {
		writeError(w, http.StatusBadRequest, "paused must be true or false")
		return
	}
	device, err := s.store.SetDevicePaused(r.Context(), session.MerchantID, id, *input.Paused)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, "device not found")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, "this phone is revoked; pair it again instead")
		default:
			s.internalError(w, err)
		}
		return
	}
	action := "device.paused"
	if !*input.Paused {
		action = "device.resumed"
	}
	s.auditAs(r, session, action, "device", id, nil)
	writeJSON(w, http.StatusOK, map[string]any{"device": device})
}

func (s *Server) pair(w http.ResponseWriter, r *http.Request) {
	if !s.allow(r.Context(), "pair:"+s.clientIP(r), 15, 10*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many pairing attempts, try again later")
		return
	}
	var input struct {
		Code       string `json:"code"`
		DeviceName string `json:"device_name"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := auth.ValidateDeviceName(input.DeviceName); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	paired, secret, err := s.devices.Pair(r.Context(), input.Code, input.DeviceName)
	if err != nil {
		if errors.Is(err, device.ErrInvalidPairingCode) {
			writeError(w, http.StatusUnauthorized, err.Error())
			return
		}
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"device": paired, "secret": secret})
}
