package httpx

import (
	"context"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"paylix/server/internal/config"
	"paylix/server/internal/crypto"
	"paylix/server/internal/device"
	"paylix/server/internal/mailer"
	"paylix/server/internal/message"
	"paylix/server/internal/store"
	"paylix/server/internal/verify"
	"paylix/server/internal/webhook"
)

type Server struct {
	cfg       config.Config
	store     *store.Store
	encryptor *crypto.Encryptor
	devices   *device.Service
	messages  *message.Service
	verify    *verify.Service
	hooks     *webhook.Service
	mail      mailer.Sender
	limiter   *rateLimiter
	handler   http.Handler
	dummyHash string
	// Worker ticks, read by /health. A zero value means "not yet run".
	lastAlertTick     atomic.Int64
	lastRetentionTick atomic.Int64
}

func New(cfg config.Config, st *store.Store, encryptor *crypto.Encryptor) (*Server, error) {
	dummyHash, err := crypto.HashPassword("paylix dummy password for timing")
	if err != nil {
		return nil, err
	}
	s := &Server{
		cfg:       cfg,
		store:     st,
		encryptor: encryptor,
		devices:   device.NewService(st, encryptor),
		messages:  message.NewService(st, encryptor, cfg.MasterKey, cfg.RetentionDays),
		verify:    verify.NewService(st, cfg.MasterKey),
		hooks:     webhook.NewService(st, encryptor, cfg.Env == "development"),
		mail:      mailer.NewService(cfg),
		limiter:   newRateLimiter(),
		dummyHash: dummyHash,
	}
	if !cfg.SMTPConfigured() && !cfg.MailRelayConfigured() && cfg.Env == "production" {
		log.Printf("warning: no mail relay configured (PAYLIX_SMTP_HOST/PAYLIX_MAIL_FROM or PAYLIX_MAIL_RELAY_URL/PAYLIX_MAIL_RELAY_SECRET); password-reset and verification mail cannot be delivered")
	}
	s.handler = s.routes()
	return s, nil
}

func (s *Server) Handler() http.Handler {
	return s.handler
}

// messageMaxAge is how old a `received_at` a device may claim. The app imports
// the phone's own inbox when a sender is trusted, so this has to be at least the
// app's lookback. A zero value — a Server built without going through
// config.Load — falls back to the default rather than becoming a zero-length
// window that refuses every message.
func (s *Server) messageMaxAge() time.Duration {
	days := s.cfg.MessageMaxAgeDays
	if days <= 0 {
		days = 31
	}
	return time.Duration(days) * 24 * time.Hour
}

func (s *Server) RunJobs(ctx context.Context) {
	go s.hooks.Run(ctx)
	go s.runAlerts(ctx)
	go s.runDailySummaries(ctx)
	go func() {
		s.runRetention(ctx)
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.runRetention(ctx)
			}
		}
	}()
}

func (s *Server) runRetention(ctx context.Context) {
	result, err := s.store.Cleanup(ctx)
	if err != nil {
		log.Printf("retention job: %v", err)
		return
	}
	s.lastRetentionTick.Store(time.Now().UnixNano())
	log.Printf("retention job removed %d messages, %d nonces, %d sessions and %d recovery tokens",
		result.Messages, result.Nonces, result.Sessions, result.AuthTokens)
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /v1/auth/register", s.register)
	mux.HandleFunc("POST /v1/auth/login", s.login)
	// Account recovery. Forgot-password is enumeration-safe by design (see
	// recovery_handlers.go); the others act only on a token or a session.
	mux.HandleFunc("POST /v1/auth/forgot-password", s.forgotPassword)
	mux.HandleFunc("POST /v1/auth/reset-password", s.resetPassword)
	mux.HandleFunc("POST /v1/auth/verify-email", s.verifyEmail)
	mux.Handle("POST /v1/auth/resend-verification", s.session(http.HandlerFunc(s.resendVerification)))
	mux.Handle("POST /v1/auth/logout", s.web(http.HandlerFunc(s.logout)))
	mux.Handle("GET /v1/auth/me", s.session(http.HandlerFunc(s.me)))

	// Settings: the merchant profile, devices, the sender list, API keys, the
	// webhook and the team. Every role may read these; only the owner and an admin
	// may change them.
	mux.Handle("GET /v1/devices", s.webSettings(http.HandlerFunc(s.listDevices)))
	mux.Handle("POST /v1/devices/pairing", s.webSettings(http.HandlerFunc(s.createPairing)))
	mux.Handle("DELETE /v1/devices/{id}", s.webSettings(http.HandlerFunc(s.revokeDevice)))
	mux.Handle("POST /v1/devices/{id}/status", s.webSettings(http.HandlerFunc(s.setDeviceStatus)))
	mux.Handle("GET /v1/allowed-senders", s.webSettings(http.HandlerFunc(s.listSenders)))
	mux.Handle("POST /v1/allowed-senders", s.webSettings(http.HandlerFunc(s.addSender)))
	mux.Handle("DELETE /v1/allowed-senders/{id}", s.webSettings(http.HandlerFunc(s.deleteSender)))
	mux.Handle("GET /v1/api-keys", s.webSettings(http.HandlerFunc(s.listAPIKeys)))
	mux.Handle("POST /v1/api-keys", s.webSettings(http.HandlerFunc(s.createAPIKey)))
	mux.Handle("DELETE /v1/api-keys/{id}", s.webSettings(http.HandlerFunc(s.revokeAPIKey)))
	mux.Handle("GET /v1/webhook", s.webSettings(http.HandlerFunc(s.getWebhook)))
	mux.Handle("PUT /v1/webhook", s.webSettings(http.HandlerFunc(s.saveWebhook)))
	mux.Handle("POST /v1/webhook/rotate", s.webSettings(http.HandlerFunc(s.rotateWebhook)))
	mux.Handle("GET /v1/webhooks", s.webSettings(http.HandlerFunc(s.listWebhooks)))
	mux.Handle("POST /v1/webhooks", s.webSettings(http.HandlerFunc(s.createWebhook)))
	mux.Handle("PUT /v1/webhooks/{id}", s.webSettings(http.HandlerFunc(s.updateWebhook)))
	mux.Handle("DELETE /v1/webhooks/{id}", s.webSettings(http.HandlerFunc(s.deleteWebhook)))
	mux.Handle("POST /v1/webhooks/{id}/rotate", s.webSettings(http.HandlerFunc(s.rotateWebhookByID)))

	// Review: approving or rejecting a payment, resolving a fraud event and
	// lifting a restriction. A viewer cannot do any of these.
	mux.Handle("POST /v1/orders/{id}/review", s.webReview(http.HandlerFunc(s.reviewOrder)))
	mux.Handle("POST /v1/fraud/events/{id}/resolve", s.webReview(http.HandlerFunc(s.resolveFraudEvent)))
	mux.Handle("POST /v1/fraud/restricted/{id}/lift", s.webReview(http.HandlerFunc(s.liftRestriction)))
	// A refund record is an accounting action, not a payment review: only an
	// owner or admin may add one. An operator can still review payments.
	mux.Handle("POST /v1/transactions/{id}/refunds", s.webSettings(http.HandlerFunc(s.createRefund)))

	// Reporting and reads: any signed-in role.
	mux.Handle("GET /v1/dashboard/summary", s.web(http.HandlerFunc(s.dashboardSummary)))
	mux.Handle("GET /v1/transactions", s.web(http.HandlerFunc(s.listTransactionsFiltered)))
	mux.Handle("GET /v1/transactions/{id}", s.web(http.HandlerFunc(s.transactionDetail)))
	mux.Handle("GET /v1/transactions/{id}/refunds", s.web(http.HandlerFunc(s.listRefunds)))
	mux.Handle("GET /v1/orders", s.web(http.HandlerFunc(s.listOrders)))
	mux.Handle("GET /v1/evidence", s.web(http.HandlerFunc(s.listEvidence)))
	mux.Handle("GET /v1/fraud/events", s.web(http.HandlerFunc(s.listFraudEvents)))
	mux.Handle("GET /v1/fraud/restricted", s.web(http.HandlerFunc(s.listRestrictedIdentifiers)))
	mux.Handle("GET /v1/audit-logs", s.web(http.HandlerFunc(s.listAuditLogs)))
	mux.Handle("GET /v1/providers", s.web(http.HandlerFunc(s.listProvidersWeb)))

	// Payment metrics for the dashboard charts. Any signed-in role may read.
	mux.Handle("GET /v1/dashboard/metrics", s.web(http.HandlerFunc(s.dashboardMetrics)))

	// CSV exports follow the same filters as their list endpoints.
	mux.Handle("GET /v1/transactions/export.csv", s.web(http.HandlerFunc(s.exportTransactions)))
	mux.Handle("GET /v1/orders/export.csv", s.web(http.HandlerFunc(s.exportOrders)))

	// Team: reading the roster is fine for any role; changing it needs an owner or
	// an admin. Accepting an invitation is public, because the code is the
	// credential.
	mux.Handle("GET /v1/team", s.webSettings(http.HandlerFunc(s.listTeam)))
	mux.Handle("POST /v1/team/invites", s.webSettings(http.HandlerFunc(s.createInvite)))
	mux.Handle("DELETE /v1/team/invites/{id}", s.webSettings(http.HandlerFunc(s.revokeInvite)))
	mux.Handle("DELETE /v1/team/members/{id}", s.webSettings(http.HandlerFunc(s.removeTeamMember)))
	mux.Handle("POST /v1/team/members/{id}/role", s.webSettings(http.HandlerFunc(s.setTeamMemberRole)))
	mux.HandleFunc("POST /v1/team/invites/accept", s.acceptInvite)

	// The merchant profile is a setting; a password change, the session list and
	// two-factor are self-service, so any signed-in identity may use them.
	mux.Handle("GET /v1/merchant/profile", s.web(http.HandlerFunc(s.getMerchantProfile)))
	mux.Handle("PUT /v1/merchant/profile", s.webSettings(http.HandlerFunc(s.updateMerchantProfile)))
	mux.Handle("GET /v1/merchant/alerts", s.webSettings(http.HandlerFunc(s.getAlertSettings)))
	mux.Handle("PUT /v1/merchant/alerts", s.webSettings(http.HandlerFunc(s.updateAlertSettings)))
	mux.Handle("GET /v1/merchant/risk-thresholds", s.webSettings(http.HandlerFunc(s.getRiskThresholds)))
	mux.Handle("PUT /v1/merchant/risk-thresholds", s.webSettings(http.HandlerFunc(s.updateRiskThresholds)))
	mux.Handle("POST /v1/merchant/password", s.web(http.HandlerFunc(s.changePassword)))
	mux.Handle("GET /v1/merchant/sessions", s.web(http.HandlerFunc(s.listSessions)))
	mux.Handle("DELETE /v1/merchant/sessions/{id}", s.web(http.HandlerFunc(s.revokeSession)))
	mux.Handle("POST /v1/merchant/sessions/revoke-others", s.web(http.HandlerFunc(s.revokeOtherSessions)))
	mux.Handle("GET /v1/merchant/2fa", s.web(http.HandlerFunc(s.twoFactorStatus)))
	mux.Handle("POST /v1/merchant/2fa/setup", s.web(http.HandlerFunc(s.twoFactorSetup)))
	mux.Handle("POST /v1/merchant/2fa/confirm", s.web(http.HandlerFunc(s.twoFactorConfirm)))
	mux.Handle("POST /v1/merchant/2fa/disable", s.web(http.HandlerFunc(s.twoFactorDisable)))

	// The webhook delivery log, replay and a synthetic test event.
	mux.Handle("GET /v1/webhook/deliveries", s.webSettings(http.HandlerFunc(s.listDeliveries)))
	mux.Handle("POST /v1/webhook/deliveries/{id}/replay", s.webSettings(http.HandlerFunc(s.replayDelivery)))
	mux.Handle("POST /v1/webhook/test", s.webSettings(http.HandlerFunc(s.testWebhook)))

	mux.HandleFunc("POST /v1/pair", s.pair)
	mux.Handle("POST /v1/device/messages", s.device(http.HandlerFunc(s.uploadMessage)))
	mux.Handle("POST /v1/device/heartbeat", s.device(http.HandlerFunc(s.heartbeat)))
	mux.Handle("GET /v1/device/senders", s.device(http.HandlerFunc(s.deviceTrustedSenders)))
	mux.Handle("GET /v1/device/trusted-senders", s.device(http.HandlerFunc(s.deviceTrustedSenders)))
	mux.Handle("POST /v1/device/trusted-senders", s.device(http.HandlerFunc(s.setDeviceTrustedSenders)))
	mux.Handle("DELETE /v1/device/trusted-senders/{id}", s.device(http.HandlerFunc(s.deleteDeviceTrustedSender)))
	mux.Handle("POST /v1/device/trusted-senders/{id}/status", s.device(http.HandlerFunc(s.setDeviceTrustedSenderStatus)))
	mux.Handle("GET /v1/device/trusted-senders/history", s.device(http.HandlerFunc(s.trustedSenderHistory)))
	mux.Handle("GET /v1/device/provider-catalog", s.device(http.HandlerFunc(s.providerCatalog)))
	mux.Handle("GET /v1/device/summary", s.device(http.HandlerFunc(s.deviceSummary)))
	// Both API-key routes name the scope they need, so a publishable key cannot
	// verify and a secret key cannot open a checkout session.
	mux.Handle("POST /v1/verify", s.apiKeyScope(store.ScopeVerify, http.HandlerFunc(s.verifyPayment)))

	// Hosted checkout. Opening a session needs a publishable key; reading and
	// deciding one needs only the token in the URL, because that token is the
	// buyer's own credential and they have no key of their own. An order must
	// first be registered with a secret key, so the public pk_ cannot pick
	// an order id or amount.
	mux.Handle("POST /v1/checkout/orders", s.apiKeyScope(store.ScopeVerify, http.HandlerFunc(s.registerCheckoutOrder)))
	mux.Handle("POST /v1/checkout/sessions", s.apiKeyScope(store.ScopeCheckout, http.HandlerFunc(s.createCheckoutSession)))
	mux.HandleFunc("GET /v1/checkout/sessions/{token}", s.publicCheckoutSession)
	mux.HandleFunc("POST /v1/checkout/sessions/{token}/verify", s.verifyCheckoutSession)

	return s.logging(s.recoverPanic(s.securityHeaders(s.cors(mux))))
}
