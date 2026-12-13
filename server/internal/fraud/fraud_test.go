package fraud

import (
	"strings"
	"testing"
	"time"
)

func TestFingerprintIsStableAndDistinct(t *testing.T) {
	at := time.Date(2026, 12, 10, 7, 15, 0, 0, time.UTC)
	first := Fingerprint("bkash", "bKash", "DLA7MUXGRT", 406000, "01779469204", at, "leh gorib")
	// Case and spacing in the address and reference must not change identity.
	second := Fingerprint("BKASH", "  bKash ", "dla7muxgrt", 406000, "0177 946 9204", at, "  Leh   Gorib ")
	if first != second {
		t.Fatal("fingerprint is not stable across formatting differences")
	}
	changes := map[string]string{
		"amount":    Fingerprint("bkash", "bKash", "DLA7MUXGRT", 406001, "01779469204", at, "leh gorib"),
		"trx":       Fingerprint("bkash", "bKash", "DLA7MUXGRS", 406000, "01779469204", at, "leh gorib"),
		"payer":     Fingerprint("bkash", "bKash", "DLA7MUXGRT", 406000, "01779469205", at, "leh gorib"),
		"provider":  Fingerprint("nagad", "bKash", "DLA7MUXGRT", 406000, "01779469204", at, "leh gorib"),
		"time":      Fingerprint("bkash", "bKash", "DLA7MUXGRT", 406000, "01779469204", at.Add(time.Minute), "leh gorib"),
		"reference": Fingerprint("bkash", "bKash", "DLA7MUXGRT", 406000, "01779469204", at, "other"),
	}
	for name, value := range changes {
		if value == first {
			t.Fatalf("changing %s did not change the fingerprint", name)
		}
	}
}

// The attack in the brief: a real looking body from a personal number. The
// sender is not trusted, so nothing else can save it.
func TestUntrustedSenderIsCritical(t *testing.T) {
	assessment := Evaluate(Input{
		SenderTrusted: false, AddressProviderMatch: false,
		ParseStatus: "parsed", Structured: true,
		DeviceSignatureVerified: true,
	})
	if assessment.Level != LevelCritical {
		t.Fatalf("level = %s, want critical", assessment.Level)
	}
	if assessment.Decision != DecisionQuarantine {
		t.Fatalf("decision = %s, want quarantine", assessment.Decision)
	}
	if !assessment.Has(KindUntrustedSender) {
		t.Fatal("untrusted sender signal missing")
	}
	if assessment.Confidence != "observed" {
		t.Fatalf("confidence = %s, want observed", assessment.Confidence)
	}
	if len(assessment.Reasons()) == 0 {
		t.Fatal("no reason was given for the merchant to read")
	}
}

func TestCleanPaymentIsAllowed(t *testing.T) {
	assessment := Evaluate(Input{
		SenderTrusted: true, AddressProviderMatch: true,
		ParseStatus: "parsed", Structured: true,
		OrderAvailable: true, OrderExpectedAmount: 406000, AmountPaisa: 406000,
		OrderReference: "order-8", Reference: "order-8",
		DeviceSignatureVerified: true, DeviceKnown: true,
	})
	if assessment.Decision != DecisionAllow {
		t.Fatalf("decision = %s, want allow (signals %#v)", assessment.Decision, assessment.Signals)
	}
	if assessment.Level != LevelNone || assessment.Score != 0 {
		t.Fatalf("level = %s score = %d, want none and 0", assessment.Level, assessment.Score)
	}
}

func TestDuplicateFingerprintIsCriticalAndQuarantined(t *testing.T) {
	assessment := Evaluate(Input{
		SenderTrusted: true, AddressProviderMatch: true,
		ParseStatus: "parsed", Structured: true, DuplicateFingerprint: true,
		OrderAvailable: true, OrderExpectedAmount: 406000, AmountPaisa: 406000,
		DeviceSignatureVerified: true, DeviceKnown: true,
	})
	if !assessment.Has(KindDuplicateTransaction) || assessment.Decision != DecisionQuarantine {
		t.Fatalf("duplicate was not quarantined: %#v", assessment)
	}
}

func TestCrossMerchantReuseIsCritical(t *testing.T) {
	assessment := Evaluate(Input{
		SenderTrusted: true, AddressProviderMatch: true,
		ParseStatus: "parsed", Structured: true, CrossMerchantReuse: true,
		DeviceSignatureVerified: true, DeviceKnown: true,
	})
	if !assessment.Has(KindCrossMerchantReuse) || assessment.Level != LevelCritical {
		t.Fatalf("cross merchant reuse not critical: %#v", assessment)
	}
}

func TestAmountMismatchAndBadReferenceGoToReview(t *testing.T) {
	assessment := Evaluate(Input{
		SenderTrusted: true, AddressProviderMatch: true,
		ParseStatus: "parsed", Structured: true,
		OrderAvailable: true, OrderExpectedAmount: 50000, AmountPaisa: 100000,
		OrderReference: "order-8", Reference: "something-else",
		DeviceSignatureVerified: true, DeviceKnown: true,
	})
	if !assessment.Has(KindAmountMismatch) || !assessment.Has(KindInvalidReference) {
		t.Fatalf("expected amount and reference signals: %#v", assessment.Signals)
	}
	if assessment.Level != LevelHigh {
		t.Fatalf("level = %s, want high", assessment.Level)
	}
	if assessment.Decision != DecisionQuarantine {
		t.Fatalf("decision = %s, want quarantine for a high observed mismatch", assessment.Decision)
	}
}

func TestRestrictedIdentifierBlocksAutomaticApproval(t *testing.T) {
	assessment := Evaluate(Input{
		SenderTrusted: true, AddressProviderMatch: true,
		ParseStatus: "parsed", Structured: true, IdentifierRestricted: true,
		OrderAvailable: true, OrderExpectedAmount: 50000, AmountPaisa: 50000,
		DeviceSignatureVerified: true, DeviceKnown: true,
	})
	if !assessment.Has(KindRestrictedIdentifier) {
		t.Fatal("restricted identifier signal missing")
	}
	if assessment.Decision == DecisionAllow {
		t.Fatal("a restricted payer was allowed automatically")
	}
}

// A weak signal on its own must not permanently block an innocent customer.
func TestSingleWeakSignalDoesNotQuarantine(t *testing.T) {
	assessment := Evaluate(Input{
		SenderTrusted: true, AddressProviderMatch: true,
		ParseStatus: "parsed", Structured: true, RecentFraudEvents: 1,
		OrderAvailable: true, OrderExpectedAmount: 50000, AmountPaisa: 50000,
		DeviceSignatureVerified: true, DeviceKnown: true,
	})
	if assessment.Level != LevelMedium {
		t.Fatalf("level = %s, want medium", assessment.Level)
	}
	if assessment.Decision != DecisionReview {
		t.Fatalf("decision = %s, want review not quarantine", assessment.Decision)
	}
	if assessment.Confidence != confidenceInferred {
		t.Fatalf("confidence = %s, want inferred", assessment.Confidence)
	}
}

func TestUnstructuredMessageIsHigh(t *testing.T) {
	assessment := Evaluate(Input{
		SenderTrusted: true, AddressProviderMatch: true,
		ParseStatus: "unparsed", Structured: false,
		DeviceSignatureVerified: true, DeviceKnown: true,
	})
	if !assessment.Has(KindInvalidFormat) || assessment.Decision == DecisionAllow {
		t.Fatalf("an unreadable message was allowed: %#v", assessment)
	}
}

func TestUnverifiedDeviceSignatureIsElevated(t *testing.T) {
	assessment := Evaluate(Input{
		SenderTrusted: true, AddressProviderMatch: true,
		ParseStatus: "parsed", Structured: true,
		OrderAvailable: true, OrderExpectedAmount: 100, AmountPaisa: 100,
		DeviceSignatureVerified: false,
	})
	if !assessment.Has(KindDeviceIntegrity) {
		t.Fatal("device integrity signal missing")
	}
	// The brief grades a device integrity warning as elevated.
	if assessment.Level != LevelElevated {
		t.Fatalf("level = %s, want elevated", assessment.Level)
	}
	if assessment.Decision != DecisionReview {
		t.Fatalf("decision = %s, want review", assessment.Decision)
	}
}

func TestReferenceMatching(t *testing.T) {
	cases := []struct {
		order, message string
		want           bool
	}{
		{"order-8", "order-8", true},
		{"ORDER-8", " order-8 ", true},
		{"order-8", "payment for order-8", true},
		{"order-8", "order-9", false},
		// Nothing to compare is not a mismatch: a message without a reference must
		// not block an innocent customer.
		{"order-8", "", true},
		{"", "anything", true},
		{"", "", true},
	}
	for _, item := range cases {
		if got := referenceMatches(item.order, item.message); got != item.want {
			t.Fatalf("referenceMatches(%q, %q) = %v, want %v", item.order, item.message, got, item.want)
		}
	}
}

func TestMaskNumber(t *testing.T) {
	if got := MaskNumber("01779469204"); got != "0177*****04" {
		t.Fatalf("mask = %s", got)
	}
	if !strings.Contains(MaskNumber("01779469204"), "*") {
		t.Fatal("masked number exposed the full number")
	}
}
