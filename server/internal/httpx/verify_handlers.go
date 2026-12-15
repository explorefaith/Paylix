package httpx

import (
	"errors"
	"log"
	"net/http"
	"time"

	"paylix/server/internal/store"
	"paylix/server/internal/verify"
)

func (s *Server) verifyPayment(w http.ResponseWriter, r *http.Request) {
	key, _ := apiKeyFrom(r.Context())
	if !s.allow(r.Context(), "verify:"+key.MerchantID, 120, time.Minute) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too many verification attempts, try again later")
		return
	}
	var input verify.Request
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	response, err := s.verify.Verify(r.Context(), key.MerchantID, input)
	if err != nil {
		var requestError verify.RequestError
		if errors.As(err, &requestError) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		s.internalError(w, err)
		return
	}
	// A webhook is queued only for a payment the server actually verified.
	if response.Result == store.ResultVerified {
		payload := map[string]any{
			"event":      "verification.verified",
			"created_at": time.Now().UTC(),
			"data":       response,
		}
		if err := s.hooks.Enqueue(r.Context(), key.MerchantID, "verification.verified", payload); err != nil {
			log.Printf("queue webhook: %v", err)
		}
	}
	writeJSON(w, http.StatusOK, response)
}
