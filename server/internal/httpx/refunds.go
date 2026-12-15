package httpx

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/store"
)

// listRefunds handles GET /v1/transactions/{id}/refunds.
func (s *Server) listRefunds(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	if _, err := s.store.GetTransaction(r.Context(), session.MerchantID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "transaction not found")
			return
		}
		s.internalError(w, err)
		return
	}
	refunds, err := s.store.ListRefunds(r.Context(), session.MerchantID, id)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"refunds": refunds})
}

// createRefund handles POST /v1/transactions/{id}/refunds. It records that the
// merchant refunded a verified payment. It does not move money, and it does not
// change the transaction state.
func (s *Server) createRefund(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "refund:"+session.MerchantID, 60, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many refund records, try again later")
		return
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	var input struct {
		AmountPaisa int64  `json:"amount_paisa"`
		Reason      string `json:"reason"`
		Reference   string `json:"reference"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	reason := strings.TrimSpace(input.Reason)
	reference := strings.TrimSpace(input.Reference)
	if input.AmountPaisa <= 0 {
		writeError(w, http.StatusBadRequest, "amount_paisa must be more than zero")
		return
	}
	if len([]rune(reason)) < 2 || len([]rune(reason)) > 500 {
		writeError(w, http.StatusBadRequest, "reason must be between 2 and 500 characters")
		return
	}
	if len([]rune(reference)) < 2 || len([]rune(reference)) > 120 {
		writeError(w, http.StatusBadRequest, "a refund reference is required (2 to 120 characters)")
		return
	}
	actorID := session.MemberID
	if actorID == "" {
		actorID = session.MerchantID
	}
	refund, err := s.store.CreateRefund(r.Context(), session.MerchantID, id, store.RefundInput{
		AmountPaisa: input.AmountPaisa,
		Reason:      reason,
		Reference:   reference,
		ActorType:   "user",
		ActorID:     actorID,
	})
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, "transaction not found")
		case errors.Is(err, store.ErrRefundNotVerified):
			writeError(w, http.StatusBadRequest, "only a verified payment can be recorded as refunded")
		case errors.Is(err, store.ErrRefundExceedsAmount):
			writeError(w, http.StatusBadRequest, "the refund is more than the remaining refundable amount")
		default:
			s.internalError(w, err)
		}
		return
	}
	s.auditAs(r, session, "refund.recorded", "transaction", id, map[string]any{
		"refund_id": refund.ID, "amount_paisa": refund.AmountPaisa, "reference": refund.Reference,
	})
	writeJSON(w, http.StatusCreated, map[string]any{"refund": refund})
}
