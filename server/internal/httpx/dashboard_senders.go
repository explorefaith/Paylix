package httpx

import (
	"net/http"
	"regexp"
)

var senderPattern = regexp.MustCompile(`^[A-Za-z0-9+][A-Za-z0-9+ -]{2,31}$`)

// senderConfigurationManagedByApp is the one answer every website write to the
// sender list receives.
const senderConfigurationManagedByApp = "Sender configuration is managed from the SwipPay Android app. " +
	"Open the app, choose SMS Configuration and set the trusted senders there."

// listSenders is read only. The website may show which senders are trusted, but
// it cannot change them.
func (s *Server) listSenders(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	senders, err := s.store.ListTrustedSenders(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"trusted_senders": senders,
		// Kept while older clients are still in the field.
		"allowed_senders": legacySenders(senders),
		"managed_by":      "android_app",
	})
}

// addSender refuses: the sender list is set from the Android app only.
func (s *Server) addSender(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	s.audit(r, session.MerchantID, "user", session.ID, "trusted_sender.web_write_refused", "trusted_sender", "", map[string]any{
		"method": r.Method,
	})
	writeError(w, http.StatusForbidden, senderConfigurationManagedByApp)
}

// deleteSender refuses for the same reason.
func (s *Server) deleteSender(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	s.audit(r, session.MerchantID, "user", session.ID, "trusted_sender.web_write_refused", "trusted_sender", r.PathValue("id"), map[string]any{
		"method": r.Method,
	})
	writeError(w, http.StatusForbidden, senderConfigurationManagedByApp)
}
