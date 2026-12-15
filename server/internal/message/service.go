package message

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/crypto"
	"paylix/server/internal/fraud"
	"paylix/server/internal/parser"
	"paylix/server/internal/store"
)

var (
	ErrSenderNotAllowed  = errors.New("sender is not allowed")
	ErrSensitiveMessage  = errors.New("message looks like an OTP or PIN and was dropped")
	ErrProviderDisabled  = errors.New("provider is not enabled")
	ErrSenderProviderGap = errors.New("the trusted address does not belong to the provider of this message")
)

type Service struct {
	store     *store.Store
	encryptor *crypto.Encryptor
	masterKey []byte
	retention time.Duration
}

// Receipt tells the phone exactly what the server decided, so the app can show
// the state rather than guessing from an HTTP status.
type Receipt struct {
	MessageID     string   `json:"message_id,omitempty"`
	Status        string   `json:"status"`
	State         string   `json:"state"`
	RiskLevel     string   `json:"risk_level"`
	RiskScore     int      `json:"risk_score"`
	Confidence    string   `json:"confidence"`
	TransactionID string   `json:"transaction_id,omitempty"`
	EvidenceID    string   `json:"evidence_id,omitempty"`
	Reasons       []string `json:"reasons,omitempty"`
}

func NewService(st *store.Store, encryptor *crypto.Encryptor, masterKey []byte, retentionDays int) *Service {
	return &Service{
		store:     st,
		encryptor: encryptor,
		masterKey: masterKey,
		retention: time.Duration(retentionDays) * 24 * time.Hour,
	}
}

// Receive records one SMS claim from a paired device.
func (s *Service) Receive(ctx context.Context, merchantID, deviceID string, configVersion int, provider, senderAddress, body string, receivedAt time.Time) (Receipt, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	senderAddress = strings.TrimSpace(senderAddress)

	enabled, err := s.store.ProviderEnabled(ctx, provider)
	if err != nil {
		return Receipt{}, fmt.Errorf("check provider: %w", err)
	}
	if !enabled {
		return Receipt{}, ErrProviderDisabled
	}
	if !parser.IsSupported(provider) {
		return Receipt{}, ErrProviderDisabled
	}

	// Trust is resolved from the real originating address, never from the text.
	trustedRows, err := s.store.TrustedSendersByAddress(ctx, merchantID, senderAddress)
	if err != nil {
		return Receipt{}, fmt.Errorf("check sender: %w", err)
	}
	senderTrusted := false
	addressProviderMatch := false
	for _, row := range trustedRows {
		if strings.EqualFold(row.Provider, provider) {
			senderTrusted = true
			addressProviderMatch = true
			break
		}
	}
	if len(trustedRows) > 0 && !senderTrusted {
		// The address is trusted, but for a different provider.
		addressProviderMatch = false
	}

	// A message from an address that is not trusted is never processed. Its text
	// is not stored: only the fact that it was rejected is recorded.
	if !senderTrusted {
		receipt, err := s.rejectUntrustedSender(ctx, merchantID, deviceID, configVersion, provider, senderAddress, receivedAt)
		if err != nil {
			return Receipt{}, err
		}
		return receipt, ErrSenderNotAllowed
	}

	extracted, parseErr := parser.Parse(provider, body, receivedAt)
	if errors.Is(parseErr, parser.ErrSensitive) {
		return Receipt{}, ErrSensitiveMessage
	}
	if errors.Is(parseErr, parser.ErrUnknownProvider) {
		return Receipt{}, ErrProviderDisabled
	}

	catalog, err := s.store.GetProvider(ctx, provider)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return Receipt{}, fmt.Errorf("read provider: %w", err)
	}

	structured := false
	var input *store.TransactionInput
	parseStatus := "unparsed"
	rejection := ""
	if parseErr == nil {
		if amountErr := parser.ValidateAmount(extracted.AmountPaisa, catalog.MinAmountPaisa, catalog.MaxAmountPaisa); amountErr != nil {
			parseErr = parser.ErrUnrecognized
			rejection = "The amount is outside the configured range for this provider."
		} else {
			structured = true
			parseStatus = "parsed"
			input = &store.TransactionInput{
				Provider:     provider,
				TrxID:        extracted.TrxID,
				AmountPaisa:  extracted.AmountPaisa,
				SenderNumber: extracted.SenderNumber,
				Reference:    extracted.Reference,
				OccurredAt:   extracted.OccurredAt,
			}
		}
	}
	if parseErr != nil && !errors.Is(parseErr, parser.ErrNotReceived) && !errors.Is(parseErr, parser.ErrUnrecognized) {
		return Receipt{}, fmt.Errorf("parse message: %w", parseErr)
	}
	if parseStatus == "unparsed" && rejection == "" {
		if errors.Is(parseErr, parser.ErrNotReceived) {
			rejection = "The message is not a received payment message."
		} else {
			rejection = "The message could not be read as a complete payment."
		}
	}

	fingerprint := ""
	if input != nil {
		// The fingerprint identifies the payment, not the upload. When the message
		// carried no date of its own, occurred_at is the moment the device reported
		// it, which differs on every retry; the phone retrying an upload is normal
		// operation, so leaving that clock in the fingerprint made an identical
		// retry look like a second, different payment whenever it crossed a second
		// boundary. The time is part of the identity only when the message itself
		// stated it, in which case the same text always gives the same instant.
		fingerprintAt := input.OccurredAt
		if extracted.TimestampSource != parser.TimestampFromMessage {
			fingerprintAt = time.Time{}
		}
		fingerprint = fraud.Fingerprint(input.Provider, senderAddress, input.TrxID, input.AmountPaisa,
			input.SenderNumber, fingerprintAt, input.Reference)
		input.Fingerprint = fingerprint
	}

	assessment := fraud.Evaluate(fraud.Input{
		SenderTrusted:           senderTrusted,
		AddressProviderMatch:    addressProviderMatch,
		ParseStatus:             parseStatus,
		Structured:              structured,
		DeviceSignatureVerified: true,
		DeviceKnown:             true,
		Thresholds:              s.riskThresholds(ctx, merchantID),
	})
	if input != nil {
		if reused, err := s.store.FindFingerprintAnywhere(ctx, fingerprint, merchantID); err == nil && reused {
			assessment = fraud.Evaluate(fraud.Input{
				SenderTrusted: senderTrusted, AddressProviderMatch: addressProviderMatch,
				ParseStatus: parseStatus, Structured: structured, CrossMerchantReuse: true,
				DeviceSignatureVerified: true, DeviceKnown: true,
				Thresholds: s.riskThresholds(ctx, merchantID),
			})
		}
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
		Status:       parseStatus,
		ReceivedAt:   receivedAt.UTC(),
		DeleteAfter:  time.Now().UTC().Add(s.retention),
	}
	if input != nil {
		input.State = store.StateSMSReceived
		input.RiskScore = assessment.Score
		input.RiskLevel = assessment.Level
		input.Confidence = assessment.Confidence
	}
	transactionID, transactionCreated, err := s.store.SaveMessage(ctx, record, input)
	if err != nil {
		return Receipt{}, fmt.Errorf("save message: %w", err)
	}

	state := store.StateSMSReceived
	if !structured {
		state = store.StateValidationPending
	}
	if assessment.Decision == fraud.DecisionQuarantine {
		state = store.StateFraudSuspected
	} else if assessment.Decision == fraud.DecisionReview {
		state = store.StateUnderReview
	}

	evidence, evidenceCreated, err := s.store.SaveEvidence(ctx, store.EvidenceInput{
		ID:                      uuid.NewString(),
		MerchantID:              merchantID,
		DeviceID:                deviceID,
		MessageID:               record.ID,
		Provider:                provider,
		SenderAddress:           senderAddress,
		TrxID:                   trxIDOf(input),
		AmountPaisa:             amountOf(input),
		PayerNumber:             payerOf(input),
		Reference:               referenceOf(input),
		OccurredAt:              occurredAtOf(input, receivedAt),
		ReceivedAt:              receivedAt.UTC(),
		Fingerprint:             fingerprint,
		ConfigVersion:           configVersion,
		DeviceSignatureVerified: true,
		SenderTrusted:           true,
		AddressProviderMatch:    addressProviderMatch,
		ParseStatus:             parseStatus,
		RejectionReason:         rejection,
		RiskScore:               assessment.Score,
		RiskLevel:               assessment.Level,
		Confidence:              assessment.Confidence,
		State:                   state,
		DeleteAfter:             time.Now().UTC().Add(s.retention),
	})
	if err != nil {
		return Receipt{}, fmt.Errorf("save evidence: %w", err)
	}

	// An identical claim was already recorded: this is the phone retrying an
	// upload, which is normal, not fraud. Return what was already decided and
	// change nothing.
	if !evidenceCreated {
		return Receipt{
			MessageID:     record.ID,
			Status:        evidence.ParseStatus,
			State:         evidence.State,
			RiskLevel:     evidence.RiskLevel,
			RiskScore:     evidence.RiskScore,
			Confidence:    evidence.Confidence,
			TransactionID: transactionID,
			EvidenceID:    evidence.ID,
		}, nil
	}

	// The transaction ID already existed, but this message is not an identical
	// repeat: the same payment is being claimed with different content.
	if input != nil && !transactionCreated {
		assessment = fraud.Evaluate(fraud.Input{
			SenderTrusted: senderTrusted, AddressProviderMatch: addressProviderMatch,
			ParseStatus: parseStatus, Structured: structured, DuplicateFingerprint: true,
			DeviceSignatureVerified: true, DeviceKnown: true,
			Thresholds: s.riskThresholds(ctx, merchantID),
		})
		state = store.StateFraudSuspected
	}

	if transactionID != "" {
		if err := s.store.UpdateTransactionState(ctx, merchantID, transactionID, state, assessment.Score, assessment.Level, assessment.Confidence); err != nil && !errors.Is(err, store.ErrNotFound) {
			return Receipt{}, fmt.Errorf("update transaction state: %w", err)
		}
		if err := s.store.AttachEvidenceTransaction(ctx, evidence.ID, transactionID); err != nil {
			return Receipt{}, fmt.Errorf("link evidence: %w", err)
		}
	}
	if err := s.store.UpdateEvidenceDecision(ctx, evidence.ID, state, assessment.Level, assessment.Confidence, rejection, assessment.Score); err != nil {
		return Receipt{}, fmt.Errorf("update evidence: %w", err)
	}
	if err := s.raiseEvents(ctx, merchantID, transactionID, evidence, input, assessment); err != nil {
		return Receipt{}, err
	}

	return Receipt{
		MessageID:     record.ID,
		Status:        parseStatus,
		State:         state,
		RiskLevel:     assessment.Level,
		RiskScore:     assessment.Score,
		Confidence:    assessment.Confidence,
		TransactionID: transactionID,
		EvidenceID:    evidence.ID,
		Reasons:       assessment.Reasons(),
	}, nil
}

// rejectUntrustedSender records the rejection without keeping the message text.
// The merchant can see that an attempt was made and why it was refused.
func (s *Service) rejectUntrustedSender(ctx context.Context, merchantID, deviceID string, configVersion int, provider, senderAddress string, receivedAt time.Time) (Receipt, error) {
	assessment := fraud.Evaluate(fraud.Input{
		SenderTrusted: false, ParseStatus: "rejected", Structured: false,
		DeviceSignatureVerified: true, DeviceKnown: true,
		Thresholds: s.riskThresholds(ctx, merchantID),
	})
	evidence, _, err := s.store.SaveEvidence(ctx, store.EvidenceInput{
		ID:                      uuid.NewString(),
		MerchantID:              merchantID,
		DeviceID:                deviceID,
		Provider:                provider,
		SenderAddress:           senderAddress,
		ReceivedAt:              receivedAt.UTC(),
		ConfigVersion:           configVersion,
		DeviceSignatureVerified: true,
		SenderTrusted:           false,
		AddressProviderMatch:    false,
		ParseStatus:             "rejected",
		RejectionReason:         "The sender address is not in the trusted sender list.",
		RiskScore:               assessment.Score,
		RiskLevel:               assessment.Level,
		Confidence:              assessment.Confidence,
		State:                   store.StateSenderRejected,
		DeleteAfter:             time.Now().UTC().Add(s.retention),
	})
	if err != nil {
		return Receipt{}, fmt.Errorf("save rejected evidence: %w", err)
	}
	identifierHash := crypto.HashedIdentifier(s.masterKey, merchantID, senderAddress)
	masked := fraud.MaskNumber(senderAddress)
	if _, _, err := s.store.RecordFraudEvent(ctx, store.FraudEventInput{
		MerchantID:       merchantID,
		Kind:             fraud.KindUntrustedSender,
		Severity:         assessment.Level,
		RiskScore:        assessment.Score,
		Confidence:       assessment.Confidence,
		EvidenceID:       &evidence.ID,
		Provider:         provider,
		IdentifierHash:   identifierHash,
		IdentifierMasked: masked,
		Detail: map[string]any{
			"reason":         "A payment message arrived from an address that is not trusted.",
			"sender_address": masked,
		},
	}); err != nil {
		return Receipt{}, err
	}
	return Receipt{
		Status:     "rejected",
		State:      store.StateSenderRejected,
		RiskLevel:  assessment.Level,
		RiskScore:  assessment.Score,
		Confidence: assessment.Confidence,
		EvidenceID: evidence.ID,
		Reasons:    assessment.Reasons(),
	}, nil
}

func (s *Service) raiseEvents(ctx context.Context, merchantID, transactionID string, evidence store.Evidence, input *store.TransactionInput, assessment fraud.Assessment) error {
	for _, signal := range assessment.Signals {
		var identifierHash, masked string
		if input != nil && input.SenderNumber != "" {
			identifierHash = crypto.HashedIdentifier(s.masterKey, merchantID, input.SenderNumber)
			masked = fraud.MaskNumber(input.SenderNumber)
		}
		detail := map[string]any{"reason": signal.Reason, "signal": signal.Kind}
		if masked != "" {
			detail["payer_number"] = masked
		}
		var transactionRef *string
		if transactionID != "" {
			transactionRef = &transactionID
		}
		evidenceRef := evidence.ID
		if _, _, err := s.store.RecordFraudEvent(ctx, store.FraudEventInput{
			MerchantID:       merchantID,
			Kind:             signal.Kind,
			Severity:         signal.Severity,
			RiskScore:        signal.Score,
			Confidence:       signal.Confidence,
			TransactionID:    transactionRef,
			EvidenceID:       &evidenceRef,
			Provider:         evidence.Provider,
			IdentifierHash:   identifierHash,
			IdentifierMasked: masked,
			Detail:           detail,
		}); err != nil {
			return fmt.Errorf("record fraud event: %w", err)
		}
	}
	return nil
}

func trxIDOf(input *store.TransactionInput) string {
	if input == nil {
		return ""
	}
	return input.TrxID
}

func amountOf(input *store.TransactionInput) int64 {
	if input == nil {
		return 0
	}
	return input.AmountPaisa
}

func payerOf(input *store.TransactionInput) string {
	if input == nil {
		return ""
	}
	return input.SenderNumber
}

func referenceOf(input *store.TransactionInput) string {
	if input == nil {
		return ""
	}
	return input.Reference
}

func occurredAtOf(input *store.TransactionInput, fallback time.Time) time.Time {
	if input == nil {
		return fallback.UTC()
	}
	return input.OccurredAt.UTC()
}

// riskThresholds reads the merchant's risk tolerance. A read failure falls back
// to the default policy, because a database hiccup must not silently make every
// payment allowed or every payment quarantined.
func (s *Service) riskThresholds(ctx context.Context, merchantID string) fraud.Thresholds {
	thresholds, err := s.store.GetRiskThresholds(ctx, merchantID)
	if err != nil {
		return fraud.DefaultThresholds()
	}
	return fraud.Thresholds{ReviewFrom: thresholds.ReviewFrom, QuarantineFrom: thresholds.QuarantineFrom}
}
