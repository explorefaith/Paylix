package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

var backoff = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour}

type Service struct {
	store     *store.Store
	encryptor *crypto.Encryptor
	client    *http.Client
	allowHTTP bool
	wake      chan struct{}
}

func NewService(st *store.Store, encryptor *crypto.Encryptor, allowHTTP bool) *Service {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			safe, err := safeDialAddress(addr)
			if err != nil {
				return nil, err
			}
			return dialer.DialContext(ctx, network, safe)
		},
		TLSHandshakeTimeout: 5 * time.Second,
	}
	return &Service{
		store:     st,
		encryptor: encryptor,
		client:    &http.Client{Transport: transport, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		allowHTTP: allowHTTP,
		wake:      make(chan struct{}, 1),
	}
}

func (s *Service) Set(ctx context.Context, merchantID, rawURL string, active bool) (store.Webhook, string, error) {
	if err := ValidateURL(rawURL, s.allowHTTP); err != nil {
		return store.Webhook{}, "", err
	}
	secret, encrypted, err := s.newSecret()
	if err != nil {
		return store.Webhook{}, "", err
	}
	hook, created, err := s.store.SaveWebhook(ctx, merchantID, rawURL, encrypted, active)
	if err != nil {
		return store.Webhook{}, "", err
	}
	if created {
		return hook, secret, nil
	}
	return hook, "", nil
}

func (s *Service) Get(ctx context.Context, merchantID string) (store.Webhook, error) {
	return s.store.GetWebhook(ctx, merchantID)
}

func (s *Service) newSecret() (string, []byte, error) {
	secret, err := crypto.RandomToken(32)
	if err != nil {
		return "", nil, err
	}
	encrypted, err := s.encryptor.Encrypt([]byte(secret), []byte("webhook-secret"))
	if err != nil {
		return "", nil, err
	}
	return secret, encrypted, nil
}

func (s *Service) Rotate(ctx context.Context, merchantID string) (string, error) {
	secret, encrypted, err := s.newSecret()
	if err != nil {
		return "", err
	}
	if err := s.store.RotateWebhookSecret(ctx, merchantID, encrypted); err != nil {
		return "", err
	}
	return secret, nil
}

func (s *Service) Enqueue(ctx context.Context, merchantID, event string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if err := s.store.QueueDelivery(ctx, merchantID, event, data); err != nil {
		return err
	}
	s.Wake()
	return nil
}

func (s *Service) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.process(ctx)
		case <-s.wake:
			s.process(ctx)
		}
	}
}

func (s *Service) process(ctx context.Context) {
	deliveries, err := s.store.DueDeliveries(ctx, 20)
	if err != nil {
		log.Printf("webhook queue: %v", err)
		return
	}
	for _, delivery := range deliveries {
		s.deliver(ctx, delivery)
	}
}

func (s *Service) deliver(ctx context.Context, delivery store.Delivery) {
	secret, err := s.encryptor.Decrypt(delivery.EncryptedSecret, []byte("webhook-secret"))
	if err != nil {
		log.Printf("webhook secret: %v", err)
		return
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := crypto.HMACHex(secret, []byte(timestamp+"."+string(delivery.Payload)))
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, delivery.URL, bytes.NewReader(delivery.Payload))
	if err != nil {
		log.Printf("webhook request: %v", err)
		return
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "Paylix-Webhook/1")
	request.Header.Set("X-Paylix-Event", delivery.Event)
	request.Header.Set("X-Paylix-Delivery", delivery.ID)
	request.Header.Set("X-Paylix-Timestamp", timestamp)
	request.Header.Set("X-Paylix-Signature", "t="+timestamp+",v1="+signature)

	response, err := s.client.Do(request)
	statusCode := 0
	if err == nil {
		statusCode = response.StatusCode
		io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		response.Body.Close()
	}
	attempt := delivery.Attempt + 1
	delivered := statusCode >= 200 && statusCode < 300
	var next time.Time
	if !delivered {
		next = time.Now().Add(backoff[min(delivery.Attempt, len(backoff)-1)])
	}
	if err := s.store.FinishDelivery(ctx, delivery.ID, statusCode, attempt, next, delivered); err != nil {
		log.Printf("webhook finish: %v", err)
	}
}
