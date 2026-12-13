// Package fraud turns observed payment facts into a risk assessment.
//
// Two things are deliberately kept apart:
//
//   - Risk is how serious the situation looks. It is a 0..100 score and a level.
//   - Confidence is how well the situation is actually known: an observed
//     database fact, a derived comparison, or an inference.
//
// A single weak signal never blocks an innocent payer on its own: a low or
// medium level only sends the payment to review.
package fraud

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Signal kinds. These are the values stored in fraud_events.kind.
const (
	KindUntrustedSender      = "untrusted_sender"
	KindDuplicateTransaction = "duplicate_transaction"
	KindCrossMerchantReuse   = "cross_merchant_reuse"
	KindInvalidFormat        = "invalid_format"
	KindAmountMismatch       = "amount_mismatch"
	KindInvalidReference     = "invalid_reference"
	KindRepeatedSuspicious   = "repeated_suspicious"
	KindDeviceIntegrity      = "device_integrity"
	KindUnusualPattern       = "unusual_pattern"
	KindRestrictedIdentifier = "restricted_identifier"
)

// Risk levels, ordered from least to most serious.
const (
	LevelNone     = "none"
	LevelLow      = "low"
	LevelMedium   = "medium"
	LevelElevated = "elevated"
	LevelHigh     = "high"
	LevelCritical = "critical"
)

// Decisions. A payment is only allowed when nothing suspicious was found.
const (
	DecisionAllow      = "allow"
	DecisionReview     = "review"
	DecisionQuarantine = "quarantine"
)

// confidence levels of a single signal
const (
	confidenceObserved = "observed"
	confidenceDerived  = "derived"
	confidenceInferred = "inferred"
)

// Signal is one suspicious observation with the reason a merchant can read.
type Signal struct {
	Kind       string `json:"kind"`
	Severity   string `json:"severity"`
	Score      int    `json:"score"`
	Confidence string `json:"confidence"`
	Reason     string `json:"reason"`
}

// Assessment is the outcome of evaluating one payment.
type Assessment struct {
	Signals    []Signal `json:"signals"`
	Score      int      `json:"score"`
	Level      string   `json:"level"`
	Confidence string   `json:"confidence"`
	Decision   string   `json:"decision"`
}

// Input describes everything the server observed about one payment claim.
type Input struct {
	// Sender trust, resolved on the server from the real originating address.
	SenderTrusted        bool
	AddressProviderMatch bool

	// Provider parse outcome.
	ParseStatus string // parsed | unparsed | rejected
	Structured  bool   // amount, TrxID and payer number were all present

	// Duplicate and reuse facts.
	DuplicateFingerprint bool
	CrossMerchantReuse   bool

	// Order matching facts. OrderAvailable means there is an order intent to
	// compare against, so the amount and reference checks run. It does not mean
	// the values agreed: an available order whose amount differs is exactly the
	// case the amount mismatch signal exists for.
	OrderAvailable      bool
	OrderExpectedAmount int64
	AmountPaisa         int64
	OrderReference      string
	Reference           string

	// Identifier state.
	IdentifierRestricted bool

	// History.
	RecentFraudEvents int

	// Device facts.
	DeviceSignatureVerified bool
	DeviceKnown             bool
}

// Fingerprint is the stable identity of one payment. The same payment submitted
// again always produces the same value, and no two different payments collide in
// practice.
func Fingerprint(provider, senderAddress, trxID string, amountPaisa int64, payerNumber string, occurredAt time.Time, reference string) string {
	parts := []string{
		strings.ToLower(strings.TrimSpace(provider)),
		normalize(senderAddress),
		strings.ToUpper(strings.TrimSpace(trxID)),
		fmt.Sprintf("%d", amountPaisa),
		digits(payerNumber),
		occurredAt.UTC().Format(time.RFC3339),
		normalize(reference),
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:])
}

// Evaluate produces the assessment for one payment claim.
func Evaluate(input Input) Assessment {
	signals := make([]Signal, 0, 4)

	if !input.SenderTrusted {
		signals = append(signals, Signal{
			Kind: KindUntrustedSender, Severity: LevelCritical, Score: 60, Confidence: confidenceObserved,
			Reason: "The message came from an address that is not in the trusted sender list.",
		})
	} else if !input.AddressProviderMatch {
		// The address is trusted, but it is not a known address for the provider
		// the message claims to be from. The message body never decides this.
		signals = append(signals, Signal{
			Kind: KindInvalidFormat, Severity: LevelElevated, Score: 20, Confidence: confidenceDerived,
			Reason: "The trusted sender address is not a known address for the provider of this message.",
		})
	}

	if input.ParseStatus == "unparsed" || (!input.Structured && input.ParseStatus != "rejected") {
		signals = append(signals, Signal{
			Kind: KindInvalidFormat, Severity: LevelHigh, Score: 35, Confidence: confidenceDerived,
			Reason: "The message could not be read as a complete payment: an amount, a transaction ID or the payer number is missing.",
		})
	}

	if input.DuplicateFingerprint {
		signals = append(signals, Signal{
			Kind: KindDuplicateTransaction, Severity: LevelCritical, Score: 55, Confidence: confidenceObserved,
			Reason: "This exact payment was already submitted. The same payment cannot settle two orders.",
		})
	}
	if input.CrossMerchantReuse {
		signals = append(signals, Signal{
			Kind: KindCrossMerchantReuse, Severity: LevelCritical, Score: 60, Confidence: confidenceObserved,
			Reason: "The same payment fingerprint already exists under a different account.",
		})
	}
	if input.IdentifierRestricted {
		signals = append(signals, Signal{
			Kind: KindRestrictedIdentifier, Severity: LevelCritical, Score: 55, Confidence: confidenceObserved,
			Reason: "The payer identifier is restricted after an earlier fraud review, so this payment cannot be approved automatically.",
		})
	}

	if input.OrderAvailable {
		if input.OrderExpectedAmount > 0 && input.AmountPaisa > 0 && input.OrderExpectedAmount != input.AmountPaisa {
			signals = append(signals, Signal{
				Kind: KindAmountMismatch, Severity: LevelHigh, Score: 35, Confidence: confidenceDerived,
				Reason: fmt.Sprintf("The payment is %s but the order expected %s.",
					formatPaisa(input.AmountPaisa), formatPaisa(input.OrderExpectedAmount)),
			})
		}
		if !referenceMatches(input.OrderReference, input.Reference) {
			signals = append(signals, Signal{
				Kind: KindInvalidReference, Severity: LevelHigh, Score: 30, Confidence: confidenceDerived,
				Reason: "The reference in the message does not match the reference on the order.",
			})
		}
	}

	if input.RecentFraudEvents >= 3 {
		signals = append(signals, Signal{
			Kind: KindRepeatedSuspicious, Severity: LevelHigh, Score: 30, Confidence: confidenceObserved,
			Reason: fmt.Sprintf("This payer produced %d suspicious events recently.", input.RecentFraudEvents),
		})
	} else if input.RecentFraudEvents > 0 {
		signals = append(signals, Signal{
			Kind: KindUnusualPattern, Severity: LevelMedium, Score: 12, Confidence: confidenceInferred,
			Reason: "This payer has produced an earlier suspicious event.",
		})
	}

	if !input.DeviceSignatureVerified {
		signals = append(signals, Signal{
			Kind: KindDeviceIntegrity, Severity: LevelElevated, Score: 20, Confidence: confidenceInferred,
			Reason: "The submission could not be tied to a verified device signature.",
		})
	}

	assessment := Assessment{Signals: signals, Decision: DecisionAllow}
	for _, signal := range signals {
		assessment.Score += signal.Score
	}
	if assessment.Score > 100 {
		assessment.Score = 100
	}
	assessment.Level = levelFor(assessment.Score, signals)
	assessment.Confidence = confidenceFor(signals)
	assessment.Decision = decide(assessment.Level, assessment.Confidence)
	return assessment
}

// Reasons returns the readable reasons, strongest first.
func (a Assessment) Reasons() []string {
	sorted := make([]Signal, len(a.Signals))
	copy(sorted, a.Signals)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Score > sorted[j].Score })
	reasons := make([]string, 0, len(sorted))
	for _, signal := range sorted {
		reasons = append(reasons, signal.Reason)
	}
	return reasons
}

// Strongest returns the most serious signal kind, or an empty string.
func (a Assessment) Strongest() string {
	best := ""
	bestScore := -1
	for _, signal := range a.Signals {
		if signal.Score > bestScore {
			best, bestScore = signal.Kind, signal.Score
		}
	}
	return best
}

// Repeated is true when the same kind of event was already recorded, so the
// caller can decide whether to raise another one.
func (a Assessment) Has(kind string) bool {
	for _, signal := range a.Signals {
		if signal.Kind == kind {
			return true
		}
	}
	return false
}

func levelFor(score int, signals []Signal) string {
	level := LevelNone
	switch {
	case score >= 80:
		level = LevelCritical
	case score >= 60:
		level = LevelHigh
	case score >= 40:
		level = LevelElevated
	case score >= 20:
		level = LevelMedium
	case score > 0:
		level = LevelLow
	}
	// The level is never lower than the most serious signal found.
	for _, signal := range signals {
		if severityRank(signal.Severity) > severityRank(level) {
			level = signal.Severity
		}
	}
	return level
}

func confidenceFor(signals []Signal) string {
	if len(signals) == 0 {
		return confidenceObserved
	}
	best := ""
	for _, signal := range signals {
		if confidenceRank(signal.Confidence) > confidenceRank(best) {
			best = signal.Confidence
		}
	}
	return best
}

func decide(level, confidence string) string {
	switch level {
	case LevelCritical:
		return DecisionQuarantine
	case LevelHigh:
		if confidence == confidenceObserved || confidence == confidenceDerived {
			return DecisionQuarantine
		}
		return DecisionReview
	case LevelElevated, LevelMedium:
		return DecisionReview
	case LevelLow:
		return DecisionReview
	default:
		return DecisionAllow
	}
}

func severityRank(level string) int {
	switch level {
	case LevelCritical:
		return 5
	case LevelHigh:
		return 4
	case LevelElevated:
		return 3
	case LevelMedium:
		return 2
	case LevelLow:
		return 1
	default:
		return 0
	}
}

func confidenceRank(confidence string) int {
	switch confidence {
	case confidenceObserved:
		return 3
	case confidenceDerived:
		return 2
	case confidenceInferred:
		return 1
	default:
		return 0
	}
}

// referenceMatches compares the order reference with the reference read from the
// message.
//
// A missing value on either side is not a mismatch: there is simply nothing to
// compare, and inventing a mismatch would block a legitimate customer whose
// message carried no reference. Only two present, different values are a
// signal.
func referenceMatches(orderReference, messageReference string) bool {
	order := normalize(orderReference)
	message := normalize(messageReference)
	if order == "" || message == "" {
		return true
	}
	return strings.Contains(message, order) || strings.Contains(order, message)
}

func normalize(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(value))), " ")
}

func digits(value string) string {
	var builder strings.Builder
	for _, r := range value {
		if r >= '0' && r <= '9' {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func formatPaisa(paisa int64) string {
	return fmt.Sprintf("Tk %d.%02d", paisa/100, paisa%100)
}

// MaskNumber keeps enough of a payer number to recognise it without storing the
// whole number.
func MaskNumber(value string) string {
	value = digits(value)
	if len(value) <= 4 {
		return "****"
	}
	return value[:4] + strings.Repeat("*", len(value)-6) + value[len(value)-2:]
}
