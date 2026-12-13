package parser

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func readSample(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestParseBkash(t *testing.T) {
	receivedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	result, err := Parse("bkash", readSample(t, "bkash_received.txt"), receivedAt)
	if err != nil {
		t.Fatal(err)
	}
	if result.AmountPaisa != 125000 {
		t.Fatalf("amount = %d", result.AmountPaisa)
	}
	if result.TrxID != "FAKE12345A" {
		t.Fatalf("trx id = %s", result.TrxID)
	}
	if result.SenderNumber != "01700000000" {
		t.Fatalf("sender = %s", result.SenderNumber)
	}
	if result.Reference != "order-8" {
		t.Fatalf("reference = %s", result.Reference)
	}
	if !result.OccurredAt.Equal(receivedAt) {
		t.Fatal("occurred at mismatch")
	}
	if result.TimestampSource != TimestampFromReceived {
		t.Fatalf("timestamp source = %s", result.TimestampSource)
	}
}

func TestParseNagad(t *testing.T) {
	result, err := Parse("nagad", readSample(t, "nagad_received.txt"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if result.AmountPaisa != 75000 || result.TrxID != "NGD12345FAKE" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.Reference != "order-9" {
		t.Fatalf("reference = %s", result.Reference)
	}
}

func TestParseNagadTxnIDWording(t *testing.T) {
	result, err := Parse("nagad", readSample(t, "nagad_txnid.txt"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if result.AmountPaisa != 75000 || result.TrxID != "6A7B8C9D" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestParseRocket(t *testing.T) {
	result, err := Parse("rocket", readSample(t, "rocket_received.txt"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if result.AmountPaisa != 100000 || result.TrxID != "1234ABCD" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.SenderNumber != "01711111111" {
		t.Fatalf("sender = %s", result.SenderNumber)
	}
}

// Each provider has its own parser, so one provider's wording must not be
// accepted for another provider.
func TestProviderParsersAreDistinct(t *testing.T) {
	nagadBody := readSample(t, "nagad_txnid.txt")
	if _, err := Parse("bkash", nagadBody, time.Now()); !errors.Is(err, ErrUnrecognized) {
		t.Fatalf("bKash accepted a Nagad-only message: %v", err)
	}
	rocketBody := readSample(t, "rocket_received.txt")
	if _, err := Parse("bkash", rocketBody, time.Now()); !errors.Is(err, ErrUnrecognized) {
		t.Fatalf("bKash accepted a Rocket-only message: %v", err)
	}
}

func TestUnknownProviderIsRejected(t *testing.T) {
	_, err := Parse("someotherwallet", readSample(t, "bkash_received.txt"), time.Now())
	if !errors.Is(err, ErrUnknownProvider) {
		t.Fatalf("expected unknown provider, got %v", err)
	}
	if IsSupported("someotherwallet") {
		t.Fatal("unknown provider reported as supported")
	}
	if !IsSupported("rocket") || !IsSupported("bKash") {
		t.Fatal("a supported provider was reported as unsupported")
	}
}

// The message in the brief: a real looking body, sent from a personal number.
// The body parses, but the parser must never be the thing that decides trust.
func TestFakeLookalikeBodyStillParses(t *testing.T) {
	result, err := Parse("bkash", readSample(t, "fake_lookalike_received.txt"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if result.AmountPaisa != 406000 || result.TrxID != "DLA7MUXGRT" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.SenderNumber != "01779469204" {
		t.Fatalf("payer = %s", result.SenderNumber)
	}
	if result.Reference != "leh gorib" {
		t.Fatalf("reference = %s", result.Reference)
	}
}

func TestMessageTimestampIsReadAndNormalised(t *testing.T) {
	receivedAt := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	result, err := Parse("bkash", readSample(t, "bkash_with_time.txt"), receivedAt)
	if err != nil {
		t.Fatal(err)
	}
	if result.TimestampSource != TimestampFromMessage {
		t.Fatalf("timestamp source = %s", result.TimestampSource)
	}
	// 10/12/2026 13:15 in Bangladesh time is 07:15 UTC.
	want := time.Date(2026, 12, 10, 7, 15, 0, 0, time.UTC)
	if !result.OccurredAt.Equal(want) {
		t.Fatalf("occurred at = %s, want %s", result.OccurredAt, want)
	}
}

func TestImplausibleMessageTimestampFallsBackToReceived(t *testing.T) {
	receivedAt := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	body := "You have received Tk 10.00 from 01700000000. TrxID ABCDEFGH12 at 10/12/2099 13:15"
	result, err := Parse("bkash", body, receivedAt)
	if err != nil {
		t.Fatal(err)
	}
	if result.TimestampSource != TimestampFromReceived || !result.OccurredAt.Equal(receivedAt) {
		t.Fatalf("implausible time was accepted: %+v", result)
	}
}

func TestAmountComesFromReceivedClause(t *testing.T) {
	result, err := Parse("bkash", readSample(t, "balance_first.txt"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if result.AmountPaisa != 125000 {
		t.Fatalf("picked wrong amount: %d", result.AmountPaisa)
	}
}

func TestRejectsOTPAndPin(t *testing.T) {
	for _, sample := range []string{"bkash_otp.txt", "pin.txt"} {
		_, err := Parse("bkash", readSample(t, sample), time.Now())
		if !errors.Is(err, ErrSensitive) {
			t.Fatalf("%s: expected sensitive error, got %v", sample, err)
		}
	}
}

func TestRejectsUnrelatedMessages(t *testing.T) {
	if _, err := Parse("bkash", readSample(t, "unrecognized.txt"), time.Now()); !errors.Is(err, ErrNotReceived) {
		t.Fatalf("expected not received, got %v", err)
	}
	if _, err := Parse("bkash", "You have received Tk 100 from someone", time.Now()); !errors.Is(err, ErrUnrecognized) {
		t.Fatalf("expected unrecognized, got %v", err)
	}
}

// A balance-only message must not become a payment.
func TestBalanceOnlyMessageIsNotAPayment(t *testing.T) {
	if _, err := Parse("bkash", "Your balance is Tk 9,999.00. TrxID BALANCE123.", time.Now()); !errors.Is(err, ErrNotReceived) {
		t.Fatalf("balance-only message was accepted: %v", err)
	}
}

// A TrxID that does not have the provider's shape must be rejected rather than
// guessed at.
func TestRejectsTrxIDWithWrongShape(t *testing.T) {
	body := "You have received Tk 100.00 from 01700000000. TrxID ab-12"
	if _, err := Parse("bkash", body, time.Now()); !errors.Is(err, ErrUnrecognized) {
		t.Fatalf("malformed TrxID was accepted: %v", err)
	}
}

func TestAmountBeforeReceived(t *testing.T) {
	result, err := Parse("bkash", "Tk 450.50 has been received from 01700000000. TrxID BEFORE1234.", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if result.AmountPaisa != 45050 {
		t.Fatalf("amount = %d", result.AmountPaisa)
	}
}

func TestValidateAmount(t *testing.T) {
	if err := ValidateAmount(100000, 100, 10000000); err != nil {
		t.Fatalf("valid amount rejected: %v", err)
	}
	if err := ValidateAmount(50, 100, 10000000); !errors.Is(err, ErrAmountOutOfRange) {
		t.Fatalf("below-minimum amount accepted: %v", err)
	}
	if err := ValidateAmount(0, 100, 10000000); !errors.Is(err, ErrAmountOutOfRange) {
		t.Fatalf("zero amount accepted: %v", err)
	}
}

func TestMaskPayerNumber(t *testing.T) {
	if got := MaskPayerNumber("01779469204"); got != "0177*****04" {
		t.Fatalf("mask = %s", got)
	}
	if got := MaskPayerNumber("123"); got != "****" {
		t.Fatalf("short mask = %s", got)
	}
}

func TestPaisaParsing(t *testing.T) {
	cases := map[string]int64{"1": 100, "1.5": 150, "1.05": 105, "1,25,000.99": 12500099}
	for input, want := range cases {
		got, err := parsePaisa(input)
		if err != nil || got != want {
			t.Fatalf("%s: got %d, err %v", input, got, err)
		}
	}
}
