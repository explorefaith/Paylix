package httpx

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"swippay/server/internal/store"
)





func (s *Server) reviewTransaction(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	if !s.allow(r.Context(), "transaction-review:"+session.MerchantID, 60, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many review actions, try again later")
		return
	}
	var input struct {
		Decision              string `json:"decision"`
		Note                  string `json:"note"`
		VerificationReference string `json:"verification_reference"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	decision := strings.ToLower(strings.TrimSpace(input.Decision))
	note := strings.TrimSpace(input.Note)
	verificationRef := strings.TrimSpace(input.VerificationReference)
	switch decision {
	case "start_review", "approve", "reject", "note":
	default:
		writeError(w, http.StatusBadRequest, "decision must be start_review, approve, reject or note")
		return
	}
	noteLen := len([]rune(note))
	if noteLen > 500 {
		writeError(w, http.StatusBadRequest, "note must be 500 characters or fewer")
		return
	}
	if len([]rune(verificationRef)) > 120 {
		writeError(w, http.StatusBadRequest, "verification_reference must be 120 characters or fewer")
		return
	}
	switch decision {
	case "approve":
		if noteLen < 2 {
			writeError(w, http.StatusBadRequest, "approving a review needs a reason (2 to 500 characters)")
			return
		}
		if len([]rune(verificationRef)) < 4 {
			writeError(w, http.StatusBadRequest, "approving a review needs an independent verification reference (4 to 120 characters)")
			return
		}
	case "reject":
		if noteLen < 2 {
			writeError(w, http.StatusBadRequest, "rejecting a transaction needs an explanation (2 to 500 characters)")
			return
		}
	case "note":
		if noteLen < 2 {
			writeError(w, http.StatusBadRequest, "a note needs 2 to 500 characters")
			return
		}
	case "start_review":
		if noteLen > 0 && noteLen < 2 {
			writeError(w, http.StatusBadRequest, "a review note must be at least 2 characters")
			return
		}
	}
	actorID := session.MemberID
	if actorID == "" {
		actorID = session.MerchantID
	}
	transaction, err := s.store.ReviewTransaction(r.Context(), session.MerchantID, id, store.TransactionReviewInput{
		Decision:              decision,
		Note:                  note,
		VerificationReference: verificationRef,
		Actor:                 actorID,
		ActorEmail:            session.Email,
	})
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, "transaction not found")
		case errors.Is(err, store.ErrInvalidTransition):
			writeError(w, http.StatusConflict, "the transaction cannot be moved with that action from its current state")
		case errors.Is(err, store.ErrDuplicateCannotApprove):
			writeError(w, http.StatusConflict, "a transaction flagged as a duplicate cannot be approved")
		default:
			s.internalError(w, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"transaction": transaction})
}
