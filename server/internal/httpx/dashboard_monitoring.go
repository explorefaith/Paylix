package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"swippay/server/internal/fraud"
	"swippay/server/internal/store"
	"swippay/server/internal/verify"
)





func (s *Server) dashboardSummary(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	summary, err := s.store.DashboardSummary(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": summary})
}



func (s *Server) listTransactionsFiltered(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	state := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("state")))
	provider := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("provider")))
	if state != "" && state != "DUPLICATE" && state != "RECEIVED" && !validState(state) {
		writeError(w, http.StatusBadRequest, "state is not a known transaction state")
		return
	}
	if provider != "" {
		if _, err := s.store.GetProvider(r.Context(), provider); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusBadRequest, "provider is not known")
			} else {
				s.internalError(w, err)
			}
			return
		}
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
	
	for i := range evidence {
		if evidence[i].PayerNumber != "" {
			evidence[i].PayerNumber = fraud.MaskNumber(evidence[i].PayerNumber)
		}
	}
	orders, err := s.store.OrdersByTransaction(r.Context(), session.MerchantID, id)
	if err != nil {
		s.internalError(w, err)
		return
	}
	events, err := s.store.ListFraudEventsForTransaction(r.Context(), session.MerchantID, id, 200)
	if err != nil {
		s.internalError(w, err)
		return
	}
	refunds, err := s.store.ListRefunds(r.Context(), session.MerchantID, id)
	if err != nil {
		s.internalError(w, err)
		return
	}
	auditEntries, err := s.store.ListAuditForSubject(r.Context(), session.MerchantID, "transaction", id, 200)
	if err != nil {
		s.internalError(w, err)
		return
	}
	originalMessage := s.maskedOriginalMessage(r, session.MerchantID, evidence)
	activity := buildTransactionActivity(transaction, evidence, events, auditEntries)
	writeJSON(w, http.StatusOK, map[string]any{
		"transaction":      transaction,
		"evidence":         evidence,
		"orders":           orders,
		"fraud_events":     events,
		"refunds":          refunds,
		"audit_entries":    auditEntries,
		"activity":         activity,
		"original_message": originalMessage,
	})
}




func (s *Server) maskedOriginalMessage(r *http.Request, merchantID string, evidence []store.Evidence) *string {
	for _, item := range evidence {
		if item.MessageID == nil || *item.MessageID == "" {
			continue
		}
		raw, _, _, err := s.store.GetMessageRaw(r.Context(), merchantID, *item.MessageID)
		if err != nil {
			continue
		}
		plain, err := s.encryptor.Decrypt(raw, []byte("message:"+merchantID))
		if err != nil {
			continue
		}
		masked := maskSensitiveMessage(string(plain))
		return &masked
	}
	return nil
}

var (
	messageLongDigits = regexp.MustCompile(`\d{11,}`)
	messageEmail      = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
)

func maskSensitiveMessage(message string) string {
	masked := messageLongDigits.ReplaceAllStringFunc(message, func(value string) string {
		if len(value) <= 4 {
			return "****"
		}
		return value[:4] + strings.Repeat("*", len(value)-6) + value[len(value)-2:]
	})
	return messageEmail.ReplaceAllString(masked, "[email hidden]")
}

type transactionActivity struct {
	Kind   string    `json:"kind"`
	Title  string    `json:"title"`
	Detail string    `json:"detail,omitempty"`
	Actor  string    `json:"actor"`
	At     time.Time `json:"at"`
}



func buildTransactionActivity(transaction store.Transaction, evidence []store.Evidence, events []store.FraudEvent, audits []store.AuditEntry) []transactionActivity {
	activity := make([]transactionActivity, 0, len(evidence)+len(events)+len(audits)+3)

	receivedAt := transaction.CreatedAt
	actor := "Connected device"
	if len(evidence) > 0 {
		if evidence[0].ReceivedAt.Before(receivedAt) {
			receivedAt = evidence[0].ReceivedAt
		}
		if evidence[0].DeviceName != "" {
			actor = evidence[0].DeviceName
		}
	}
	provider := strings.ToUpper(transaction.Provider[:1]) + transaction.Provider[1:]
	activity = append(activity, transactionActivity{
		Kind: "received", Title: "Payment message received", Actor: actor, At: receivedAt,
		Detail: provider + " message from " + transaction.Provider,
	})

	for _, item := range evidence {
		detail := "Parsed by the " + provider + " parser"
		if item.ParseStatus != "parsed" {
			detail = "Message could not be read as a complete payment"
			if item.RejectionReason != "" {
				detail += ": " + item.RejectionReason
			}
		}
		activity = append(activity, transactionActivity{
			Kind: "parsed", Title: "Message parsed", Detail: detail,
			Actor: "SwipPay ingestion", At: item.CreatedAt,
		})
	}

	activity = append(activity, transactionActivity{
		Kind: "evaluated", Title: "Risk evaluated",
		Detail: fmt.Sprintf("%s risk · %d%% · rule %s", transaction.RiskLevel, transaction.RiskScore, transaction.RiskRuleVersion),
		Actor:  "SwipPay risk engine", At: transaction.CreatedAt,
	})
	for _, event := range events {
		reason := transactionEventReason(event)
		activity = append(activity, transactionActivity{
			Kind: "risk_event", Title: "Risk event recorded", Detail: reason,
			Actor: "SwipPay risk engine", At: event.CreatedAt,
		})
	}

	for _, entry := range audits {
		title := "Review updated"
		kind := "reviewed"
		switch entry.Action {
		case "transaction.review.started":
			title = "Review started"
			kind = "review_started"
		case "transaction.review.approved":
			title = "Payment approved"
			kind = "verified"
		case "transaction.review.rejected":
			title = "Payment rejected"
			kind = "rejected"
		case "transaction.note_added":
			title = "Internal note added"
			kind = "note"
		}
		actorLabel := entry.ActorID
		if actorLabel == "" {
			actorLabel = "Authorized user"
		}
		detail := ""
		if entry.Detail != nil {
			if email, ok := entry.Detail["actor_email"].(string); ok && email != "" {
				actorLabel = email
			}
			reason, _ := entry.Detail["reason"].(string)
			previous, _ := entry.Detail["previous_state"].(string)
			next, _ := entry.Detail["new_state"].(string)
			if previous != "" || next != "" {
				detail = strings.TrimSpace(previous + " → " + next)
			}
			if reason != "" {
				if detail != "" {
					detail += " · "
				}
				detail += reason
			}
		}
		activity = append(activity, transactionActivity{
			Kind: kind, Title: title, Detail: detail, Actor: actorLabel, At: entry.CreatedAt,
		})
	}
	if transaction.ReviewedAt != nil && !hasReviewAudit(audits) {
		actorLabel := transaction.VerifiedBy
		if actorLabel == "" {
			actorLabel = "Authorized user"
		}
		activity = append(activity, transactionActivity{
			Kind: "reviewed", Title: "Verification recorded", Detail: transactionStatusText(transaction),
			Actor: actorLabel, At: *transaction.ReviewedAt,
		})
	}
	sort.SliceStable(activity, func(i, j int) bool { return activity[i].At.Before(activity[j].At) })
	return activity
}

func transactionEventReason(event store.FraudEvent) string {
	if len(event.Detail) == 0 {
		return event.Kind
	}
	var detail map[string]any
	if err := json.Unmarshal(event.Detail, &detail); err == nil {
		if reason, ok := detail["reason"].(string); ok && reason != "" {
			return reason
		}
	}
	return event.Kind
}

func hasReviewAudit(entries []store.AuditEntry) bool {
	for _, entry := range entries {
		if strings.HasPrefix(entry.Action, "transaction.review.") {
			return true
		}
	}
	return false
}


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
	if query.Sort != "" && query.Sort != "newest" && query.Sort != "oldest" {
		writeError(w, http.StatusBadRequest, "sort must be newest or oldest")
		return
	}
	orders, meta, err := s.store.ListOrdersPage(r.Context(), session.MerchantID, state, query)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": orders, "pagination": meta})
}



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
