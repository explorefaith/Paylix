package httpx

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"swippay/server/internal/mailer"
	"swippay/server/internal/store"
)




func alertMail(alert store.Alert, publicURL string) (string, string) {
	dashboard := strings.TrimRight(publicURL, "/") + "/dashboard"
	switch alert.Kind {
	case store.AlertPaymentReview:
		order := ""
		if alert.OrderID != "" {
			order = " for order " + alert.OrderID
		}
		return "SwipPay alert: a payment is waiting for review",
			fmt.Sprintf("A %s payment of Tk %s%s was received and is waiting for your review.\n\n"+
				"TrxID: %s\n\nOpen the dashboard to approve or reject it:\n%s\n",
				alert.Provider, formatTaka(alert.AmountPaisa), order, alert.TrxID, dashboard)
	case store.AlertFraudEvent:
		identifier := ""
		if alert.Identifier != "" {
			identifier = "\nPayer: " + alert.Identifier
		}
		return "SwipPay alert: a fraud event needs review",
			fmt.Sprintf("A %s (%s severity) fraud event is open on your account%s.\n\n"+
				"Review it in Risk review:\n%s\n",
				strings.ReplaceAll(alert.FraudKind, "_", " "), alert.Severity, identifier, dashboard)
	case store.AlertDeviceOffline:
		return "SwipPay alert: your phone has not synced",
			fmt.Sprintf("The phone \"%s\" has not synced with SwipPay for more than 15 minutes while monitoring is expected. "+
				"New payment SMS may not be arriving.\n\nCheck the app, battery optimisation and the connection, then open the dashboard:\n%s\n",
				alert.DeviceName, dashboard)
	default:
		return "SwipPay alert", "Something needs your attention in SwipPay:\n" + dashboard + "\n"
	}
}




func formatTaka(paisa int64) string {
	if paisa < 0 {
		paisa = -paisa
	}
	return fmt.Sprintf("%d.%02d", paisa/100, paisa%100)
}


func (s *Server) sendAlertsFor(ctx context.Context, recipient store.AlertRecipient) {
	alerts, err := s.store.PendingAlerts(ctx, recipient.MerchantID)
	if err != nil {
		log.Printf("alert queue: %v", err)
		return
	}
	for _, alert := range alerts {
		subject, body := alertMail(alert, s.cfg.PublicURL)
		if err := s.mail.Send(ctx, recipient.Email, subject, body); err != nil {
			
			
			
			
			if !errors.Is(err, mailer.ErrNotConfigured) {
				log.Printf("send alert mail (%s): %v", alert.Kind, err)
			}
			continue
		}
		if err := s.store.MarkAlertSent(ctx, recipient.MerchantID, alert.Kind, alert.SubjectID); err != nil {
			log.Printf("record alert sent (%s): %v", alert.Kind, err)
		}
	}
}




func (s *Server) runAlerts(ctx context.Context) {
	run := func() {
		recipients, err := s.store.AlertRecipients(ctx)
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("alert recipients: %v", err)
			}
			return
		}
		for _, recipient := range recipients {
			if ctx.Err() != nil {
				return
			}
			s.sendAlertsFor(ctx, recipient)
		}
		s.lastAlertTick.Store(time.Now().UnixNano())
	}
	run()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}


func (s *Server) getAlertSettings(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	enabled, err := s.store.GetAlertSettings(r.Context(), session.MerchantID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"alert_emails": enabled})
}



func (s *Server) updateAlertSettings(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	if !s.allow(r.Context(), "alerts:"+session.MerchantID, 30, time.Hour) {
		writeError(w, http.StatusTooManyRequests, "too many alert setting changes, try again later")
		return
	}
	var input struct {
		Enabled *bool `json:"enabled"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if input.Enabled == nil {
		writeError(w, http.StatusBadRequest, "enabled is required")
		return
	}
	enabled, err := s.store.SetAlertSettings(r.Context(), session.MerchantID, *input.Enabled)
	if err != nil {
		s.internalError(w, err)
		return
	}
	s.auditAs(r, session, "merchant.alerts_updated", "merchant", session.MerchantID, map[string]any{
		"alert_emails": enabled,
	})
	writeJSON(w, http.StatusOK, map[string]any{"alert_emails": enabled})
}
