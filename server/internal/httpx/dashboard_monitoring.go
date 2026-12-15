package httpx

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/store"
	"paylix/server/internal/verify"
)

// The monitoring dashboard, transaction detail, order review, fraud review and
// audit endpoints. Every number returned here is a query over the merchant's own
// rows; nothing is hardcoded.

func (s *Server) dashboardSummary(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	summary, err := s.store.DashboardSummary(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": summary})
}

// listTransactions returns transactions with optional state and provider
// filters. Empty filters mean no filter.
func (s *Server) listTransactionsFiltered(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	state := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("state")))
	provider := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("provider")))
	if state != "" && !validState(state) {
		writeError(w, http.StatusBadRequest, "state is not a known transaction state")
		return
	}
	if provider != "" && !validProvider(provider) {
		writeError(w, http.StatusBadRequest, "provider is not known")
		return
	}
	query, problem := parseListQuery(r)
	if problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}
	transactions, meta, err := s.store.ListTransactionsPage(r.Context(), session.MerchantID, state, provider, query)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"transactions": transactions, "pagination": meta})
}

// transactionDetail returns one transaction with the evidence, orders and fraud
// events around it, so a merchant can follow the whole validation history.
func (s *Server) transactionDetail(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	transaction, err := s.store.GetTransaction(r.Context(), session.MerchantID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "transaction not found")
			return
		}
		s.internalError(w, err)
		return
	}
	evidence, err := s.store.ListEvidenceForTransaction(r.Context(), session.MerchantID, id)
	if err != nil {
		s.internalError(w, err)
		return
	}
	orders, err := s.store.OrdersByTransaction(r.Context(), session.MerchantID, id)
	if err != nil {
		s.internalError(w, err)
		return
	}
	events, err := s.store.ListFraudEvents(r.Context(), session.MerchantID, "", "", 200)
	if err != nil {
		s.internalError(w, err)
		return
	}
	related := make([]store.FraudEvent, 0, 4)
	for _, event := range events {
		if event.TransactionID != nil && *event.TransactionID == id {
			related = append(related, event)
		}
	}
	refunds, err := s.store.ListRefunds(r.Context(), session.MerchantID, id)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"transaction":  transaction,
		"evidence":     evidence,
		"orders":       orders,
		"fraud_events": related,
		"refunds":      refunds,
	})
}

// listOrders returns order intents, optionally filtered by state.
func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	state := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("state")))
	if state != "" && !validState(state) {
		writeError(w, http.StatusBadRequest, "state is not a known order state")
		return
	}
	query, problem := parseListQuery(r)
	if problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}
	orders, meta, err := s.store.ListOrdersPage(r.Context(), session.MerchantID, state, query)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": orders, "pagination": meta})
}

// reviewOrder is the only path from a review state to a verified payment. An
// approval must carry an independent verification reference.
func (s *Server) reviewOrder(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	orderID := strings.TrimSpace(r.PathValue("id"))
	if orderID == "" || len(orderID) > 64 {
		writeError(w, http.StatusNotFound, "order not found")
		return
	}
	if !s.allow(r.Context(), "order-review:"+session.MerchantID, 60, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many reviews, try again later")
		return
	}
	var input struct {
		Decision        string `json:"decision"`
		Note            string `json:"note"`
		VerificationRef string `json:"verification_reference"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	order, err := s.verify.ReviewOrder(r.Context(), session.MerchantID, orderID,
		input.Decision, input.Note, input.VerificationRef, session.ID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "order not found")
			return
		}
		var requestError verify.RequestError
		if errors.As(err, &requestError) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": order})
}

// listFraudEvents returns the recorded suspicious events, newest first.
func (s *Server) listFraudEvents(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	kind := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("kind")))
	state := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("state")))
	if state != "" && state != "open" && state != "resolved" && state != "dismissed" {
		writeError(w, http.StatusBadRequest, "state must be open, resolved or dismissed")
		return
	}
	events, err := s.store.ListFraudEvents(r.Context(), session.MerchantID, kind, state, pathLimit(r))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"fraud_events": events})
}

// listEvidence returns the SMS evidence behind the monitoring decisions. The
// message text is never included: only what was claimed and what was decided.
func (s *Server) listEvidence(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	state := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("state")))
	parseStatus := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("parse_status")))
	if parseStatus != "" && parseStatus != "parsed" && parseStatus != "unparsed" && parseStatus != "rejected" {
		writeError(w, http.StatusBadRequest, "parse_status must be parsed, unparsed or rejected")
		return
	}
	if state != "" && !validState(state) {
		writeError(w, http.StatusBadRequest, "state is not a known state")
		return
	}
	// The originating address, so one sender's own history can be read. A real
	// address is short; anything longer is not one.
	sender := strings.TrimSpace(r.URL.Query().Get("sender"))
	if len(sender) > 100 {
		writeError(w, http.StatusBadRequest, "sender is not a valid address")
		return
	}
	items, err := s.store.ListEvidence(r.Context(), session.MerchantID, state, parseStatus, sender, pathLimit(r))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"evidence": items})
}

func (s *Server) listRestrictedIdentifiers(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	includeLifted := r.URL.Query().Get("include_lifted") == "true"
	items, err := s.store.ListRestrictedIdentifiers(r.Context(), session.MerchantID, includeLifted, pathLimit(r))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"restricted_identifiers": items})
}

// liftRestriction lets a merchant clear a restriction after a review. The actor
// and the note are recorded.
func (s *Server) liftRestriction(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "restricted identifier not found")
		return
	}
	var input struct {
		Note string `json:"note"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	identifier, err := s.store.LiftRestriction(r.Context(), session.MerchantID, id, session.ID, strings.TrimSpace(input.Note))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "restricted identifier not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.audit(r, session.MerchantID, "user", session.ID, "restricted_identifier.lifted", "restricted_identifier", id, map[string]any{
		"note": strings.TrimSpace(input.Note), "masked": identifier.ValueMasked,
	})
	writeJSON(w, http.StatusOK, map[string]any{"restricted_identifier": identifier})
}

// resolveFraudEvent closes an event after the merchant has looked at it.
func (s *Server) resolveFraudEvent(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}
	var input struct {
		State string `json:"state"`
		Note  string `json:"note"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	state := strings.ToLower(strings.TrimSpace(input.State))
	if state != "resolved" && state != "dismissed" {
		writeError(w, http.StatusBadRequest, "state must be resolved or dismissed")
		return
	}
	event, err := s.store.ResolveFraudEvent(r.Context(), session.MerchantID, id, state, strings.TrimSpace(input.Note), session.ID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "event not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.audit(r, session.MerchantID, "user", session.ID, "fraud_event."+state, "fraud_event", id, map[string]any{
		"note": strings.TrimSpace(input.Note), "kind": event.Kind,
	})
	writeJSON(w, http.StatusOK, map[string]any{"fraud_event": event})
}

// listAuditLogs returns the configuration and review history.
func (s *Server) listAuditLogs(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	subjectType := strings.TrimSpace(r.URL.Query().Get("subject_type"))
	entries, err := s.store.ListAudit(r.Context(), session.MerchantID, subjectType, pathLimit(r))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"audit_logs": entries})
}

// listProvidersWeb exposes the provider catalog to the dashboard as read only
// configuration.
func (s *Server) listProvidersWeb(w http.ResponseWriter, r *http.Request) {
	providers, err := s.store.ListProviders(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"providers": providers})
}

func validState(state string) bool {
	switch state {
	case store.StatePending, store.StateSMSReceived, store.StateSenderRejected, store.StateValidationPending,
		store.StateProvisionalMatch, store.StateVerified, store.StateUnderReview, store.StateRejected,
		store.StateFraudSuspected:
		return true
	default:
		return false
	}
}

func validProvider(provider string) bool {
	switch provider {
	case "bkash", "nagad", "rocket":
		return true
	default:
		return false
	}
}
