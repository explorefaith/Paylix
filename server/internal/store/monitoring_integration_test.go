package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

// newTestStore opens the integration database and creates one merchant.
func newTestStore(t *testing.T) (*Store, Merchant) {
	t.Helper()
	databaseURL := os.Getenv("PAYLIX_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PAYLIX_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	if err := Migrate(databaseURL); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	st, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	merchant, err := st.CreateMerchant(ctx, fmt.Sprintf("mon-%s@example.test", uuid.NewString()), "not-a-real-hash")
	if err != nil {
		t.Fatal(err)
	}
	return st, merchant
}

func newTestDevice(t *testing.T, st *Store, merchantID string) Device {
	t.Helper()
	device, err := st.CreateDevice(context.Background(), merchantID, "Test phone", []byte("encrypted-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return device
}

func TestTrustedSenderLifecycle(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()
	device := newTestDevice(t, st, merchant.ID)

	sender, created, err := st.UpsertTrustedSender(ctx, merchant.ID, TrustedSenderInput{
		Provider: "bkash", SenderID: "bKash", Source: SenderSourceInbox,
		ProviderConfidence: ProviderFromCatalog, DeviceID: &device.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !created || sender.SenderID != "bKash" || sender.Status != SenderStatusActive {
		t.Fatalf("unexpected first upsert: %#v created=%v", sender, created)
	}

	// A repeated add must not create a second row and must not fail.
	again, created, err := st.UpsertTrustedSender(ctx, merchant.ID, TrustedSenderInput{
		Provider: "bkash", SenderID: "BKASH", Source: SenderSourceManual,
		ProviderConfidence: ProviderUnconfirmed,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created || again.ID != sender.ID {
		t.Fatalf("case-insensitive duplicate created a row: %#v created=%v", again, created)
	}

	byAddress, err := st.TrustedSendersByAddress(ctx, merchant.ID, "bkash")
	if err != nil {
		t.Fatal(err)
	}
	if len(byAddress) != 1 || byAddress[0].Provider != "bkash" {
		t.Fatalf("address lookup failed: %#v", byAddress)
	}

	if _, err := st.SetTrustedSenderStatus(ctx, merchant.ID, sender.ID, SenderStatusDisabled); err != nil {
		t.Fatal(err)
	}
	byAddress, err = st.TrustedSendersByAddress(ctx, merchant.ID, "bKash")
	if err != nil {
		t.Fatal(err)
	}
	if len(byAddress) != 0 {
		t.Fatalf("a disabled sender was still trusted: %#v", byAddress)
	}

	total, active, err := st.CountTrustedSenders(ctx, merchant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || active != 0 {
		t.Fatalf("counts wrong: total=%d active=%d", total, active)
	}

	if err := st.DeleteTrustedSender(ctx, merchant.ID, sender.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteTrustedSender(ctx, merchant.ID, sender.ID); err != ErrNotFound {
		t.Fatalf("second delete should be not found, got %v", err)
	}

	// Another merchant must never see this merchant's senders.
	other, err := st.CreateMerchant(ctx, fmt.Sprintf("other-%s@example.test", uuid.NewString()), "hash")
	if err != nil {
		t.Fatal(err)
	}
	otherSenders, err := st.ListTrustedSenders(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(otherSenders) != 0 {
		t.Fatalf("merchant isolation broke: %#v", otherSenders)
	}
}

// The sender list the dashboard shows must count the messages the sender really
// produced. The denormalised columns on trusted_senders were never written, so
// the page reported zero messages for every sender and never opened its history.
func TestTrustedSenderCountsComeFromEvidence(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()
	device := newTestDevice(t, st, merchant.ID)

	address := "16247"
	if _, _, err := st.UpsertTrustedSender(ctx, merchant.ID, TrustedSenderInput{
		Provider: "bkash", SenderID: address, Source: SenderSourceInbox,
		ProviderConfidence: ProviderUnconfirmed, DeviceID: &device.ID,
	}); err != nil {
		t.Fatal(err)
	}
	// A second sender that never produces a message, so the zero case is covered.
	if _, _, err := st.UpsertTrustedSender(ctx, merchant.ID, TrustedSenderInput{
		Provider: "rocket", SenderID: "16216", Source: SenderSourceInbox,
		ProviderConfidence: ProviderUnconfirmed, DeviceID: &device.ID,
	}); err != nil {
		t.Fatal(err)
	}

	initial, err := st.ListTrustedSenders(ctx, merchant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(initial) != 2 {
		t.Fatalf("expected 2 senders, got %#v", initial)
	}
	for _, sender := range initial {
		if sender.MessageCount != 0 || sender.LastSeenAt != nil {
			t.Fatalf("a sender with no messages already has counts: %#v", sender)
		}
	}

	older := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Microsecond)
	newer := time.Now().UTC().Add(-1 * time.Hour).Truncate(time.Microsecond)
	saveEvidenceFor(t, st, merchant.ID, device.ID, "bkash", address, older)
	saveEvidenceFor(t, st, merchant.ID, device.ID, "bkash", address, newer)
	// A message from a different address must not be counted for this sender.
	saveEvidenceFor(t, st, merchant.ID, device.ID, "bkash", "16248", newer)
	// Nor one from this address under a provider that has no trust row.
	saveEvidenceFor(t, st, merchant.ID, device.ID, "nagad", address, newer)
	// Nor another account's message from that address.
	other := merchantWithSuffix(t, st, "counts-other")
	saveEvidenceFor(t, st, other.ID, device.ID, "bkash", address, newer)

	listed, err := st.ListTrustedSenders(ctx, merchant.ID)
	if err != nil {
		t.Fatal(err)
	}
	byAddress := map[string]TrustedSender{}
	for _, sender := range listed {
		byAddress[sender.Provider+":"+sender.SenderID] = sender
	}
	got := byAddress["bkash:"+address]
	if got.MessageCount != 2 {
		t.Fatalf("bkash message_count = %d, want 2 (another address, another provider and another merchant must not count)", got.MessageCount)
	}
	if got.LastSeenAt == nil || !got.LastSeenAt.Equal(newer) {
		t.Fatalf("bkash last_seen_at = %v, want the newest message %v", got.LastSeenAt, newer)
	}
	if rocket := byAddress["rocket:16216"]; rocket.MessageCount != 0 || rocket.LastSeenAt != nil {
		t.Fatalf("a sender with no evidence reported counts: %#v", rocket)
	}
}

// saveEvidenceFor stores one evidence row for a sender, which is what the
// derived message count is built from.
func saveEvidenceFor(t *testing.T, st *Store, merchantID, deviceID, provider, address string, receivedAt time.Time) {
	t.Helper()
	_, _, err := st.SaveEvidence(context.Background(), EvidenceInput{
		ID: uuid.NewString(), MerchantID: merchantID, DeviceID: deviceID,
		Provider: provider, SenderAddress: address, TrxID: "TRX" + uuid.NewString()[:8],
		AmountPaisa: 10000, OccurredAt: receivedAt, ReceivedAt: receivedAt,
		Fingerprint: "fp-" + uuid.NewString(), ConfigVersion: 1,
		DeviceSignatureVerified: true, SenderTrusted: true, AddressProviderMatch: true,
		ParseStatus: "parsed", Confidence: ConfidenceObserved, State: StateSMSReceived,
		DeleteAfter: time.Now().Add(30 * 24 * time.Hour).UTC(),
	})
	if err != nil {
		t.Fatalf("save evidence for %s/%s: %v", provider, address, err)
	}
}

// merchantWithSuffix creates a second account, so a count can be shown not to
// include another merchant's rows.
func merchantWithSuffix(t *testing.T, st *Store, suffix string) Merchant {
	t.Helper()
	merchant, err := st.CreateMerchant(context.Background(),
		fmt.Sprintf("%s-%s@example.test", suffix, uuid.NewString()), "hash")
	if err != nil {
		t.Fatal(err)
	}
	return merchant
}

func TestDeviceConfigVersionAndHeartbeat(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()
	device := newTestDevice(t, st, merchant.ID)
	if device.ConfigVersion != 1 {
		t.Fatalf("new device config version = %d, want 1", device.ConfigVersion)
	}
	version, err := st.BumpDeviceConfigVersion(ctx, device.ID)
	if err != nil {
		t.Fatal(err)
	}
	if version != 2 {
		t.Fatalf("config version = %d, want 2", version)
	}
	if err := st.TouchHeartbeat(ctx, device.ID, false, "1.2.3"); err != nil {
		t.Fatal(err)
	}
	auth, err := st.DeviceAuthByID(ctx, device.ID)
	if err != nil {
		t.Fatal(err)
	}
	if auth.MonitoringEnabled || auth.ConfigVersion != 2 {
		t.Fatalf("device auth not updated: %#v", auth)
	}
	devices, err := st.ListDevices(ctx, merchant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].AppVersion != "1.2.3" || devices[0].LastHeartbeatAt == nil {
		t.Fatalf("device listing wrong: %#v", devices)
	}
}

func TestEvidenceFingerprintDeduplication(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()
	device := newTestDevice(t, st, merchant.ID)

	input := EvidenceInput{
		ID: uuid.NewString(), MerchantID: merchant.ID, DeviceID: device.ID,
		Provider: "bkash", SenderAddress: "bKash", TrxID: "TRX12345678", AmountPaisa: 406000,
		PayerNumber: "01779469204", Reference: "order-1", OccurredAt: time.Now().UTC(),
		ReceivedAt: time.Now().UTC(), Fingerprint: "fp-" + uuid.NewString(), ConfigVersion: 2,
		DeviceSignatureVerified: true, SenderTrusted: true, AddressProviderMatch: true,
		ParseStatus: "parsed", Confidence: ConfidenceObserved, State: StateSMSReceived,
		DeleteAfter: time.Now().Add(30 * 24 * time.Hour).UTC(),
	}
	evidence, created, err := st.SaveEvidence(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("first evidence save should create a row")
	}

	// The same payment claimed twice must not produce a second evidence row.
	duplicate := input
	duplicate.ID = uuid.NewString()
	repeated, created, err := st.SaveEvidence(ctx, duplicate)
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("an identical fingerprint created a second evidence row")
	}
	if repeated.ID != evidence.ID {
		t.Fatalf("duplicate returned a different row: %s vs %s", repeated.ID, evidence.ID)
	}

	found, err := st.FindEvidenceByFingerprint(ctx, merchant.ID, input.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != evidence.ID || !found.DeviceSignatureVerified {
		t.Fatalf("evidence lookup wrong: %#v", found)
	}

	decision, err := st.GetEvidence(ctx, merchant.ID, evidence.ID)
	if err != nil {
		t.Fatal(err)
	}
	if decision.AmountPaisa == nil || *decision.AmountPaisa != 406000 {
		t.Fatalf("amount not stored: %#v", decision.AmountPaisa)
	}
	if decision.DeviceName != "Test phone" {
		t.Fatalf("device name not joined: %q", decision.DeviceName)
	}

	if err := st.UpdateEvidenceDecision(ctx, evidence.ID, StateUnderReview, RiskHigh, ConfidenceDerived, "duplicate transaction", 85); err != nil {
		t.Fatal(err)
	}
	updated, err := st.GetEvidence(ctx, merchant.ID, evidence.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.State != StateUnderReview || updated.RiskLevel != RiskHigh || updated.RiskScore != 85 {
		t.Fatalf("decision not stored: %#v", updated)
	}
}

func TestCrossMerchantFingerprintDetection(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()
	other, err := st.CreateMerchant(ctx, fmt.Sprintf("xmerch-%s@example.test", uuid.NewString()), "hash")
	if err != nil {
		t.Fatal(err)
	}
	fingerprint := "fp-shared-" + uuid.NewString()
	insertTransaction(t, ctx, st, other.ID, "XREUSE"+uuid.NewString()[:6], 1000)
	if err := st.SetTransactionFingerprint(ctx, mustTransactionID(t, ctx, st, other.ID, "XREUSE"), fingerprint); err != nil {
		t.Fatal(err)
	}
	reused, err := st.FindFingerprintAnywhere(ctx, fingerprint, merchant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reused {
		t.Fatal("cross-merchant reuse was not detected")
	}
	own, err := st.FindFingerprintAnywhere(ctx, fingerprint, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if own {
		t.Fatal("a merchant's own fingerprint was reported as foreign")
	}
}

func mustTransactionID(t *testing.T, ctx context.Context, st *Store, merchantID, prefix string) string {
	t.Helper()
	rows, err := st.Pool().Query(ctx,
		`SELECT id::text FROM transactions WHERE merchant_id = $1 AND trx_id LIKE $2 LIMIT 1`,
		merchantID, prefix+"%")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if !rows.Next() {
		t.Fatal("transaction not found")
	}
	var id string
	if err := rows.Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestOrderStateMachineAndReview(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()
	trxID := "ORDR" + uuid.NewString()[:8]
	insertTransaction(t, ctx, st, merchant.ID, trxID, 50000)
	transactionID := mustTransactionID(t, ctx, st, merchant.ID, "ORDR")

	order, err := st.UpsertOrder(ctx, OrderInput{
		MerchantID: merchant.ID, OrderID: "order-review", ExpectedAmountPaisa: 50000, Reference: "order-review",
	})
	if err != nil {
		t.Fatal(err)
	}
	if order.State != StatePending || order.ExpectedAmountPaisa == nil || *order.ExpectedAmountPaisa != 50000 {
		t.Fatalf("unexpected order: %#v", order)
	}

	// A repeated upsert must not rewrite the expected amount.
	order, err = st.UpsertOrder(ctx, OrderInput{
		MerchantID: merchant.ID, OrderID: "order-review", ExpectedAmountPaisa: 99000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if *order.ExpectedAmountPaisa != 50000 {
		t.Fatalf("expected amount was rewritten: %d", *order.ExpectedAmountPaisa)
	}

	if err := st.SetOrderDecision(ctx, merchant.ID, "order-review", StateUnderReview, 80, RiskHigh, transactionID); err != nil {
		t.Fatal(err)
	}
	quarantined, err := st.SetOrdersUnderReview(ctx, merchant.ID, []string{"order-review"}, "duplicate transaction", 90, RiskCritical)
	if err != nil {
		t.Fatal(err)
	}
	if quarantined != 1 {
		t.Fatalf("quarantine changed %d rows, want 1", quarantined)
	}

	reviewed, err := st.ReviewOrder(ctx, merchant.ID, "order-review", StateVerified, "checked the provider statement", "provider-statement-2026-12-13", "session-1")
	if err != nil {
		t.Fatal(err)
	}
	if reviewed.State != StateVerified || reviewed.ReviewedAt == nil {
		t.Fatalf("review did not verify the order: %#v", reviewed)
	}
	transaction, err := st.GetTransaction(ctx, merchant.ID, transactionID)
	if err != nil {
		t.Fatal(err)
	}
	if transaction.State != StateVerified || transaction.ReviewVerificationRef == "" {
		t.Fatalf("transaction not updated by review: %#v", transaction)
	}

	logs, err := st.ListAudit(ctx, merchant.ID, "payment_order", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Action != "order.review.VERIFIED" {
		t.Fatalf("audit trail missing the review: %#v", logs)
	}

	// A settled transaction must not be reopened by a later state update.
	if err := st.UpdateTransactionState(ctx, merchant.ID, transactionID, StateFraudSuspected, 99, RiskCritical, ConfidenceObserved); err != ErrNotFound {
		t.Fatalf("settled transaction accepted a state change: %v", err)
	}
}

func TestRestrictedIdentifiersAndAudit(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()

	restricted, err := st.RestrictIdentifier(ctx, merchant.ID, "payer_number", "hash-abc", "01779****04", "repeated fake sender", RiskCritical, "")
	if err != nil {
		t.Fatal(err)
	}
	isRestricted, err := st.IsIdentifierRestricted(ctx, merchant.ID, "payer_number", "hash-abc")
	if err != nil {
		t.Fatal(err)
	}
	if !isRestricted {
		t.Fatal("identifier should be restricted")
	}
	notRestricted, err := st.IsIdentifierRestricted(ctx, merchant.ID, "payer_number", "hash-other")
	if err != nil {
		t.Fatal(err)
	}
	if notRestricted {
		t.Fatal("a different identifier was reported as restricted")
	}

	if _, err := st.LiftRestriction(ctx, merchant.ID, restricted.ID, "session-1", "customer proved the payment"); err != nil {
		t.Fatal(err)
	}
	lifted, err := st.IsIdentifierRestricted(ctx, merchant.ID, "payer_number", "hash-abc")
	if err != nil {
		t.Fatal(err)
	}
	if lifted {
		t.Fatal("a lifted restriction still blocked the identifier")
	}

	// Another merchant is unaffected by this merchant's restriction.
	other, err := st.CreateMerchant(ctx, fmt.Sprintf("restrict-%s@example.test", uuid.NewString()), "hash")
	if err != nil {
		t.Fatal(err)
	}
	otherRestricted, err := st.IsIdentifierRestricted(ctx, other.ID, "payer_number", "hash-abc")
	if err != nil {
		t.Fatal(err)
	}
	if otherRestricted {
		t.Fatal("restriction leaked across merchants")
	}

	active, err := st.ListRestrictedIdentifiers(ctx, merchant.ID, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatalf("lifted restriction still listed as active: %#v", active)
	}
	all, err := st.ListRestrictedIdentifiers(ctx, merchant.ID, true, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].LiftedBy != "session-1" {
		t.Fatalf("lifted restriction history wrong: %#v", all)
	}
}

func TestFraudEventDeduplication(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()
	transactionID := ""
	input := FraudEventInput{
		MerchantID: merchant.ID, Kind: FraudDuplicateTransaction, Severity: RiskCritical,
		RiskScore: 90, Confidence: ConfidenceObserved, TransactionID: &transactionID,
		OrderID: "order-dup", Provider: "bkash", IdentifierMasked: "01779****04",
		Detail: map[string]any{"reason": "same TrxID claimed twice"},
	}
	event, created, err := st.RecordFraudEvent(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("first fraud event should be created")
	}
	repeat, created, err := st.RecordFraudEvent(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if created || repeat.ID != event.ID {
		t.Fatalf("duplicate fraud event was stored again: %#v created=%v", repeat, created)
	}

	events, err := st.ListFraudEvents(ctx, merchant.ID, FraudDuplicateTransaction, "open", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Detail == nil {
		t.Fatalf("fraud listing wrong: %#v", events)
	}
	if _, err := st.ResolveFraudEvent(ctx, merchant.ID, event.ID, "resolved", "customer proven", "session-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ResolveFraudEvent(ctx, merchant.ID, event.ID, "resolved", "again", "session-1"); err != ErrNotFound {
		t.Fatalf("resolving twice should be not found, got %v", err)
	}
}

func TestProviderCatalogAndDashboardSummary(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()
	device := newTestDevice(t, st, merchant.ID)

	providers, err := st.ListProviders(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(providers) < 3 {
		t.Fatalf("expected at least bkash, nagad and rocket, got %#v", providers)
	}
	enabled, err := st.ProviderEnabled(ctx, "bkash")
	if err != nil {
		t.Fatal(err)
	}
	if !enabled {
		t.Fatal("bkash should be enabled")
	}
	unknown, err := st.ProviderEnabled(ctx, "nosuchprovider")
	if err != nil {
		t.Fatal(err)
	}
	if unknown {
		t.Fatal("an unknown provider must not be enabled")
	}
	byAddress, err := st.ProvidersByAddress(ctx, "bKash")
	if err != nil {
		t.Fatal(err)
	}
	if len(byAddress) != 1 || byAddress[0] != "bkash" {
		t.Fatalf("address to provider lookup wrong: %#v", byAddress)
	}
	noMatch, err := st.ProvidersByAddress(ctx, "01779469204")
	if err != nil {
		t.Fatal(err)
	}
	if len(noMatch) != 0 {
		t.Fatalf("a personal number matched a provider: %#v", noMatch)
	}

	if _, _, err := st.UpsertTrustedSender(ctx, merchant.ID, TrustedSenderInput{
		Provider: "bkash", SenderID: "bKash", Source: SenderSourceInbox,
		ProviderConfidence: ProviderFromCatalog, DeviceID: &device.ID,
	}); err != nil {
		t.Fatal(err)
	}
	trxID := "DASH" + uuid.NewString()[:8]
	insertTransaction(t, ctx, st, merchant.ID, trxID, 123400)

	summary, err := st.DashboardSummary(ctx, merchant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalTransactions != 1 || summary.TrustedSenders != 1 || summary.TrustedSendersActive != 1 {
		t.Fatalf("summary counts wrong: %#v", summary)
	}
	if summary.Devices != 1 || summary.DevicesMonitoring != 1 {
		t.Fatalf("device counts wrong: %#v", summary)
	}
	if summary.VerifiedPayments != 0 || summary.VerifiedAmountPaisa != 0 {
		t.Fatalf("nothing should be verified yet: %#v", summary)
	}
	if summary.DeviceMonitoringStatus != "never_synced" {
		t.Fatalf("monitoring status = %q", summary.DeviceMonitoringStatus)
	}
	if err := st.TouchHeartbeat(ctx, device.ID, true, "0.3.0"); err != nil {
		t.Fatal(err)
	}
	summary, err = st.DashboardSummary(ctx, merchant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.DeviceMonitoringStatus != "monitoring" || summary.LastDeviceSyncAt == nil {
		t.Fatalf("monitoring status after heartbeat = %q", summary.DeviceMonitoringStatus)
	}
}

func TestDevicePauseAndResume(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()
	device := newTestDevice(t, st, merchant.ID)

	if device.PausedAt != nil {
		t.Fatalf("a new device started paused: %#v", device.PausedAt)
	}

	// Pausing is a reversible refusal: the row keeps its pairing, so the device
	// still authenticates and the middleware is what refuses its requests.
	paused, err := st.SetDevicePaused(ctx, merchant.ID, device.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if paused.PausedAt == nil {
		t.Fatal("pausing did not record paused_at")
	}
	auth, err := st.DeviceAuthByID(ctx, device.ID)
	if err != nil {
		t.Fatal(err)
	}
	if auth.PausedAt == nil {
		t.Fatal("DeviceAuthByID does not report the paused state, so the middleware cannot refuse it")
	}
	if auth.RevokedAt != nil {
		t.Fatal("pausing must not revoke the device")
	}

	// Pausing twice is not an error, and it does not move the timestamp.
	again, err := st.SetDevicePaused(ctx, merchant.ID, device.ID, true)
	if err != nil {
		t.Fatalf("a repeated pause must be accepted: %v", err)
	}
	if !again.PausedAt.Equal(*paused.PausedAt) {
		t.Fatalf("a repeated pause moved the timestamp: %v then %v", paused.PausedAt, again.PausedAt)
	}

	resumed, err := st.SetDevicePaused(ctx, merchant.ID, device.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.PausedAt != nil {
		t.Fatalf("resuming left the device paused: %#v", resumed.PausedAt)
	}

	// A revoked phone cannot be paused: revocation is final and the dashboard
	// must be told to pair it again instead.
	if err := st.RevokeDevice(ctx, merchant.ID, device.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetDevicePaused(ctx, merchant.ID, device.ID, true); !errors.Is(err, ErrConflict) {
		t.Fatalf("pausing a revoked device returned %v, want ErrConflict", err)
	}

	// Another merchant cannot touch this device at all.
	other, err := st.CreateMerchant(ctx, fmt.Sprintf("mon-other-%s@example.test", uuid.NewString()), "not-a-real-hash")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetDevicePaused(ctx, other.ID, device.ID, false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another merchant could reach the device: %v", err)
	}
}

func TestListEvidenceBySender(t *testing.T) {
	st, merchant := newTestStore(t)
	ctx := context.Background()
	device := newTestDevice(t, st, merchant.ID)

	now := time.Now().UTC()
	for _, input := range []EvidenceInput{
		{ID: uuid.NewString(), MerchantID: merchant.ID, DeviceID: device.ID, Provider: "bkash",
			SenderAddress: "bKash", TrxID: "TRXONE", AmountPaisa: 10000, OccurredAt: now, ReceivedAt: now,
			ParseStatus: "parsed", State: StateVerified},
		{ID: uuid.NewString(), MerchantID: merchant.ID, DeviceID: device.ID, Provider: "nagad",
			SenderAddress: "Nagad", TrxID: "TRXTWO", AmountPaisa: 20000, OccurredAt: now, ReceivedAt: now,
			ParseStatus: "parsed", State: StateVerified},
	} {
		if _, _, err := st.SaveEvidence(ctx, input); err != nil {
			t.Fatal(err)
		}
	}

	only, err := st.ListEvidence(ctx, merchant.ID, "", "", "bkash", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(only) != 1 || only[0].TrxID != "TRXONE" {
		t.Fatalf("sender filter returned %#v", only)
	}

	// The match ignores case, because provider addresses are not case-stable.
	upper, err := st.ListEvidence(ctx, merchant.ID, "", "", "BKASH", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(upper) != 1 {
		t.Fatalf("a differently-cased sender matched %d rows", len(upper))
	}

	all, err := st.ListEvidence(ctx, merchant.ID, "", "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("no sender filter returned %d rows, want 2", len(all))
	}
}
