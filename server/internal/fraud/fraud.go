









package fraud

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)







const (
	KindUntrustedSender      = "untrusted_sender"
	KindDuplicateTransaction = "duplicate_transaction"
	KindCrossMerchantReuse   = "cross_merchant_reuse"
	KindInvalidFormat        = "invalid_format"
	KindAmountMismatch       = "amount_mismatch"
	KindRepeatedSuspicious   = "repeated_suspicious"
	KindDeviceIntegrity      = "device_integrity"
	KindUnusualPattern       = "unusual_pattern"
	KindRestrictedIdentifier = "restricted_identifier"
)


const (
	LevelNone     = "none"
	LevelLow      = "low"
	LevelMedium   = "medium"
	LevelElevated = "elevated"
	LevelHigh     = "high"
	LevelCritical = "critical"
)




const RuleVersion = "risk-v1"


const (
	DecisionAllow      = "allow"
	DecisionReview     = "review"
	DecisionQuarantine = "quarantine"
)





type Thresholds struct {
	ReviewFrom     string `json:"review_from"`
	QuarantineFrom string `json:"quarantine_from"`
}

func DefaultThresholds() Thresholds {
	return Thresholds{ReviewFrom: LevelLow, QuarantineFrom: LevelHigh}
}





func ValidThresholds(t Thresholds) bool {
	review := severityRank(t.ReviewFrom)
	quarantine := severityRank(t.QuarantineFrom)
	if t.ReviewFrom != LevelLow && t.ReviewFrom != LevelMedium && t.ReviewFrom != LevelElevated && t.ReviewFrom != LevelHigh {
		return false
	}
	if t.QuarantineFrom != LevelMedium && t.QuarantineFrom != LevelElevated && t.QuarantineFrom != LevelHigh && t.QuarantineFrom != LevelCritical {
		return false
	}
	return quarantine > review
}


const (
	confidenceObserved = "observed"
	confidenceDerived  = "derived"
	confidenceInferred = "inferred"
)


type Signal struct {
	Kind       string `json:"kind"`
	Severity   string `json:"severity"`
	Score      int    `json:"score"`
	Confidence string `json:"confidence"`
	Reason     string `json:"reason"`
}


type Assessment struct {
	Signals    []Signal `json:"signals"`
	Score      int      `json:"score"`
	Level      string   `json:"level"`
	Confidence string   `json:"confidence"`
	Decision   string   `json:"decision"`
}


type Input struct {
	
	SenderTrusted        bool
	AddressProviderMatch bool

	
	ParseStatus string 
	Structured  bool   

	
	DuplicateFingerprint bool
	CrossMerchantReuse   bool

	
	
	
	
	
	
	
	
	
	
	OrderAvailable      bool
	OrderExpectedAmount int64
	AmountPaisa         int64

	
	IdentifierRestricted bool

	
	RecentFraudEvents int

	
	DeviceSignatureVerified bool
	DeviceKnown             bool

	
	
	Thresholds Thresholds
}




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


func Evaluate(input Input) Assessment {
	signals := make([]Signal, 0, 4)

	if !input.SenderTrusted {
		signals = append(signals, Signal{
			Kind: KindUntrustedSender, Severity: LevelCritical, Score: 60, Confidence: confidenceObserved,
			Reason: "The message came from an address that is not in the trusted sender list.",
		})
	} else if !input.AddressProviderMatch {
		
		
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
	thresholds := input.Thresholds
	if thresholds.ReviewFrom == "" {
		thresholds.ReviewFrom = LevelLow
	}
	if thresholds.QuarantineFrom == "" {
		thresholds.QuarantineFrom = LevelHigh
	}
	assessment.Decision = decide(assessment.Level, thresholds)
	return assessment
}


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

func decide(level string, thresholds Thresholds) string {
	rank := severityRank(level)
	if rank > 0 && rank >= severityRank(thresholds.QuarantineFrom) {
		return DecisionQuarantine
	}
	if rank > 0 && rank >= severityRank(thresholds.ReviewFrom) {
		return DecisionReview
	}
	return DecisionAllow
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



func MaskNumber(value string) string {
	value = digits(value)
	if len(value) <= 4 {
		return "****"
	}
	return value[:4] + strings.Repeat("*", len(value)-6) + value[len(value)-2:]
}
