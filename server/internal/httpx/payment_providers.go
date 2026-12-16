package httpx

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"swippay/server/internal/parser"
	"swippay/server/internal/store"
)

type providerInput struct {
	Provider    string         `json:"provider"`
	DisplayName string         `json:"display_name"`
	Enabled     *bool          `json:"enabled"`
	Config      map[string]any `json:"config"`
}

type trustedSenderInput struct {
	SenderID string `json:"sender_id"`
	Note     string `json:"note"`
	Status   string `json:"status"`
}

type providerTestInput struct {
	SampleMessage string `json:"sample_message"`
	ReceivedAt    string `json:"received_at"`
}

func (s *Server) listPaymentProviders(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	configured, err := s.store.ListMerchantProviders(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	catalog, err := s.store.ListProviders(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	configuredSet := map[string]bool{}
	for _, item := range configured {
		configuredSet[item.Provider] = true
	}
	available := []store.ProviderInfo{}
	for _, item := range catalog {
		if !configuredSet[item.Provider] {
			available = append(available, item)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"providers": configured,
		"available": available,
		"catalog":   catalog,
	})
}

func (s *Server) addPaymentProvider(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	var input providerInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	provider := strings.ToLower(strings.TrimSpace(input.Provider))
	if provider == "" || !parser.IsSupported(provider) {
		writeError(w, http.StatusBadRequest, "provider is not supported")
		return
	}
	if _, err := s.store.GetProvider(r.Context(), provider); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusBadRequest, "provider is not known")
		} else {
			s.internalError(w, err)
		}
		return
	}
	item, created, err := s.store.AddMerchantProvider(r.Context(), session.MerchantID, provider, strings.TrimSpace(input.DisplayName))
	if err != nil {
		s.internalError(w, err)
		return
	}
	if created {
		s.audit(r, session.MerchantID, "user", session.ID, "provider.added", "provider", provider, map[string]any{
			"display_name": item.DisplayName,
		})
	}
	if input.Enabled != nil && *input.Enabled != item.Enabled {
		if err := s.store.SetMerchantProviderEnabled(r.Context(), session.MerchantID, provider, *input.Enabled); err != nil {
			s.internalError(w, err)
			return
		}
		item.Enabled = *input.Enabled
		s.audit(r, session.MerchantID, "user", session.ID, "provider.status_changed", "provider", provider, map[string]any{
			"enabled": *input.Enabled,
		})
	}
	fresh, err := s.store.GetMerchantProvider(r.Context(), session.MerchantID, provider)
	if err == nil {
		item = fresh
	}
	writeJSON(w, http.StatusCreated, map[string]any{"provider": item, "created": created})
}

func (s *Server) getPaymentProvider(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	item, err := s.store.GetMerchantProvider(r.Context(), session.MerchantID, provider)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "provider is not configured")
		} else {
			s.internalError(w, err)
		}
		return
	}
	catalog, _ := s.store.GetProvider(r.Context(), provider)
	senders, _ := s.store.ListTrustedSendersByProvider(r.Context(), session.MerchantID, provider)
	transactions, _, _ := s.store.ListTransactionsPage(r.Context(), session.MerchantID, "", provider, store.ListQuery{Page: 1, Limit: 10, Sort: "newest"})
	writeJSON(w, http.StatusOK, map[string]any{
		"provider":     item,
		"catalog":      catalog,
		"senders":      senders,
		"transactions": transactions,
	})
}

func (s *Server) updatePaymentProvider(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	item, err := s.store.GetMerchantProvider(r.Context(), session.MerchantID, provider)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "provider is not configured")
		} else {
			s.internalError(w, err)
		}
		return
	}
	var input providerInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if input.DisplayName != "" {
		if err := s.store.UpdateMerchantProvider(r.Context(), session.MerchantID, provider, strings.TrimSpace(input.DisplayName), input.Config); err != nil {
			s.internalError(w, err)
			return
		}
	} else if input.Config != nil {
		if err := s.store.UpdateMerchantProvider(r.Context(), session.MerchantID, provider, "", input.Config); err != nil {
			s.internalError(w, err)
			return
		}
	}
	if input.Enabled != nil && *input.Enabled != item.Enabled {
		if err := s.store.SetMerchantProviderEnabled(r.Context(), session.MerchantID, provider, *input.Enabled); err != nil {
			s.internalError(w, err)
			return
		}
		s.audit(r, session.MerchantID, "user", session.ID, "provider.status_changed", "provider", provider, map[string]any{
			"previous": item.Enabled,
			"enabled":  *input.Enabled,
		})
	}
	if input.DisplayName != "" {
		s.audit(r, session.MerchantID, "user", session.ID, "provider.updated", "provider", provider, map[string]any{
			"display_name": input.DisplayName,
		})
	}
	fresh, err := s.store.GetMerchantProvider(r.Context(), session.MerchantID, provider)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"provider": fresh})
}

func (s *Server) testPaymentProvider(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	_, err := s.store.GetMerchantProvider(r.Context(), session.MerchantID, provider)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "provider is not configured")
		} else {
			s.internalError(w, err)
		}
		return
	}
	var input providerTestInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	catalog, err := s.store.GetProvider(r.Context(), provider)
	if err != nil {
		s.internalError(w, err)
		return
	}
	senders, err := s.store.ListTrustedSendersByProvider(r.Context(), session.MerchantID, provider)
	if err != nil {
		s.internalError(w, err)
		return
	}
	activeSenders := 0
	for _, sender := range senders {
		if sender.Status == "active" {
			activeSenders++
		}
	}

	status := "success"
	warnings := []string{}
	failures := []string{}
	if activeSenders == 0 {
		status = "failure"
		failures = append(failures, "No active trusted sender is configured for this provider.")
	}
	if !catalog.Confirmed {
		if status == "success" {
			status = "warning"
		}
		warnings = append(warnings, "The provider parser is not yet confirmed against real payment messages.")
	}

	parsed := map[string]any{}
	sample := strings.TrimSpace(input.SampleMessage)
	if sample != "" {
		receivedAt := time.Now().UTC()
		if input.ReceivedAt != "" {
			if parsedTime, err := time.Parse(time.RFC3339, input.ReceivedAt); err == nil {
				receivedAt = parsedTime.UTC()
			}
		}
		extracted, parseErr := parser.Parse(provider, sample, receivedAt)
		if parseErr != nil {
			status = "failure"
			failures = append(failures, "Sample message could not be parsed: "+parseErr.Error())
		} else {
			if err := parser.ValidateAmount(extracted.AmountPaisa, catalog.MinAmountPaisa, catalog.MaxAmountPaisa); err != nil {
				status = "failure"
				failures = append(failures, "Parsed amount is outside the configured range.")
			}
			parsed = map[string]any{
				"amount_paisa":     extracted.AmountPaisa,
				"trx_id":           extracted.TrxID,
				"sender_number":    extracted.SenderNumber,
				"reference":        extracted.Reference,
				"occurred_at":      extracted.OccurredAt,
				"timestamp_source": extracted.TimestampSource,
			}
		}
	}

	detail := map[string]any{
		"trusted_senders": activeSenders,
		"warnings":        warnings,
		"failures":        failures,
		"parsed":          parsed,
		"sample_tested":   sample != "",
	}
	if err := s.store.RecordMerchantProviderTest(r.Context(), session.MerchantID, provider, status, detail); err != nil {
		s.internalError(w, err)
		return
	}
	s.audit(r, session.MerchantID, "user", session.ID, "provider.tested", "provider", provider, map[string]any{
		"status": status,
	})
	fresh, _ := s.store.GetMerchantProvider(r.Context(), session.MerchantID, provider)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":          status,
		"provider":        fresh,
		"catalog":         catalog,
		"trusted_senders": activeSenders,
		"warnings":        warnings,
		"failures":        failures,
		"parsed":          parsed,
	})
}

func (s *Server) listProviderSenders(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	if _, err := s.store.GetMerchantProvider(r.Context(), session.MerchantID, provider); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "provider is not configured")
		} else {
			s.internalError(w, err)
		}
		return
	}
	senders, err := s.store.ListTrustedSendersByProvider(r.Context(), session.MerchantID, provider)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"trusted_senders": senders})
}

func (s *Server) addProviderSender(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	if _, err := s.store.GetMerchantProvider(r.Context(), session.MerchantID, provider); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "provider is not configured")
		} else {
			s.internalError(w, err)
		}
		return
	}
	var input trustedSenderInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	address := strings.TrimSpace(input.SenderID)
	if !senderPattern.MatchString(address) {
		writeError(w, http.StatusBadRequest, "sender_id must be 3 to 32 letters, digits, spaces, plus or hyphen")
		return
	}
	catalog, err := s.store.GetProvider(r.Context(), provider)
	if err != nil {
		s.internalError(w, err)
		return
	}
	confidence := store.ProviderUnconfirmed
	for _, known := range catalog.SenderAddresses {
		if strings.EqualFold(strings.TrimSpace(known), address) {
			confidence = store.ProviderFromCatalog
			break
		}
	}
	sender, created, err := s.store.UpsertTrustedSender(r.Context(), session.MerchantID, store.TrustedSenderInput{
		Provider:           provider,
		SenderID:           address,
		Source:             store.SenderSourceAdmin,
		ProviderConfidence: confidence,
		Note:               strings.TrimSpace(input.Note),
	})
	if err != nil {
		s.internalError(w, err)
		return
	}
	action := "trusted_sender.updated"
	if created {
		action = "trusted_sender.added"
	}
	s.audit(r, session.MerchantID, "user", session.ID, action, "trusted_sender", sender.ID, map[string]any{
		"provider":            provider,
		"sender_id":           sender.SenderID,
		"provider_confidence": confidence,
	})
	writeJSON(w, http.StatusCreated, map[string]any{"trusted_sender": sender, "created": created})
}

func (s *Server) updateProviderSender(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "sender not found")
		return
	}
	if _, err := s.store.GetMerchantProvider(r.Context(), session.MerchantID, provider); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "provider is not configured")
		} else {
			s.internalError(w, err)
		}
		return
	}
	var input trustedSenderInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sender, err := s.store.GetTrustedSender(r.Context(), session.MerchantID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "sender not found")
		} else {
			s.internalError(w, err)
		}
		return
	}
	if sender.Provider != provider {
		writeError(w, http.StatusNotFound, "sender not found")
		return
	}
	newSenderID := sender.SenderID
	if strings.TrimSpace(input.SenderID) != "" {
		newSenderID = strings.TrimSpace(input.SenderID)
		if !senderPattern.MatchString(newSenderID) {
			writeError(w, http.StatusBadRequest, "sender_id must be 3 to 32 letters, digits, spaces, plus or hyphen")
			return
		}
	}
	note := sender.Note
	if input.Note != "" {
		note = strings.TrimSpace(input.Note)
	}
	updated, err := s.store.UpdateTrustedSender(r.Context(), session.MerchantID, id, newSenderID, note)
	if err != nil {
		s.internalError(w, err)
		return
	}
	s.audit(r, session.MerchantID, "user", session.ID, "trusted_sender.updated", "trusted_sender", id, map[string]any{
		"provider":  provider,
		"sender_id": updated.SenderID,
	})
	writeJSON(w, http.StatusOK, map[string]any{"trusted_sender": updated})
}

func (s *Server) setProviderSenderStatus(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "sender not found")
		return
	}
	var input trustedSenderInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status != store.SenderStatusActive && status != store.SenderStatusDisabled {
		writeError(w, http.StatusBadRequest, "status must be active or disabled")
		return
	}
	sender, err := s.store.GetTrustedSender(r.Context(), session.MerchantID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "sender not found")
		} else {
			s.internalError(w, err)
		}
		return
	}
	if sender.Provider != provider {
		writeError(w, http.StatusNotFound, "sender not found")
		return
	}
	updated, err := s.store.SetTrustedSenderStatus(r.Context(), session.MerchantID, id, status)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "sender not found")
		} else {
			s.internalError(w, err)
		}
		return
	}
	action := "trusted_sender.disabled"
	if status == store.SenderStatusActive {
		action = "trusted_sender.enabled"
	}
	s.audit(r, session.MerchantID, "user", session.ID, action, "trusted_sender", id, map[string]any{
		"provider":  provider,
		"sender_id": updated.SenderID,
	})
	writeJSON(w, http.StatusOK, map[string]any{"trusted_sender": updated})
}

func (s *Server) deleteProviderSender(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "sender not found")
		return
	}
	sender, err := s.store.GetTrustedSender(r.Context(), session.MerchantID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "sender not found")
		} else {
			s.internalError(w, err)
		}
		return
	}
	if sender.Provider != provider {
		writeError(w, http.StatusNotFound, "sender not found")
		return
	}
	if err := s.store.DeleteTrustedSender(r.Context(), session.MerchantID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "sender not found")
		} else {
			s.internalError(w, err)
		}
		return
	}
	s.audit(r, session.MerchantID, "user", session.ID, "trusted_sender.removed", "trusted_sender", id, map[string]any{
		"provider":  provider,
		"sender_id": sender.SenderID,
	})
	writeJSON(w, http.StatusOK, map[string]any{"removed": id})
}

func (s *Server) listProviderActivity(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	entries, err := s.store.ListProviderActivity(r.Context(), session.MerchantID, provider, pathLimit(r))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"activity": entries})
}
