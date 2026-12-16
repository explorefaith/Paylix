package integration

import (
	"testing"
	"time"

	"swippay/server/internal/store"
	"swippay/server/internal/verify"
)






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
		
		t.Fatalf("messages stored = %d", h.messagesStored())
	}
}






func TestOrderVerifiesAfterTheMessageArrives(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("LATE")

	
	early, err := h.verifyPayment("bkash", trxID, "order-late", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if early.Result != verify.ResultNotFound {
		t.Fatalf("expected not_found, got %#v", early)
	}

	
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

	
	again, err := h.verifyPayment("bkash", trxID, "order-late", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if again.Result != verify.ResultVerified {
		t.Fatalf("the decision did not stick: %#v", again)
	}
}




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

	
	stored, err := h.store.VerificationResult(h.ctx, h.merchant.ID, "order-late-amount")
	if err != nil {
		t.Fatal(err)
	}
	if stored != verify.ResultAmountMismatch {
		t.Fatalf("stored result = %s", stored)
	}
}
