package httpx

import "net/http"

func (s *Server) listTransactions(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	transactions, err := s.store.ListTransactions(r.Context(), session.MerchantID, pathLimit(r))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"transactions": transactions})
}
