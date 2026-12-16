package httpx

import (
	"context"
	"net/http"
	"time"
)





type healthResponse struct {
	Status   string            `json:"status"`
	Database string            `json:"database"`
	Workers  map[string]string `json:"workers"`
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Pool().Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{
		Status:   "ok",
		Database: "ok",
		Workers: map[string]string{
			"webhooks_last_tick":  formatTick(s.hooks.LastTick()),
			"alerts_last_tick":    formatTick(unixNanoTime(s.lastAlertTick.Load())),
			"retention_last_tick": formatTick(unixNanoTime(s.lastRetentionTick.Load())),
		},
	})
}

func unixNanoTime(ns int64) time.Time {
	if ns == 0 {
		return time.Time{}
	}
	return time.Unix(0, ns).UTC()
}

func formatTick(tick time.Time) string {
	if tick.IsZero() {
		return ""
	}
	return tick.UTC().Format(time.RFC3339)
}
