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
	"sync/atomic"
	"time"

	"crypto/tls"
	"fmt"

	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

var backoff = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour}

// maxAttempts matches the attempt cap in the queue query (store/webhook.go), so
// a delivery marked as given up here is one the worker would never pick up again
// anyway. A delivery that failed for a reason retrying cannot fix is finished
// with this count rather than left due for ever.
const maxAttempts = 5

type Service struct {
	store     *store.Store
	encryptor *crypto.Encryptor
	client    *http.Client
	allowHTTP bool
	wake      chan struct{}
	lastTick  atomic.Int64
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
		// A webhook carries payment data to a URL a merchant typed. There is no
		// reason to accept an old TLS version for that, and every reason not to.
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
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

// List returns every endpoint of a merchant.
func (s *Service) List(ctx context.Context, merchantID string) ([]store.Webhook, error) {
	return s.store.ListWebhooks(ctx, merchantID)
}

// Create adds a new endpoint with its own secret. The secret is returned once.
func (s *Service) Create(ctx context.Context, merchantID, name, rawURL string, active bool) (store.Webhook, string, error) {
	if err := ValidateURL(rawURL, s.allowHTTP); err != nil {
		return store.Webhook{}, "", err
	}
	secret, encrypted, err := s.newSecret()
	if err != nil {
		return store.Webhook{}, "", err
	}
	hook, err := s.store.CreateWebhook(ctx, merchantID, name, rawURL, encrypted, active)
	if err != nil {
		return store.Webhook{}, "", err
	}
	return hook, secret, nil
}

// Update changes one endpoint without touching its secret.
func (s *Service) Update(ctx context.Context, merchantID, id, name, rawURL string, active bool) (store.Webhook, error) {
	if err := ValidateURL(rawURL, s.allowHTTP); err != nil {
		return store.Webhook{}, err
	}
	return s.store.UpdateWebhook(ctx, merchantID, id, name, rawURL, active)
}

// Delete removes one endpoint and its delivery log.
func (s *Service) Delete(ctx context.Context, merchantID, id string) error {
	return s.store.DeleteWebhook(ctx, merchantID, id)
}

// RotateByID replaces one endpoint's signing secret.
func (s *Service) RotateByID(ctx context.Context, merchantID, id string) (string, error) {
	secret, encrypted, err := s.newSecret()
	if err != nil {
		return "", err
	}
	if err := s.store.RotateWebhookSecretByID(ctx, merchantID, id, encrypted); err != nil {
		return "", err
	}
	return secret, nil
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

// LastTick is the end of the last successful queue pass. A zero time means the
// worker has not completed a pass yet; /health reports it so a stopped worker is
// visible before deliveries back up.
func (s *Service) LastTick() time.Time {
	ns := s.lastTick.Load()
	if ns == 0 {
		return time.Time{}
	}
	return time.Unix(0, ns).UTC()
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
	s.lastTick.Store(time.Now().UnixNano())
}

func (s *Service) deliver(ctx context.Context, delivery store.Delivery) {
	// A dead end must be recorded as one. Returning without finishing the row
	// leaves it due, so the worker retries it every tick for ever and the queue
	// fills with deliveries that can never succeed.
	giveUp := func(reason string) {
		log.Printf("webhook %s cannot be delivered: %s", delivery.ID, reason)
		if err := s.store.FinishDelivery(ctx, delivery.ID, 0, maxAttempts, time.Time{}, false); err != nil {
			log.Printf("webhook finish: %v", err)
		}
	}
	// The stored URL was checked when it was saved, but it is read back from the
	// database and could have been changed there. This is the last point before
	// the request leaves the process, so the same rule is applied again.
	if err := ValidateURL(delivery.URL, s.allowHTTP); err != nil {
		giveUp(fmt.Sprintf("stored URL is no longer allowed: %v", err))
		return
	}
	secret, err := s.encryptor.Decrypt(delivery.EncryptedSecret, []byte("webhook-secret"))
	if err != nil {
		giveUp(fmt.Sprintf("secret cannot be decrypted: %v", err))
		return
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := crypto.HMACHex(secret, []byte(timestamp+"."+string(delivery.Payload)))
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, delivery.URL, bytes.NewReader(delivery.Payload))
	if err != nil {
		giveUp(fmt.Sprintf("request cannot be built: %v", err))
		return
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "SwipPay-Webhook/1")
	request.Header.Set("X-SwipPay-Event", delivery.Event)
	request.Header.Set("X-SwipPay-Delivery", delivery.ID)
	request.Header.Set("X-SwipPay-Timestamp", timestamp)
	request.Header.Set("X-SwipPay-Signature", "t="+timestamp+",v1="+signature)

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
