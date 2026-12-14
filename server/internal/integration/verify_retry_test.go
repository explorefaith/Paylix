package integration

import (
	"testing"
	"time"

	"paylix/server/internal/store"
	"paylix/server/internal/verify"
)

// An identical upload that arrives later is the same payment, not a second one.
// The phone retries uploads as normal operation, and a retry that crossed a
// second boundary used to be fingerprinted differently because the message
// carried no timestamp of its own and the moment of receipt stood in for one.
// This test moves the clock on purpose rather than hoping to catch the boundary.
func TestIdenticalRetryIsIdempotentAcrossTime(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("RETRY")
	body := bkashMessage(trxID, "1,250.00", "order-retry")

	received := time.Now().UTC()
	first, err := h.messages.Receive(h.ctx, h.merchant.ID, h.device.ID, h.device.ConfigVersion,
		"bkash", "bKash", body, received)
	if err != nil {
		t.Fatal(err)
	}
	// Five seconds later, across several second boundaries.
	retry, err := h.messages.Receive(h.ctx, h.merchant.ID, h.device.ID, h.device.ConfigVersion,
		"bkash", "bKash", body, received.Add(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if retry.EvidenceID != first.EvidenceID {
		t.Fatalf("the same message stored a second evidence row: %s vs %s", retry.EvidenceID, first.EvidenceID)
	}
	if h.transactions() != 1 {
		t.Fatalf("a retry created %d transactions", h.transactions())
	}
	if h.messagesStored() != 2 {
		// Each upload is its own message row; only the evidence is deduplicated.
		t.Fatalf("messages stored = %d", h.messagesStored())
	}
}

// A payment that has not arrived yet is not a verdict. The merchant's checkout
// asks again a few seconds later, by which time the phone may have uploaded the
// SMS, and the same order must then verify. This is the path a real buyer takes:
// they pay, they read the TrxID out of the SMS, they type it in, and the phone
// has not necessarily uploaded that SMS to the server yet.
func TestOrderVerifiesAfterTheMessageArrives(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("LATE")

	// The merchant asks before the payment is known to the server.
	early, err := h.verifyPayment("bkash", trxID, "order-late", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if early.Result != verify.ResultNotFound {
		t.Fatalf("expected not_found, got %#v", early)
	}

	// The payment arrives from the trusted sender.
	if _, err := h.receive("bkash", "bKash", bkashMessage(trxID, "1,250.00", "order-late")); err != nil {
		t.Fatal(err)
	}

	later, err := h.verifyPayment("bkash", trxID, "order-late", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if later.Result != verify.ResultVerified {
		t.Fatalf("the retry did not verify: %#v", later)
	}
	if later.State != store.StateVerified {
		t.Fatalf("order state = %s", later.State)
	}
	if got := h.transactionState(trxID); got != store.StateVerified {
		t.Fatalf("transaction state = %s", got)
	}

	// And the decision now sticks: a third call cannot reopen it.
	again, err := h.verifyPayment("bkash", trxID, "order-late", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if again.Result != verify.ResultVerified {
		t.Fatalf("the decision did not stick: %#v", again)
	}
}

// A provisional not_found is replaced by the real outcome even when the outcome
// is a refusal: the amount check has to be able to correct an earlier not_found,
// or the order would keep reporting a payment that was never seen.
func TestAmountMismatchReplacesAnEarlierNotFound(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("LATEAMT")

	early, err := h.verifyPayment("bkash", trxID, "order-late-amount", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if early.Result != verify.ResultNotFound {
		t.Fatalf("expected not_found, got %#v", early)
	}

	// The payment arrives, but for a different amount than the order asked for.
	if _, err := h.receive("bkash", "bKash", bkashMessage(trxID, "1.00", "order-late-amount")); err != nil {
		t.Fatal(err)
	}

	later, err := h.verifyPayment("bkash", trxID, "order-late-amount", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if later.Result != verify.ResultAmountMismatch {
		t.Fatalf("expected amount_mismatch, got %#v", later)
	}
	if later.State != store.StateRejected {
		t.Fatalf("order state = %s", later.State)
	}

	// The stored result is the refusal, not the provisional miss.
	stored, err := h.store.VerificationResult(h.ctx, h.merchant.ID, "order-late-amount")
	if err != nil {
		t.Fatal(err)
	}
	if stored != verify.ResultAmountMismatch {
		t.Fatalf("stored result = %s", stored)
	}
}
