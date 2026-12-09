package verify

import (
	"context"
	"regexp"
	"strings"

	"paylix/server/internal/store"
)

var (
	trxPattern   = regexp.MustCompile(`^[A-Za-z0-9]{6,24}$`)
	orderPattern = regexp.MustCompile(`^[A-Za-z0-9_.:/-]{1,64}$`)
)

type Request struct {
	Provider string `json:"provider"`
	TrxID    string `json:"trx_id"`
	Amount   int64  `json:"amount"`
	OrderID  string `json:"order_id"`
}

type Response struct {
	Result      string `json:"result"`
	Provider    string `json:"provider"`
	TrxID       string `json:"trx_id"`
	AmountPaisa int64  `json:"amount_paisa"`
	OrderID     string `json:"order_id"`
}

type RequestError struct {
	Message string
}

func (e RequestError) Error() string {
	return e.Message
}

type Service struct {
	store *store.Store
}

func NewService(st *store.Store) *Service {
	return &Service{store: st}
}

func (s *Service) Verify(ctx context.Context, merchantID string, request Request) (Response, error) {
	normalized := Request{
		Provider: strings.ToLower(strings.TrimSpace(request.Provider)),
		TrxID:    strings.ToUpper(strings.TrimSpace(request.TrxID)),
		Amount:   request.Amount,
		OrderID:  strings.TrimSpace(request.OrderID),
	}
	if err := Validate(normalized); err != nil {
		return Response{}, err
	}
	result, err := s.store.ClaimVerification(ctx, merchantID, normalized.Provider, normalized.TrxID, normalized.OrderID, normalized.Amount)
	if err != nil {
		return Response{}, err
	}
	return Response{
		Result:      result,
		Provider:    normalized.Provider,
		TrxID:       normalized.TrxID,
		AmountPaisa: normalized.Amount,
		OrderID:     normalized.OrderID,
	}, nil
}

func Validate(request Request) error {
	if request.Provider != "bkash" && request.Provider != "nagad" {
		return RequestError{Message: "provider must be bkash or nagad"}
	}
	if !trxPattern.MatchString(request.TrxID) {
		return RequestError{Message: "trx_id must be 6 to 24 letters or digits"}
	}
	if request.Amount <= 0 || request.Amount > 10_000_000_000 {
		return RequestError{Message: "amount must be a positive integer in paisa"}
	}
	if !orderPattern.MatchString(request.OrderID) {
		return RequestError{Message: "order_id must be 1 to 64 URL-safe characters"}
	}
	return nil
}
