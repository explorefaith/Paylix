package message

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/crypto"
	"paylix/server/internal/parser"
	"paylix/server/internal/store"
)

var (
	ErrSenderNotAllowed = errors.New("sender is not allowed")
	ErrSensitiveMessage = errors.New("message looks like an OTP or PIN and was dropped")
)

type Service struct {
	store     *store.Store
	encryptor *crypto.Encryptor
	retention time.Duration
}

type Receipt struct {
	MessageID     string `json:"message_id"`
	Status        string `json:"status"`
	TransactionID string `json:"transaction_id,omitempty"`
}

func NewService(st *store.Store, encryptor *crypto.Encryptor, retentionDays int) *Service {
	return &Service{store: st, encryptor: encryptor, retention: time.Duration(retentionDays) * 24 * time.Hour}
}

func (s *Service) Receive(ctx context.Context, merchantID, deviceID, provider, senderID, body string, receivedAt time.Time) (Receipt, error) {
	allowed, err := s.store.SenderAllowed(ctx, merchantID, provider, senderID)
	if err != nil {
		return Receipt{}, fmt.Errorf("check sender: %w", err)
	}
	if !allowed {
		return Receipt{}, ErrSenderNotAllowed
	}
	extracted, parseErr := parser.Parse(provider, body, receivedAt)
	if errors.Is(parseErr, parser.ErrSensitive) {
		return Receipt{}, ErrSensitiveMessage
	}
	raw, err := s.encryptor.Encrypt([]byte(body), []byte("message:"+merchantID))
	if err != nil {
		return Receipt{}, fmt.Errorf("encrypt message: %w", err)
	}
	record := store.MessageRecord{
		ID:           uuid.NewString(),
		MerchantID:   merchantID,
		DeviceID:     deviceID,
		Provider:     provider,
		RawEncrypted: raw,
		Status:       "unparsed",
		ReceivedAt:   receivedAt.UTC(),
		DeleteAfter:  time.Now().UTC().Add(s.retention),
	}
	var transaction *store.TransactionInput
	if parseErr == nil {
		record.Status = "parsed"
		transaction = &store.TransactionInput{
			Provider:     provider,
			TrxID:        extracted.TrxID,
			AmountPaisa:  extracted.AmountPaisa,
			SenderNumber: extracted.SenderNumber,
			Reference:    extracted.Reference,
			OccurredAt:   extracted.OccurredAt,
		}
	} else if !errors.Is(parseErr, parser.ErrNotReceived) && !errors.Is(parseErr, parser.ErrUnrecognized) {
		return Receipt{}, fmt.Errorf("parse message: %w", parseErr)
	}
	transactionID, err := s.store.SaveMessage(ctx, record, transaction)
	if err != nil {
		return Receipt{}, fmt.Errorf("save message: %w", err)
	}
	return Receipt{MessageID: record.ID, Status: record.Status, TransactionID: transactionID}, nil
}

func (s *Service) RunRetention(ctx context.Context) (store.CleanupResult, error) {
	return s.store.Cleanup(ctx)
}
