// Package integration drives the real message and verify services against a real
// PostgreSQL database. These tests are the closest thing to the scenarios in the
// brief: a trusted sender, an untrusted lookalike, a duplicate, a restricted
// payer and a merchant review.
package integration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/crypto"
	"paylix/server/internal/fraud"
	"paylix/server/internal/message"
	"paylix/server/internal/store"
	"paylix/server/internal/verify"
)

const testMasterKey = "0123456789abcdef0123456789abcdef"

type harness struct {
	t         *testing.T
	ctx       context.Context
	store     *store.Store
	messages  *message.Service
	verify    *verify.Service
	encryptor *crypto.Encryptor
	merchant  store.Merchant
	device    store.Device
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	databaseURL := os.Getenv("PAYLIX_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PAYLIX_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	if err := store.Migrate(databaseURL); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	st, err := store.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	encryptor, err := crypto.NewEncryptor([]byte(testMasterKey))
	if err != nil {
		t.Fatal(err)
	}
	merchant, err := st.CreateMerchant(ctx, fmt.Sprintf("flow-%s@example.test", uuid.NewString()), "not-a-real-hash")
	if err != nil {
		t.Fatal(err)
	}
	device, err := st.CreateDevice(ctx, merchant.ID, "Flow phone", []byte("encrypted-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return &harness{
		t: t, ctx: ctx, store: st,
		messages:  message.NewService(st, encryptor, []byte(testMasterKey), 30),
		verify:    verify.NewService(st, []byte(testMasterKey)),
		encryptor: encryptor,
		merchant:  merchant,
		device:    device,
	}
}

func (h *harness) trust(provider, address string) {
	h.t.Helper()
	deviceID := h.device.ID
	if _, _, err := h.store.UpsertTrustedSender(h.ctx, h.merchant.ID, store.TrustedSenderInput{
		Provider: provider, SenderID: address, Source: store.SenderSourceInbox,
		ProviderConfidence: store.ProviderFromCatalog, DeviceID: &deviceID,
	}); err != nil {
		h.t.Fatal(err)
	}
}

// trxID builds a unique transaction ID for one test, so tests never collide with
// each other the way two real merchants never share a payment.
func (h *harness) trxID(prefix string) string {
	return prefix + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:10]
}

// bkashMessage builds a bKash shaped message.
func bkashMessage(trxID, amount, reference string) string {
	return "You have received Tk " + amount + " from 01700000000. TrxID " + trxID +
		". Reference: " + reference + ". Your new balance is Tk 500.00."
}

func (h *harness) receive(provider, address, body string) (message.Receipt, error) {
	h.t.Helper()
	return h.messages.Receive(h.ctx, h.merchant.ID, h.device.ID, h.device.ConfigVersion,
		provider, address, body, time.Now().UTC())
}

func (h *harness) verifyPayment(provider, trxID, orderID string, amount int64) (verify.Response, error) {
	h.t.Helper()
	return h.verify.Verify(h.ctx, h.merchant.ID, verify.Request{
		Provider: provider, TrxID: trxID, Amount: amount, OrderID: orderID,
	})
}

func (h *harness) count(query string, args ...any) int64 {
	h.t.Helper()
	var value int64
	if err := h.store.Pool().QueryRow(h.ctx, query, args...).Scan(&value); err != nil {
		h.t.Fatal(err)
	}
	return value
}

func (h *harness) messagesStored() int64 {
	return h.count(`SELECT count(*) FROM messages WHERE merchant_id = $1`, h.merchant.ID)
}

func (h *harness) transactions() int64 {
	return h.count(`SELECT count(*) FROM transactions WHERE merchant_id = $1`, h.merchant.ID)
}

func (h *harness) fraudEventsOfKind(kind string) int64 {
	return h.count(`SELECT count(*) FROM fraud_events WHERE merchant_id = $1 AND kind = $2`, h.merchant.ID, kind)
}

func (h *harness) transactionState(trxID string) string {
	h.t.Helper()
	var state string
	if err := h.store.Pool().QueryRow(h.ctx,
		`SELECT state FROM transactions WHERE merchant_id = $1 AND trx_id = $2`,
		h.merchant.ID, trxID).Scan(&state); err != nil {
		h.t.Fatal(err)
	}
	return state
}

// Scenario 1: a message from a trusted bKash sender is parsed, verified and
// settles exactly one order.
func TestTrustedBkashMessageVerifies(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("FAKE")

	receipt, err := h.receive("bkash", "bKash", bkashMessage(trxID, "1,250.00", "order-8"))
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Status != "parsed" || receipt.State != store.StateSMSReceived {
		t.Fatalf("unexpected receipt: %#v", receipt)
	}
	if receipt.TransactionID == "" || receipt.EvidenceID == "" {
		t.Fatalf("transaction or evidence missing: %#v", receipt)
	}
	if h.messagesStored() != 1 || h.transactions() != 1 {
		t.Fatalf("stores wrong: messages=%d transactions=%d", h.messagesStored(), h.transactions())
	}

	response, err := h.verifyPayment("bkash", trxID, "order-8", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if response.Result != verify.ResultVerified || response.State != store.StateVerified {
		t.Fatalf("unexpected verify response: %#v", response)
	}
	if h.transactionState(trxID) != store.StateVerified {
		t.Fatalf("transaction state = %s", h.transactionState(trxID))
	}
	// Repeating the same order must return the stored result, not claim again.
	replay, err := h.verifyPayment("bkash", trxID, "order-8", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if replay.Result != verify.ResultVerified {
		t.Fatalf("replay returned %s", replay.Result)
	}
}

// Scenario 2: a trusted Nagad sender, which uses different wording and TrxID
// markers from bKash.
func TestTrustedNagadMessageVerifies(t *testing.T) {
	h := newHarness(t)
	h.trust("nagad", "Nagad")
	trxID := h.trxID("NGD")

	receipt, err := h.receive("nagad", "Nagad",
		"Nagad: Money Received. Tk 750.00 from 01800000000. TxnID: "+trxID+". Ref: order-9.")
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Status != "parsed" {
		t.Fatalf("receipt: %#v", receipt)
	}
	response, err := h.verifyPayment("nagad", trxID, "order-9", 75000)
	if err != nil {
		t.Fatal(err)
	}
	if response.Result != verify.ResultVerified {
		t.Fatalf("unexpected response: %#v", response)
	}
}

// Scenario 3 and 4: a payment looking message from a personal number, and a
// message that merely mentions a provider in its text, are both refused. Their
// text is not stored and no transaction is created.
func TestUntrustedSenderFakePaymentIsRefusedAndNotStored(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash") // only the real provider address is trusted
	trxID := h.trxID("DLE")

	// The exact message from the brief, sent from a personal number.
	fakeBody := "You have received Tk 4,060.00 from 01779469204. Ref leh gorib. Fee Tk 0.00. " +
		"Balance Tk 4,074.73. TrxID " + trxID + " at 10/12/2026 13:15"
	receipt, err := h.receive("bkash", "01779469204", fakeBody)
	if !errors.Is(err, message.ErrSenderNotAllowed) {
		t.Fatalf("expected the sender to be refused, got %v", err)
	}
	if receipt.Status != "rejected" || receipt.State != store.StateSenderRejected {
		t.Fatalf("unexpected receipt: %#v", receipt)
	}
	if receipt.RiskLevel != store.RiskCritical {
		t.Fatalf("risk level = %s, want critical", receipt.RiskLevel)
	}
	if h.messagesStored() != 0 {
		t.Fatal("the text of an untrusted sender was stored")
	}
	if h.transactions() != 0 {
		t.Fatal("a payment from an untrusted sender created a transaction")
	}
	if h.fraudEventsOfKind(fraud.KindUntrustedSender) != 1 {
		t.Fatal("no untrusted sender fraud event was raised")
	}
	// The fabricated TrxID must never verify.
	response, err := h.verifyPayment("bkash", trxID, "order-fake", 406000)
	if err != nil {
		t.Fatal(err)
	}
	if response.Result != verify.ResultNotFound {
		t.Fatalf("a fabricated payment verified: %#v", response)
	}
}

// A message body that claims a different provider than the address is trusted
// for is refused: the body never decides the provider.
func TestProviderIsTakenFromTheAddressNotTheBody(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("MIX")

	receipt, err := h.receive("nagad", "bKash", bkashMessage(trxID, "1,250.00", "order-8"))
	if !errors.Is(err, message.ErrSenderNotAllowed) {
		t.Fatalf("expected refusal, got %v", err)
	}
	if receipt.State != store.StateSenderRejected {
		t.Fatalf("state = %s", receipt.State)
	}
	if h.transactions() != 0 {
		t.Fatal("a mismatched provider created a transaction")
	}
}

// Scenario 5 and 19: the same transaction submitted twice is a duplicate, and one
// transaction can never settle two orders. A plain retry of the identical upload
// is idempotent, because the phone retries uploads as normal operation.
func TestDuplicateTransactionIsDetected(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("DUP")
	body := bkashMessage(trxID, "1,250.00", "order-8")

	first, err := h.receive("bkash", "bKash", body)
	if err != nil {
		t.Fatal(err)
	}
	// The phone retrying the identical upload must not look like fraud.
	retry, err := h.receive("bkash", "bKash", body)
	if err != nil {
		t.Fatal(err)
	}
	if h.transactions() != 1 {
		t.Fatalf("a retry created a second transaction: %d", h.transactions())
	}
	if retry.EvidenceID != first.EvidenceID {
		t.Fatalf("an identical retry stored a second evidence row: %s vs %s", retry.EvidenceID, first.EvidenceID)
	}
	if retry.State != first.State || retry.TransactionID != first.TransactionID {
		t.Fatalf("an identical retry changed the decision: %#v vs %#v", retry, first)
	}
	if h.fraudEventsOfKind(fraud.KindDuplicateTransaction) != 0 {
		t.Fatal("an identical retry was recorded as a duplicate transaction")
	}

	// Now the same TrxID arrives with different content: a real duplicate claim.
	changed, err := h.receive("bkash", "bKash", bkashMessage(trxID, "9,999.00", "order-8"))
	if err != nil {
		t.Fatal(err)
	}
	if changed.State != store.StateFraudSuspected {
		t.Fatalf("a changed duplicate was not quarantined: %#v", changed)
	}
	if h.fraudEventsOfKind(fraud.KindDuplicateTransaction) == 0 {
		t.Fatal("no duplicate transaction event was raised")
	}
	if h.transactions() != 1 {
		t.Fatalf("a changed duplicate created a second transaction: %d", h.transactions())
	}

	// A quarantined transaction cannot be verified automatically.
	blocked, err := h.verifyPayment("bkash", trxID, "order-8", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if blocked.Result == verify.ResultVerified {
		t.Fatalf("a transaction under suspicion was verified: %#v", blocked)
	}
}

// One transaction can never settle two orders.
func TestOneTransactionSettlesOneOrder(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("USE")
	if _, err := h.receive("bkash", "bKash", bkashMessage(trxID, "1,250.00", "order-8")); err != nil {
		t.Fatal(err)
	}
	first, err := h.verifyPayment("bkash", trxID, "order-8", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if first.Result != verify.ResultVerified {
		t.Fatalf("first order: %#v", first)
	}
	second, err := h.verifyPayment("bkash", trxID, "order-other", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if second.Result != verify.ResultAlreadyUsed {
		t.Fatalf("one transaction settled two orders: %#v", second)
	}
	if h.fraudEventsOfKind(fraud.KindDuplicateTransaction) == 0 {
		t.Fatal("reusing one transaction for a second order raised no event")
	}
}

// Scenario 6: an amount that does not match the order is never approved.
func TestAmountMismatchIsRejected(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("MISM")
	if _, err := h.receive("bkash", "bKash", bkashMessage(trxID, "1,250.00", "order-8")); err != nil {
		t.Fatal(err)
	}
	response, err := h.verifyPayment("bkash", trxID, "order-8", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if response.Result != verify.ResultAmountMismatch || response.State != store.StateRejected {
		t.Fatalf("unexpected response: %#v", response)
	}
	if h.fraudEventsOfKind(fraud.KindAmountMismatch) == 0 {
		t.Fatal("no amount mismatch event was raised")
	}
	order, err := h.store.GetOrder(h.ctx, h.merchant.ID, "order-8")
	if err != nil {
		t.Fatal(err)
	}
	if order.State != store.StateRejected {
		t.Fatalf("order state = %s", order.State)
	}
	// A later call with the right amount must not silently approve it.
	again, err := h.verifyPayment("bkash", trxID, "order-8", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if again.Result == verify.ResultVerified {
		t.Fatalf("a settled mismatch was later verified: %#v", again)
	}
}

// Scenario 7: the reference inside the SMS no longer decides anything.
//
// It used to: verify stored the merchant's order id as the order reference and
// compared it with the reference the provider wrote, which for a real checkout
// never agrees, so correct payments were held for review and the payer could be
// restricted. Now the same message verifies against any order id.
func TestDifferentReferenceStillVerifies(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("REF")
	if _, err := h.receive("bkash", "bKash", bkashMessage(trxID, "1,250.00", "order-8")); err != nil {
		t.Fatal(err)
	}
	response, err := h.verifyPayment("bkash", trxID, "order-completely-different", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if response.Result != verify.ResultVerified {
		t.Fatalf("a different reference should not decide the payment, got %#v", response)
	}
	if response.State != store.StateVerified {
		t.Fatalf("state = %s, want %s", response.State, store.StateVerified)
	}
	if events := h.count(`SELECT count(*) FROM fraud_events WHERE merchant_id = $1`, h.merchant.ID); events != 0 {
		t.Fatalf("a reference difference raised %d fraud event(s)", events)
	}
	restricted, err := h.store.ListRestrictedIdentifiers(h.ctx, h.merchant.ID, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(restricted) != 0 {
		t.Fatalf("a reference difference restricted the payer: %#v", restricted)
	}
}

// Scenario 11: another merchant never sees this merchant's transaction.
func TestMerchantIsolationOnVerify(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("ISO")
	if _, err := h.receive("bkash", "bKash", bkashMessage(trxID, "1,250.00", "order-8")); err != nil {
		t.Fatal(err)
	}
	other, err := h.store.CreateMerchant(h.ctx, fmt.Sprintf("isolated-%s@example.test", uuid.NewString()), "hash")
	if err != nil {
		t.Fatal(err)
	}
	response, err := h.verify.Verify(h.ctx, other.ID, verify.Request{
		Provider: "bkash", TrxID: trxID, Amount: 125000, OrderID: "order-8",
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.Result != verify.ResultNotFound {
		t.Fatalf("another merchant could verify this TrxID: %#v", response)
	}
}

// Scenario 12 and 13: a restricted payer cannot be approved automatically, and a
// merchant review is the only way through. An approval needs an independent
// verification reference.
func TestRestrictedPayerAndMerchantReview(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("RSTR")

	payer := "01700000000"
	hash := crypto.HashedIdentifier([]byte(testMasterKey), h.merchant.ID, payer)
	if _, err := h.store.RestrictIdentifier(h.ctx, h.merchant.ID, "payer_number", hash,
		fraud.MaskNumber(payer), "earlier fake sender attempt", store.RiskCritical, ""); err != nil {
		t.Fatal(err)
	}

	if _, err := h.receive("bkash", "bKash", bkashMessage(trxID, "1,250.00", "order-8")); err != nil {
		t.Fatal(err)
	}
	response, err := h.verifyPayment("bkash", trxID, "order-8", 125000)
	if err != nil {
		t.Fatal(err)
	}
	if response.Result != verify.ResultUnderReview {
		t.Fatalf("a restricted payer was approved: %#v", response)
	}
	if h.fraudEventsOfKind(fraud.KindRestrictedIdentifier) == 0 {
		t.Fatal("no restricted identifier event was raised")
	}

	// An approval without an independent reference is refused.
	if _, err := h.verify.ReviewOrder(h.ctx, h.merchant.ID, "order-8", "approve", "looks fine", "", "session-1"); err == nil {
		t.Fatal("an approval without a verification reference was accepted")
	}
	// A rejection is always possible.
	if _, err := h.verify.ReviewOrder(h.ctx, h.merchant.ID, "order-8", "reject", "customer could not prove it", "", "session-1"); err != nil {
		t.Fatal(err)
	}
	order, err := h.store.GetOrder(h.ctx, h.merchant.ID, "order-8")
	if err != nil {
		t.Fatal(err)
	}
	if order.State != store.StateRejected {
		t.Fatalf("order state after rejection = %s", order.State)
	}
	logs, err := h.store.ListAudit(h.ctx, h.merchant.ID, "payment_order", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) == 0 {
		t.Fatal("the review was not audited")
	}
}

// An approval with an independent reference verifies the order and lifts the
// restriction so the customer is not blocked for ever.
func TestApprovedReviewVerifiesAndLiftsRestriction(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("APPR")
	payer := "01700000000"
	hash := crypto.HashedIdentifier([]byte(testMasterKey), h.merchant.ID, payer)
	if _, err := h.store.RestrictIdentifier(h.ctx, h.merchant.ID, "payer_number", hash,
		fraud.MaskNumber(payer), "earlier attempt", store.RiskHigh, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := h.receive("bkash", "bKash", bkashMessage(trxID, "1,250.00", "order-8")); err != nil {
		t.Fatal(err)
	}
	if _, err := h.verifyPayment("bkash", trxID, "order-8", 125000); err != nil {
		t.Fatal(err)
	}
	reviewed, err := h.verify.ReviewOrder(h.ctx, h.merchant.ID, "order-8", "approve",
		"confirmed on the provider statement", "stmt-2026-12-13-001", "session-1")
	if err != nil {
		t.Fatal(err)
	}
	if reviewed.State != store.StateVerified {
		t.Fatalf("order state = %s", reviewed.State)
	}
	if h.transactionState(trxID) != store.StateVerified {
		t.Fatalf("transaction state = %s, want VERIFIED", h.transactionState(trxID))
	}
	stillRestricted, err := h.store.IsIdentifierRestricted(h.ctx, h.merchant.ID, "payer_number", hash)
	if err != nil {
		t.Fatal(err)
	}
	if stillRestricted {
		t.Fatal("the restriction was not lifted after an approved review")
	}
}

// The same payment fingerprint under a different account is a strong reuse
// signal. The merchant sees the event and can still resolve it by review.
func TestCrossMerchantReuseIsFlagged(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("REUSE")
	body := bkashMessage(trxID, "1,250.00", "order-8")

	// A second merchant receives the identical payment claim.
	other, err := h.store.CreateMerchant(h.ctx, fmt.Sprintf("reuse-%s@example.test", uuid.NewString()), "hash")
	if err != nil {
		t.Fatal(err)
	}
	otherDevice, err := h.store.CreateDevice(h.ctx, other.ID, "Other phone", []byte("encrypted"))
	if err != nil {
		t.Fatal(err)
	}
	deviceID := otherDevice.ID
	if _, _, err := h.store.UpsertTrustedSender(h.ctx, other.ID, store.TrustedSenderInput{
		Provider: "bkash", SenderID: "bKash", Source: store.SenderSourceInbox,
		ProviderConfidence: store.ProviderFromCatalog, DeviceID: &deviceID,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.receive("bkash", "bKash", body); err != nil {
		t.Fatal(err)
	}
	receipt, err := h.messages.Receive(h.ctx, other.ID, otherDevice.ID, 1, "bkash", "bKash", body, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if receipt.State != store.StateFraudSuspected {
		t.Fatalf("cross merchant reuse was not flagged: %#v", receipt)
	}
	if h.count(`SELECT count(*) FROM fraud_events WHERE merchant_id = $1 AND kind = 'cross_merchant_reuse'`, other.ID) == 0 {
		t.Fatal("no cross merchant reuse event was raised")
	}
}

// Scenario 16 and 20: a message that is not a payment, and a malformed one, are
// stored as unparsed and can never verify.
func TestUnreadableMessagesNeverVerify(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")

	balanceOnly, err := h.receive("bkash", "bKash", "Your balance is Tk 500.00. Thank you for using the service.")
	if err != nil {
		t.Fatal(err)
	}
	if balanceOnly.Status != "unparsed" {
		t.Fatalf("a balance message was read as a payment: %#v", balanceOnly)
	}
	malformed, err := h.receive("bkash", "bKash",
		"You have received Tk 100.00 from 01700000000. TrxID ab-12")
	if err != nil {
		t.Fatal(err)
	}
	if malformed.Status != "unparsed" {
		t.Fatalf("a malformed TrxID was accepted: %#v", malformed)
	}
	if h.transactions() != 0 {
		t.Fatalf("unreadable messages created transactions: %d", h.transactions())
	}
	// The text is retained encrypted for review, and nothing verifies.
	if h.messagesStored() != 2 {
		t.Fatalf("unparsed messages were not retained for review: %d", h.messagesStored())
	}
	response, err := h.verifyPayment("bkash", h.trxID("SOME"), "order-x", 10000)
	if err != nil {
		t.Fatal(err)
	}
	if response.Result != verify.ResultNotFound {
		t.Fatalf("unexpected: %#v", response)
	}
}

// The raw SMS text must be ciphertext at rest, never readable in the column.
func TestRawMessageIsEncryptedAtRest(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("CRYP")
	if _, err := h.receive("bkash", "bKash", bkashMessage(trxID, "1,250.00", "order-8")); err != nil {
		t.Fatal(err)
	}
	var raw []byte
	if err := h.store.Pool().QueryRow(h.ctx,
		`SELECT raw_encrypted FROM messages WHERE merchant_id = $1 LIMIT 1`, h.merchant.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Fatal("no raw message was stored")
	}
	if contains(raw, []byte(trxID)) || contains(raw, []byte("received Tk")) {
		t.Fatal("the raw message was stored in the clear")
	}
	plaintext, err := h.encryptor.Decrypt(raw, []byte("message:"+h.merchant.ID))
	if err != nil {
		t.Fatal(err)
	}
	if !contains(plaintext, []byte(trxID)) {
		t.Fatal("the stored ciphertext does not decrypt to the message")
	}
}

// Scenario 18: a trusted sender change bumps the device configuration version, so
// evidence can be tied to the configuration that produced it.
func TestConfigurationChangeBumpsVersion(t *testing.T) {
	h := newHarness(t)
	before := h.device.ConfigVersion
	h.trust("bkash", "bKash")
	if _, err := h.store.BumpDeviceConfigVersion(h.ctx, h.device.ID); err != nil {
		t.Fatal(err)
	}
	device, err := h.store.GetDevice(h.ctx, h.merchant.ID, h.device.ID)
	if err != nil {
		t.Fatal(err)
	}
	if device.ConfigVersion != before+1 {
		t.Fatalf("config version = %d, want %d", device.ConfigVersion, before+1)
	}
	// A device that reports a stale version does not lower the server's value.
	stale := 1
	version, err := h.store.BumpDeviceConfigVersionIfNeeded(h.ctx, h.device.ID, &stale)
	if err != nil {
		t.Fatal(err)
	}
	if version != before+1 {
		t.Fatalf("a stale device version won: %d", version)
	}
}

// Evidence records the configuration version the device reported.
func TestEvidenceRecordsDeviceConfiguration(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	trxID := h.trxID("CONF")
	receipt, err := h.messages.Receive(h.ctx, h.merchant.ID, h.device.ID, 7, "bkash", "bKash",
		bkashMessage(trxID, "1,250.00", "order-8"), time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	evidence, err := h.store.GetEvidence(h.ctx, h.merchant.ID, receipt.EvidenceID)
	if err != nil {
		t.Fatal(err)
	}
	if evidence.ConfigVersion != 7 {
		t.Fatalf("evidence config version = %d, want 7", evidence.ConfigVersion)
	}
	if !evidence.DeviceSignatureVerified || !evidence.SenderTrusted || !evidence.AddressProviderMatch {
		t.Fatalf("evidence flags wrong: %#v", evidence)
	}
	if evidence.Fingerprint == "" {
		t.Fatal("evidence has no fingerprint")
	}
}

// Scenario 14 and 15 - the server side of a sender that is switched off. A
// disabled sender must stop being trusted, because the server is the only judge
// of trust.
func TestDisabledSenderStopsTrust(t *testing.T) {
	h := newHarness(t)
	h.trust("bkash", "bKash")
	senders, err := h.store.ListTrustedSenders(h.ctx, h.merchant.ID)
	if err != nil || len(senders) != 1 {
		t.Fatalf("expected one trusted sender: %#v %v", senders, err)
	}
	if _, err := h.store.SetTrustedSenderStatus(h.ctx, h.merchant.ID, senders[0].ID, store.SenderStatusDisabled); err != nil {
		t.Fatal(err)
	}
	receipt, err := h.receive("bkash", "bKash", bkashMessage(h.trxID("OFF"), "1,250.00", "order-8"))
	if !errors.Is(err, message.ErrSenderNotAllowed) {
		t.Fatalf("a disabled sender was still trusted: %v", err)
	}
	if receipt.State != store.StateSenderRejected {
		t.Fatalf("state = %s", receipt.State)
	}
}

// A provider that is not enabled must not be processed at all.
func TestDisabledProviderIsRefused(t *testing.T) {
	h := newHarness(t)
	h.trust("rocket", "Rocket")
	if _, err := h.store.Pool().Exec(h.ctx,
		`UPDATE provider_catalog SET enabled = false WHERE provider = 'rocket'`); err != nil {
		t.Fatal(err)
	}
	h.t.Cleanup(func() {
		_, _ = h.store.Pool().Exec(context.Background(),
			`UPDATE provider_catalog SET enabled = true WHERE provider = 'rocket'`)
	})
	_, err := h.receive("rocket", "Rocket",
		"Rocket: You have received Tk 1,000.00 from 01711111111. TxnID: 1234ABCD. Reference: order-10.")
	if !errors.Is(err, message.ErrProviderDisabled) {
		t.Fatalf("a disabled provider was processed: %v", err)
	}
}

func contains(haystack, needle []byte) bool {
	if len(needle) == 0 || len(haystack) < len(needle) {
		return false
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		match := true
		for j := range needle {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
