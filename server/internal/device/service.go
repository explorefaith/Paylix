package device

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"

	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

type Pairing struct {
	Code      string    `json:"code"`
	URI       string    `json:"uri"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Service struct {
	store     *store.Store
	encryptor *crypto.Encryptor
	now       func() time.Time
}

func NewService(st *store.Store, encryptor *crypto.Encryptor) *Service {
	return &Service{store: st, encryptor: encryptor, now: time.Now}
}

func (s *Service) CreatePairing(ctx context.Context, merchantID string) (Pairing, error) {
	expiresAt := s.now().UTC().Add(5 * time.Minute)
	for attempt := 0; attempt < 5; attempt++ {
		code, err := crypto.RandomDigits(8)
		if err != nil {
			return Pairing{}, err
		}
		err = s.store.CreatePairingCode(ctx, merchantID, crypto.SHA256(code), expiresAt)
		if err == nil {
			return Pairing{Code: code, URI: "paylix://pair?code=" + code, ExpiresAt: expiresAt}, nil
		}
		if !errors.Is(err, store.ErrConflict) {
			return Pairing{}, err
		}
	}
	return Pairing{}, errors.New("could not allocate a pairing code")
}

func (s *Service) Pair(ctx context.Context, code, name string) (store.Device, string, error) {
	code = strings.TrimSpace(code)
	if len(code) != 8 {
		return store.Device{}, "", errors.New("pairing code is invalid or expired")
	}
	merchantID, err := s.store.ConsumePairingCode(ctx, crypto.SHA256(code))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return store.Device{}, "", errors.New("pairing code is invalid or expired")
		}
		return store.Device{}, "", err
	}
	secret, err := crypto.RandomToken(32)
	if err != nil {
		return store.Device{}, "", err
	}
	encrypted, err := s.encryptor.Encrypt([]byte(secret), []byte("device-secret"))
	if err != nil {
		return store.Device{}, "", err
	}
	paired, err := s.store.CreateDevice(ctx, merchantID, strings.TrimSpace(name), encrypted)
	if err != nil {
		return store.Device{}, "", err
	}
	return paired, secret, nil
}

func SigningString(method, path, timestamp, nonce string, body []byte) string {
	sum := sha256.Sum256(body)
	return strings.Join([]string{strings.ToUpper(method), path, timestamp, nonce, hex.EncodeToString(sum[:])}, "\n")
}

func ValidTimestamp(value string, now time.Time) bool {
	unix, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return false
	}
	requestTime := time.Unix(unix, 0)
	difference := now.Sub(requestTime)
	return difference >= -5*time.Minute && difference <= 5*time.Minute
}

func ValidNonce(nonce string) bool {
	if len(nonce) < 16 || len(nonce) > 80 {
		return false
	}
	for _, r := range nonce {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}
