package httpx

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/parser"
	"paylix/server/internal/store"
)

// Sender trust is configured from the Android app only. The website has no
// interface that can add, remove, trust or override a sender.

type senderInput struct {
	Provider string `json:"provider"`
	SenderID string `json:"sender_id"`
	Source   string `json:"source"`
	Note     string `json:"note"`
}

type setSendersInput struct {
	Senders []senderInput `json:"senders"`
	// Mode "add" adds or re-enables the listed senders. Mode "replace" also
	// disables every other sender that this device added.
	Mode string `json:"mode"`
}

// validateSenderInput checks one sender against the provider catalog. The
// provider is identified from the actual originating address: an address the
// catalog already knows under a different provider is refused.
func (s *Server) validateSenderInput(r *http.Request, address, provider string) (string, string, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	address = strings.TrimSpace(address)
	if !senderPattern.MatchString(address) {
		return "", "", errors.New("sender_id must be 3 to 32 letters, digits, spaces, plus or hyphen")
	}
	if !parser.IsSupported(provider) {
		return "", "", errors.New("provider is not supported")
	}
	enabled, err := s.store.ProviderEnabled(r.Context(), provider)
	if err != nil {
		return "", "", err
	}
	if !enabled {
		return "", "", errors.New("provider is not enabled")
	}
	known, err := s.store.ProvidersByAddress(r.Context(), address)
	if err != nil {
		return "", "", err
	}
	if len(known) > 0 && !contains(known, provider) {
		return "", "", errors.New("this sender address belongs to " + strings.Join(known, ", ") + ", not " + provider)
	}
	confidence := store.ProviderUnconfirmed
	if contains(known, provider) {
		confidence = store.ProviderFromCatalog
	}
	return confidence, address, nil
}

func (s *Server) deviceTrustedSenders(w http.ResponseWriter, r *http.Request) {
	device, _ := deviceFrom(r.Context())
	senders, err := s.store.ListTrustedSenders(r.Context(), device.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"trusted_senders": senders,
		// The previous key is kept so an app build that predates this endpoint
		// keeps working while it is upgraded.
		"allowed_senders": legacySenders(senders),
		"config_version":  device.ConfigVersion,
	})
}

func (s *Server) setDeviceTrustedSenders(w http.ResponseWriter, r *http.Request) {
	device, _ := deviceFrom(r.Context())
	if !s.allow(r.Context(), "trusted-senders:"+device.ID, 60, time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many configuration changes, try again later")
		return
	}
	var input setSendersInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(input.Senders) == 0 {
		writeError(w, http.StatusBadRequest, "senders must contain at least one sender")
		return
	}
	if len(input.Senders) > 50 {
		writeError(w, http.StatusBadRequest, "at most 50 senders can be set at once")
		return
	}
	mode := strings.ToLower(strings.TrimSpace(input.Mode))
	if mode == "" {
		mode = "add"
	}
	if mode != "add" && mode != "replace" {
		writeError(w, http.StatusBadRequest, "mode must be add or replace")
		return
	}
	// Validate every sender before writing any of them, so a bad entry cannot
	// leave a half applied configuration behind.
	type accepted struct {
		provider   string
		senderID   string
		confidence string
		source     string
		note       string
	}
	cleaned := make([]accepted, 0, len(input.Senders))
	for _, item := range input.Senders {
		confidence, address, err := s.validateSenderInput(r, item.SenderID, item.Provider)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		source := store.SenderSourceInbox
		if strings.EqualFold(strings.TrimSpace(item.Source), store.SenderSourceManual) {
			source = store.SenderSourceManual
		}
		cleaned = append(cleaned, accepted{
			provider:   strings.ToLower(strings.TrimSpace(item.Provider)),
			senderID:   address,
			confidence: confidence,
			source:     source,
			note:       strings.TrimSpace(item.Note),
		})
	}

	flagged := 0
	keep := make([]store.SenderKey, 0, len(cleaned))
	for _, item := range cleaned {
		sender, created, err := s.store.UpsertTrustedSender(r.Context(), device.MerchantID, store.TrustedSenderInput{
			Provider:           item.provider,
			SenderID:           item.senderID,
			Source:             item.source,
			ProviderConfidence: item.confidence,
			DeviceID:           &device.ID,
			Note:               item.note,
		})
		if err != nil {
			s.internalError(w, err)
			return
		}
		keep = append(keep, store.SenderKey{Provider: sender.Provider, SenderID: sender.SenderID})
		action := "trusted_sender.updated"
		if created {
			action = "trusted_sender.added"
		}
		s.audit(r, device.MerchantID, "device", device.ID, action, "trusted_sender", sender.ID, map[string]any{
			"provider": sender.Provider, "sender_id": sender.SenderID, "source": item.source,
			"provider_confidence": item.confidence,
		})
		if item.confidence == store.ProviderUnconfirmed {
			flagged++
		}
	}
	if mode == "replace" {
		disabled, err := s.store.DisableTrustedSendersNotIn(r.Context(), device.MerchantID, device.ID, keep)
		if err != nil {
			s.internalError(w, err)
			return
		}
		if disabled > 0 {
			s.audit(r, device.MerchantID, "device", device.ID, "trusted_sender.disabled_unlisted", "device", device.ID, map[string]any{
				"count": disabled,
			})
		}
	}
	version, err := s.store.BumpDeviceConfigVersion(r.Context(), device.ID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	senders, err := s.store.ListTrustedSenders(r.Context(), device.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"trusted_senders":   senders,
		"allowed_senders":   legacySenders(senders),
		"config_version":    version,
		"unconfirmed_count": flagged,
	})
}

func (s *Server) deleteDeviceTrustedSender(w http.ResponseWriter, r *http.Request) {
	device, _ := deviceFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "sender not found")
		return
	}
	senders, err := s.store.ListTrustedSenders(r.Context(), device.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	var removed store.TrustedSender
	found := false
	for _, sender := range senders {
		if sender.ID == id {
			removed = sender
			found = true
			break
		}
	}
	if !found {
		writeError(w, http.StatusNotFound, "sender not found")
		return
	}
	if err := s.store.DeleteTrustedSender(r.Context(), device.MerchantID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "sender not found")
			return
		}
		s.internalError(w, err)
		return
	}
	s.audit(r, device.MerchantID, "device", device.ID, "trusted_sender.removed", "trusted_sender", id, map[string]any{
		"provider": removed.Provider, "sender_id": removed.SenderID,
	})
	version, err := s.store.BumpDeviceConfigVersion(r.Context(), device.ID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": id, "config_version": version})
}

func (s *Server) setDeviceTrustedSenderStatus(w http.ResponseWriter, r *http.Request) {
	device, _ := deviceFrom(r.Context())
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		writeError(w, http.StatusNotFound, "sender not found")
		return
	}
	var input struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status != store.SenderStatusActive && status != store.SenderStatusDisabled {
		writeError(w, http.StatusBadRequest, "status must be active or disabled")
		return
	}
	sender, err := s.store.SetTrustedSenderStatus(r.Context(), device.MerchantID, id, status)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "sender not found")
			return
		}
		s.internalError(w, err)
		return
	}
	action := "trusted_sender.disabled"
	if status == store.SenderStatusActive {
		action = "trusted_sender.enabled"
	}
	s.audit(r, device.MerchantID, "device", device.ID, action, "trusted_sender", sender.ID, map[string]any{
		"provider": sender.Provider, "sender_id": sender.SenderID,
	})
	version, err := s.store.BumpDeviceConfigVersion(r.Context(), device.ID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"trusted_sender": sender, "config_version": version})
}

// trustedSenderHistory returns the configuration change history so the app can
// show what changed and when.
func (s *Server) trustedSenderHistory(w http.ResponseWriter, r *http.Request) {
	device, _ := deviceFrom(r.Context())
	entries, err := s.store.ListAudit(r.Context(), device.MerchantID, "trusted_sender", pathLimit(r))
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"history": entries})
}

// providerCatalog tells the app which providers exist and which addresses are
// known for them, so the app can label a sender from its real address.
func (s *Server) providerCatalog(w http.ResponseWriter, r *http.Request) {
	providers, err := s.store.ListProviders(r.Context())
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"providers": providers})
}

func (s *Server) deviceSummary(w http.ResponseWriter, r *http.Request) {
	device, _ := deviceFrom(r.Context())
	summary, err := s.store.DeviceSummaryFor(r.Context(), device.MerchantID, device.ID, 10)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "device is invalid or revoked")
			return
		}
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": summary, "server_time": time.Now().UTC()})
}

// legacySenders presents trusted senders in the older allowed_senders shape.
func legacySenders(senders []store.TrustedSender) []map[string]any {
	legacy := make([]map[string]any, 0, len(senders))
	for _, sender := range senders {
		legacy = append(legacy, map[string]any{
			"id":         sender.ID,
			"provider":   sender.Provider,
			"sender_id":  sender.SenderID,
			"created_at": sender.CreatedAt,
		})
	}
	return legacy
}

func (s *Server) audit(r *http.Request, merchantID, actorType, actorID, action, subjectType, subjectID string, detail map[string]any) {
	if err := s.store.RecordAudit(r.Context(), store.AuditInput{
		MerchantID:  merchantID,
		ActorType:   actorType,
		ActorID:     actorID,
		Action:      action,
		SubjectType: subjectType,
		SubjectID:   subjectID,
		Detail:      detail,
	}); err != nil {
		logAuditError(r, err)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), strings.TrimSpace(want)) {
			return true
		}
	}
	return false
}

// logAuditError records an audit write failure without failing the action the
// merchant just completed.
func logAuditError(r *http.Request, err error) {
	log.Printf("audit %s %s: %v", r.Method, r.URL.Path, err)
}
