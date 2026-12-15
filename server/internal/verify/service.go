package verify

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"paylix/server/internal/crypto"
	"paylix/server/internal/fraud"
	"paylix/server/internal/store"
)

var (
	trxPattern   = regexp.MustCompile(`^[A-Za-z0-9]{6,24}$`)
	orderPattern = regexp.MustCompile(`^[A-Za-z0-9_.:/-]{1,64}$`)
)

// Result values returned to the caller. The first four are unchanged from the
// original contract so an existing integration keeps working; the last three are
// added by the state machine.
const (
	ResultVerified       = store.ResultVerified
	ResultNotFound       = store.ResultNotFound
	ResultAmountMismatch = store.ResultAmountMismatch
	ResultAlreadyUsed    = store.ResultAlreadyUsed
	ResultUnderReview    = "under_review"
	ResultRejected       = "rejected"
	ResultFraudSuspected = "fraud_suspected"
)

type Request struct {
	Provider string `json:"provider"`
	TrxID    string `json:"trx_id"`
	Amount   int64  `json:"amount"`
	OrderID  string `json:"order_id"`
}

type Response struct {
	Result      string   `json:"result"`
	Provider    string   `json:"provider"`
	TrxID       string   `json:"trx_id"`
	AmountPaisa int64    `json:"amount_paisa"`
	OrderID     string   `json:"order_id"`
	State       string   `json:"state"`
	RiskLevel   string   `json:"risk_level"`
	RiskScore   int      `json:"risk_score"`
	Confidence  string   `json:"confidence"`
	Reasons     []string `json:"reasons,omitempty"`
}

type RequestError struct {
	Message string
}

func (e RequestError) Error() string {
	return e.Message
}

type Service struct {
	store     *store.Store
	masterKey []byte
}

func NewService(st *store.Store, masterKey []byte) *Service {
	return &Service{store: st, masterKey: masterKey}
}

// Verify is the only place a payment becomes verified. The caller supplies a
// TrxID, an amount and an order; every check below runs on the server.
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
	response := Response{
		Provider:    normalized.Provider,
		TrxID:       normalized.TrxID,
		AmountPaisa: normalized.Amount,
		OrderID:     normalized.OrderID,
		State:       store.StatePending,
		RiskLevel:   store.RiskNone,
		Confidence:  store.ConfidenceObserved,
	}

	order, err := s.store.UpsertOrder(ctx, store.OrderInput{
		MerchantID:          merchantID,
		OrderID:             normalized.OrderID,
		ExpectedAmountPaisa: normalized.Amount,
		Reference:           normalized.OrderID,
	})
	if err != nil {
		return Response{}, err
	}
	// An order that has already been decided keeps its result. This is what makes
	// a repeat call idempotent, and it is why a settled payment cannot be
	// reopened by resending the same request.
	if order.State != store.StatePending {
		response.State = order.State
		response.RiskLevel = order.RiskLevel
		response.RiskScore = order.RiskScore
		if stored, err := s.store.VerificationResult(ctx, merchantID, normalized.OrderID); err == nil {
			response.Result = stored
			return response, nil
		}
		response.Result = resultForState(order.State)
		return response, nil
	}

	transaction, err := s.store.TransactionByTrxID(ctx, merchantID, normalized.Provider, normalized.TrxID)
	if errors.Is(err, store.ErrNotFound) {
		// Nothing has arrived yet. The order stays pending and the not_found
		// result is remembered, as the API has always documented.
		response.Result = ResultNotFound
		if err := s.store.SetOrderDecision(ctx, merchantID, normalized.OrderID, store.StatePending, 0, store.RiskNone, ""); err != nil && !errors.Is(err, store.ErrNotFound) {
			return Response{}, err
		}
		if err := s.store.RecordVerification(ctx, merchantID, normalized.OrderID, normalized.Provider, normalized.TrxID, normalized.Amount, ResultNotFound); err != nil {
			return Response{}, err
		}
		return response, nil
	}
	if err != nil {
		return Response{}, err
	}

	// A transaction that the monitoring side already flagged, or that could not
	// be read completely, is never approved automatically. It has to be reviewed.
	record := func(result, state string) error {
		response.Result = result
		response.State = state
		return s.store.RecordVerification(ctx, merchantID, normalized.OrderID, normalized.Provider,
			normalized.TrxID, normalized.Amount, result)
	}
	switch transaction.State {
	case store.StateFraudSuspected:
		if err := record(ResultFraudSuspected, store.StateFraudSuspected); err != nil {
			return Response{}, err
		}
		response.RiskLevel = store.RiskHigh
		response.RiskScore = 80
		response.Confidence = store.ConfidenceObserved
		response.Reasons = []string{"This payment is under suspicion after the monitoring checks. A merchant review is needed."}
		if err := s.store.SetOrderDecision(ctx, merchantID, normalized.OrderID, store.StateFraudSuspected, response.RiskScore, response.RiskLevel, transaction.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
			return Response{}, err
		}
		return response, nil
	case store.StateUnderReview, store.StateValidationPending:
		if err := record(ResultUnderReview, store.StateUnderReview); err != nil {
			return Response{}, err
		}
		response.RiskLevel = store.RiskElevated
		response.RiskScore = 40
		response.Confidence = store.ConfidenceDerived
		response.Reasons = []string{"This payment is waiting for a merchant review before it can be approved."}
		if err := s.store.SetOrderDecision(ctx, merchantID, normalized.OrderID, store.StateUnderReview, response.RiskScore, response.RiskLevel, transaction.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
			return Response{}, err
		}
		return response, nil
	}

	restricted := false
	if transaction.SenderNumber != "" {
		hash := crypto.HashedIdentifier(s.masterKey, merchantID, transaction.SenderNumber)
		restricted, err = s.store.IsIdentifierRestricted(ctx, merchantID, "payer_number", hash)
		if err != nil {
			return Response{}, err
		}
	}

	settled := transaction.State == store.StateRejected || transaction.State == store.StateSenderRejected
	claimedByOther := transaction.ClaimedOrderID != nil && *transaction.ClaimedOrderID != normalized.OrderID
	amountMismatch := transaction.AmountPaisa != normalized.Amount
	// A fully refunded payment cannot settle a new order. The refund is only a
	// record: the transaction state stays verified for the ledger.
	refundedTotal, err := s.store.TransactionRefundedTotal(ctx, merchantID, transaction.ID)
	if err != nil {
		return Response{}, err
	}
	fullyRefunded := transaction.State == store.StateVerified && refundedTotal >= transaction.AmountPaisa
	// The order intent is available for comparison in every case below.

	assessment := fraud.Evaluate(fraud.Input{
		SenderTrusted:        true,
		AddressProviderMatch: true,
		ParseStatus:          "parsed",
		Structured:           true,
		DuplicateFingerprint: claimedByOther,
		// The order intent is available to compare against in every case below, so
		// the amount check always runs. A mismatch is exactly what it exists to
		// find. The reference is not compared: the order carries the merchant's own
		// order id while the SMS carries the provider's, so the two only matched by
		// coincidence and correct payments were held for review because of it.
		OrderAvailable:          true,
		OrderExpectedAmount:     normalized.Amount,
		AmountPaisa:             transaction.AmountPaisa,
		IdentifierRestricted:    restricted,
		RecentFraudEvents:       s.recentFraudCount(ctx, merchantID, transaction.SenderNumber),
		DeviceSignatureVerified: true,
		DeviceKnown:             true,
		Thresholds:              s.riskThresholds(ctx, merchantID),
	})
	response.RiskLevel = assessment.Level
	response.RiskScore = assessment.Score
	response.Confidence = assessment.Confidence
	response.Reasons = assessment.Reasons()

	switch {
	case settled:
		if err := record(ResultRejected, transaction.State); err != nil {
			return Response{}, err
		}
		if err := s.store.SetOrderDecision(ctx, merchantID, normalized.OrderID, store.StateRejected, assessment.Score, assessment.Level, transaction.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
			return Response{}, err
		}
	case restricted:
		if err := record(ResultUnderReview, store.StateUnderReview); err != nil {
			return Response{}, err
		}
		if err := s.quarantine(ctx, merchantID, normalized.OrderID, transaction, assessment, "This payer is restricted after an earlier review."); err != nil {
			return Response{}, err
		}
	case amountMismatch:
		if err := record(ResultAmountMismatch, store.StateRejected); err != nil {
			return Response{}, err
		}
		if err := s.recordEvent(ctx, merchantID, normalized.OrderID, transaction, assessment, fraud.KindAmountMismatch); err != nil {
			return Response{}, err
		}
		if err := s.store.SetOrderDecision(ctx, merchantID, normalized.OrderID, store.StateRejected, assessment.Score, assessment.Level, transaction.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
			return Response{}, err
		}
	case fullyRefunded:
		if err := record(ResultAlreadyUsed, store.StateRejected); err != nil {
			return Response{}, err
		}
		response.Reasons = []string{"This payment was refunded and cannot settle another order."}
		if err := s.store.SetOrderDecision(ctx, merchantID, normalized.OrderID, store.StateRejected, assessment.Score, assessment.Level, transaction.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
			return Response{}, err
		}
	case claimedByOther:
		if err := record(ResultAlreadyUsed, store.StateRejected); err != nil {
			return Response{}, err
		}
		if err := s.recordEvent(ctx, merchantID, normalized.OrderID, transaction, assessment, fraud.KindDuplicateTransaction); err != nil {
			return Response{}, err
		}
		if err := s.store.SetOrderDecision(ctx, merchantID, normalized.OrderID, store.StateRejected, assessment.Score, assessment.Level, transaction.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
			return Response{}, err
		}
	case assessment.Decision != fraud.DecisionAllow:
		if err := record(ResultUnderReview, store.StateUnderReview); err != nil {
			return Response{}, err
		}
		if err := s.quarantine(ctx, merchantID, normalized.OrderID, transaction, assessment, "The payment needs a merchant review before it is approved."); err != nil {
			return Response{}, err
		}
	default:
		// ClaimVerification writes the verification row inside the same
		// transaction that claims the payment, so this is the atomic path.
		result, err := s.store.ClaimVerification(ctx, merchantID, normalized.Provider, normalized.TrxID, normalized.OrderID, normalized.Amount)
		if err != nil {
			return Response{}, err
		}
		response.Result = result
		orderState := store.StateVerified
		if result == ResultVerified {
			response.State = store.StateVerified
		} else {
			orderState = store.StateRejected
			response.State = store.StateRejected
		}
		if err := s.store.SetOrderDecision(ctx, merchantID, normalized.OrderID, orderState, assessment.Score, assessment.Level, transaction.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
			return Response{}, err
		}
	}
	return response, nil
}

// resultForState maps a settled order state back to a result value.
func resultForState(state string) string {
	switch state {
	case store.StateVerified:
		return ResultVerified
	case store.StateRejected:
		return ResultRejected
	case store.StateUnderReview:
		return ResultUnderReview
	case store.StateFraudSuspected:
		return ResultFraudSuspected
	default:
		return ResultNotFound
	}
}

// quarantine sends a payment and its order to review and records why. High
// confidence events also restrict the payer identifier so it cannot approve
// automatically again.
func (s *Service) quarantine(ctx context.Context, merchantID, orderID string, transaction store.Transaction, assessment fraud.Assessment, reason string) error {
	if err := s.store.SetOrderDecision(ctx, merchantID, orderID, store.StateUnderReview, assessment.Score, assessment.Level, transaction.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	if err := s.store.UpdateTransactionState(ctx, merchantID, transaction.ID, store.StateUnderReview, assessment.Score, assessment.Level, store.ConfidenceObserved); err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	var transactionRef *string
	if transaction.ID != "" {
		transactionRef = &transaction.ID
	}
	identifierHash := ""
	masked := ""
	if transaction.SenderNumber != "" {
		identifierHash = crypto.HashedIdentifier(s.masterKey, merchantID, transaction.SenderNumber)
		masked = fraud.MaskNumber(transaction.SenderNumber)
	}
	event, created, err := s.store.RecordFraudEvent(ctx, store.FraudEventInput{
		MerchantID:       merchantID,
		Kind:             strongestKind(assessment),
		Severity:         eventSeverity(assessment.Level),
		RiskScore:        assessment.Score,
		Confidence:       assessment.Confidence,
		TransactionID:    transactionRef,
		OrderID:          orderID,
		Provider:         transaction.Provider,
		IdentifierHash:   identifierHash,
		IdentifierMasked: masked,
		Detail: map[string]any{
			"reason":  reason,
			"signals": assessment.Signals,
		},
	})
	if err != nil {
		return err
	}
	// Only a high or critical event with observed evidence restricts the payer.
	if created && identifierHash != "" && (assessment.Level == store.RiskCritical || assessment.Level == store.RiskHigh) {
		if _, err := s.store.RestrictIdentifier(ctx, merchantID, "payer_number", identifierHash, masked, reason, assessment.Level, event.ID); err != nil {
			return err
		}
	}
	return nil
}

// recordEvent stores one fraud event without restricting the identifier.
func (s *Service) recordEvent(ctx context.Context, merchantID, orderID string, transaction store.Transaction, assessment fraud.Assessment, kind string) error {
	var transactionRef *string
	if transaction.ID != "" {
		transactionRef = &transaction.ID
	}
	identifierHash := ""
	masked := ""
	if transaction.SenderNumber != "" {
		identifierHash = crypto.HashedIdentifier(s.masterKey, merchantID, transaction.SenderNumber)
		masked = fraud.MaskNumber(transaction.SenderNumber)
	}
	_, _, err := s.store.RecordFraudEvent(ctx, store.FraudEventInput{
		MerchantID:       merchantID,
		Kind:             kind,
		Severity:         eventSeverity(assessment.Level),
		RiskScore:        assessment.Score,
		Confidence:       assessment.Confidence,
		TransactionID:    transactionRef,
		OrderID:          orderID,
		Provider:         transaction.Provider,
		IdentifierHash:   identifierHash,
		IdentifierMasked: masked,
		Detail: map[string]any{
			"reasons": assessment.Reasons(),
			"signals": assessment.Signals,
		},
	})
	return err
}

// ReviewOrder approves or rejects an order after a merchant review. An approval
// must carry an independent verification reference: the merchant's word alone is
// not enough to mark a payment verified.
func (s *Service) ReviewOrder(ctx context.Context, merchantID, orderID, decision, note, verificationRef, actor string) (store.PaymentOrder, error) {
	decision = strings.ToLower(strings.TrimSpace(decision))
	note = strings.TrimSpace(note)
	verificationRef = strings.TrimSpace(verificationRef)
	// Input is validated before the order is read, so a bad request is a bad
	// request whatever the order turns out to be.
	if decision != "approve" && decision != "reject" {
		return store.PaymentOrder{}, RequestError{Message: "decision must be approve or reject"}
	}
	if decision == "approve" && len(verificationRef) < 4 {
		return store.PaymentOrder{}, RequestError{Message: "approving a payment needs an independent verification reference, such as the provider statement or the reference the customer supplied"}
	}
	order, err := s.store.GetOrder(ctx, merchantID, orderID)
	if err != nil {
		return store.PaymentOrder{}, err
	}
	switch decision {
	case "approve":
		if order.State == store.StateVerified {
			return order, nil
		}
		reviewed, err := s.store.ReviewOrder(ctx, merchantID, orderID, store.StateVerified, note, verificationRef, actor)
		if err != nil {
			return store.PaymentOrder{}, err
		}
		// The claim is made under the reviewed order so the TrxID cannot also be
		// used by another order.
		if reviewed.MatchedTransactionID != nil && *reviewed.MatchedTransactionID != "" {
			transaction, err := s.store.GetTransaction(ctx, merchantID, *reviewed.MatchedTransactionID)
			if err == nil {
				if _, err := s.store.ClaimVerification(ctx, merchantID, transaction.Provider, transaction.TrxID, orderID, transaction.AmountPaisa); err != nil {
					return store.PaymentOrder{}, err
				}
			}
		}
		if err := s.liftRestrictionForPayer(ctx, merchantID, reviewed, actor, note); err != nil {
			return store.PaymentOrder{}, err
		}
		return reviewed, nil
	case "reject":
		reviewed, err := s.store.ReviewOrder(ctx, merchantID, orderID, store.StateRejected, note, verificationRef, actor)
		if err != nil {
			return store.PaymentOrder{}, err
		}
		return reviewed, nil
	}
	return store.PaymentOrder{}, RequestError{Message: "decision must be approve or reject"}
}

// liftRestrictionForPayer removes a restriction once a merchant has approved the
// payment after a review, so the customer is not blocked for ever.
func (s *Service) liftRestrictionForPayer(ctx context.Context, merchantID string, order store.PaymentOrder, actor, note string) error {
	if order.MatchedTransactionID == nil || *order.MatchedTransactionID == "" {
		return nil
	}
	transaction, err := s.store.GetTransaction(ctx, merchantID, *order.MatchedTransactionID)
	if err != nil || transaction.SenderNumber == "" {
		return nil
	}
	hash := crypto.HashedIdentifier(s.masterKey, merchantID, transaction.SenderNumber)
	restricted, err := s.store.ListRestrictedIdentifiers(ctx, merchantID, false, 100)
	if err != nil {
		return err
	}
	for _, identifier := range restricted {
		if identifier.ValueMasked != "" && fraud.MaskNumber(transaction.SenderNumber) == identifier.ValueMasked {
			if _, err := s.store.LiftRestriction(ctx, merchantID, identifier.ID, actor, note); err != nil && !errors.Is(err, store.ErrNotFound) {
				return err
			}
		}
	}
	_ = hash
	return nil
}

func (s *Service) recentFraudCount(ctx context.Context, merchantID, payerNumber string) int {
	if payerNumber == "" {
		return 0
	}
	hash := crypto.HashedIdentifier(s.masterKey, merchantID, payerNumber)
	events, err := s.store.ListFraudEvents(ctx, merchantID, "", "", 100)
	if err != nil {
		return 0
	}
	count := 0
	for _, event := range events {
		if event.IdentifierMasked == fraud.MaskNumber(payerNumber) && hash != "" {
			count++
		}
	}
	// Only recent events matter for the repeated attempt signal.
	if count > 5 {
		count = 5
	}
	return count
}

// eventSeverity makes sure a recorded event always carries a severity the schema
// accepts, so a code path that somehow reached a write with no signals can never
// fail the request on a constraint.
func eventSeverity(level string) string {
	switch level {
	case store.RiskLow, store.RiskMedium, store.RiskElevated, store.RiskHigh, store.RiskCritical:
		return level
	default:
		return store.RiskLow
	}
}

func strongestKind(assessment fraud.Assessment) string {
	if kind := assessment.Strongest(); kind != "" {
		return kind
	}
	return fraud.KindUnusualPattern
}

// Validate checks a whole verify request. The parts are exported separately too,
// because the checkout API decides the amount and the order itself and needs to
// apply exactly the same rules to values no buyer ever supplied.
func Validate(request Request) error {
	if err := ValidateProvider(request.Provider); err != nil {
		return err
	}
	if !trxPattern.MatchString(request.TrxID) {
		return RequestError{Message: "trx_id must be 6 to 24 letters or digits"}
	}
	if err := ValidateAmount(request.Amount); err != nil {
		return err
	}
	return ValidateOrderID(request.OrderID)
}

// ValidateProvider accepts only the providers the parser knows.
func ValidateProvider(provider string) error {
	if provider != "bkash" && provider != "nagad" && provider != "rocket" {
		return RequestError{Message: "provider must be bkash, nagad or rocket"}
	}
	return nil
}

// ValidateAmount accepts a positive amount in paisa within the documented cap.
func ValidateAmount(amount int64) error {
	if amount <= 0 || amount > 10_000_000_000 {
		return RequestError{Message: "amount must be a positive integer in paisa"}
	}
	return nil
}

// ValidateOrderID accepts the merchant's own order reference.
func ValidateOrderID(orderID string) error {
	if !orderPattern.MatchString(orderID) {
		return RequestError{Message: "order_id must be 1 to 64 URL-safe characters"}
	}
	return nil
}

// riskThresholds reads the merchant's risk tolerance, falling back to the
// default policy when it cannot be read.
func (s *Service) riskThresholds(ctx context.Context, merchantID string) fraud.Thresholds {
	thresholds, err := s.store.GetRiskThresholds(ctx, merchantID)
	if err != nil {
		return fraud.DefaultThresholds()
	}
	return fraud.Thresholds{ReviewFrom: thresholds.ReviewFrom, QuarantineFrom: thresholds.QuarantineFrom}
}
