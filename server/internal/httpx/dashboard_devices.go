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
	if !s.limiter.allow("pairing-create:"+session.MerchantID, 20, 10*time.Minute) {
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
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) pair(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.allow("pair:"+s.clientIP(r), 15, 10*time.Minute) {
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
