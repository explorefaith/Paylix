package httpx

import (
	"context"
	"log"
	"net/http"
	"time"

	"paylix/server/internal/config"
	"paylix/server/internal/crypto"
	"paylix/server/internal/device"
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
	limiter   *rateLimiter
	handler   http.Handler
	dummyHash string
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
		limiter:   newRateLimiter(),
		dummyHash: dummyHash,
	}
	s.handler = s.routes()
	return s, nil
}

func (s *Server) Handler() http.Handler {
	return s.handler
}

func (s *Server) RunJobs(ctx context.Context) {
	go s.hooks.Run(ctx)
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
	log.Printf("retention job removed %d messages, %d nonces and %d sessions", result.Messages, result.Nonces, result.Sessions)
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /v1/auth/register", s.register)
	mux.HandleFunc("POST /v1/auth/login", s.login)
	mux.Handle("POST /v1/auth/logout", s.web(http.HandlerFunc(s.logout)))
	mux.Handle("GET /v1/auth/me", s.session(http.HandlerFunc(s.me)))

	mux.Handle("GET /v1/devices", s.web(http.HandlerFunc(s.listDevices)))
	mux.Handle("POST /v1/devices/pairing", s.web(http.HandlerFunc(s.createPairing)))
	mux.Handle("DELETE /v1/devices/{id}", s.web(http.HandlerFunc(s.revokeDevice)))
	mux.Handle("GET /v1/allowed-senders", s.web(http.HandlerFunc(s.listSenders)))
	mux.Handle("POST /v1/allowed-senders", s.web(http.HandlerFunc(s.addSender)))
	mux.Handle("DELETE /v1/allowed-senders/{id}", s.web(http.HandlerFunc(s.deleteSender)))
	mux.Handle("GET /v1/api-keys", s.web(http.HandlerFunc(s.listAPIKeys)))
	mux.Handle("POST /v1/api-keys", s.web(http.HandlerFunc(s.createAPIKey)))
	mux.Handle("DELETE /v1/api-keys/{id}", s.web(http.HandlerFunc(s.revokeAPIKey)))
	mux.Handle("GET /v1/dashboard/summary", s.web(http.HandlerFunc(s.dashboardSummary)))
	mux.Handle("GET /v1/transactions", s.web(http.HandlerFunc(s.listTransactionsFiltered)))
	mux.Handle("GET /v1/transactions/{id}", s.web(http.HandlerFunc(s.transactionDetail)))
	mux.Handle("GET /v1/orders", s.web(http.HandlerFunc(s.listOrders)))
	mux.Handle("POST /v1/orders/{id}/review", s.web(http.HandlerFunc(s.reviewOrder)))
	mux.Handle("GET /v1/evidence", s.web(http.HandlerFunc(s.listEvidence)))
	mux.Handle("GET /v1/fraud/events", s.web(http.HandlerFunc(s.listFraudEvents)))
	mux.Handle("POST /v1/fraud/events/{id}/resolve", s.web(http.HandlerFunc(s.resolveFraudEvent)))
	mux.Handle("GET /v1/fraud/restricted", s.web(http.HandlerFunc(s.listRestrictedIdentifiers)))
	mux.Handle("POST /v1/fraud/restricted/{id}/lift", s.web(http.HandlerFunc(s.liftRestriction)))
	mux.Handle("GET /v1/audit-logs", s.web(http.HandlerFunc(s.listAuditLogs)))
	mux.Handle("GET /v1/providers", s.web(http.HandlerFunc(s.listProvidersWeb)))
	mux.Handle("GET /v1/webhook", s.web(http.HandlerFunc(s.getWebhook)))
	mux.Handle("PUT /v1/webhook", s.web(http.HandlerFunc(s.saveWebhook)))
	mux.Handle("POST /v1/webhook/rotate", s.web(http.HandlerFunc(s.rotateWebhook)))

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
	mux.Handle("POST /v1/verify", s.apiKey(http.HandlerFunc(s.verifyPayment)))

	return s.logging(s.recoverPanic(s.securityHeaders(s.cors(mux))))
}
