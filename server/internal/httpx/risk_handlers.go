package httpx

import (
	"net/http"
	"strings"
	"time"

	"swippay/server/internal/fraud"
	"swippay/server/internal/store"
)


func (s *Server) getRiskThresholds(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	thresholds, err := s.store.GetRiskThresholds(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"thresholds": thresholds, "defaults": fraud.DefaultThresholds()})
}




func (s *Server) updateRiskThresholds(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "risk-thresholds:"+session.MerchantID, 30, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many threshold changes, try again later")
		return
	}
	var input struct {
		ReviewFrom     string `json:"review_from"`
		QuarantineFrom string `json:"quarantine_from"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	next := fraud.Thresholds{
		ReviewFrom:     strings.ToLower(strings.TrimSpace(input.ReviewFrom)),
		QuarantineFrom: strings.ToLower(strings.TrimSpace(input.QuarantineFrom)),
	}
	if !fraud.ValidThresholds(next) {
		writeError(w, http.StatusBadRequest, "review_from must be low..high, quarantine_from must be medium..critical, and quarantine must be above review")
		return
	}
	previous, err := s.store.GetRiskThresholds(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	stored, err := s.store.SetRiskThresholds(r.Context(), session.MerchantID, store.RiskThresholds{
		ReviewFrom:     next.ReviewFrom,
		QuarantineFrom: next.QuarantineFrom,
	})
	if err != nil {
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "merchant.risk_thresholds_updated", "merchant", session.MerchantID, map[string]any{
		"from": previous, "to": stored,
	})
	writeJSON(w, http.StatusOK, map[string]any{"thresholds": stored})
}
