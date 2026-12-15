package httpx

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/auth"
	"paylix/server/internal/device"
	"paylix/server/internal/store"
)

func (s *Server) listDevices(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	devices, err := s.store.ListDevices(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices})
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

// setDeviceStatus pauses or resumes one phone. Pausing is the reversible
// counterpart of revocation: the phone keeps its pairing, so resuming restores
// it, while a revoked phone has to be paired again.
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
