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

func TestParseNagad(t *testing.T) {
	result, err := Parse("nagad", readSample(t, "nagad_received.txt"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if result.AmountPaisa != 75000 || result.TrxID != "NGD12345FAKE" {
		t.Fatalf("unexpected result: %+v", result)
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
	if _, err := Parse("other", readSample(t, "bkash_received.txt"), time.Now()); !errors.Is(err, ErrSensitive) && !errors.Is(err, ErrUnrecognized) {
		t.Fatalf("expected unrecognized provider error, got %v", err)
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

func TestPaisaParsing(t *testing.T) {
	cases := map[string]int64{"1": 100, "1.5": 150, "1.05": 105, "1,25,000.99": 12500099}
	for input, want := range cases {
		got, err := parsePaisa(input)
		if err != nil || got != want {
			t.Fatalf("%s: got %d, err %v", input, got, err)
		}
	}
}
