package httpx

import "net/http"

func (s *Server) deviceSenders(w http.ResponseWriter, r *http.Request) {
	device, _ := deviceFrom(r.Context())
	senders, err := s.store.ListAllowedSenders(r.Context(), device.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"allowed_senders": senders})
}
