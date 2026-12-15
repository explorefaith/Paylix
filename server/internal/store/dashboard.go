package store

import (
	"context"
)

// DashboardSummary returns the payment activity counters for one merchant.
// Every number is a real aggregate over the merchant's own rows.
func (s *Store) DashboardSummary(ctx context.Context, merchantID string) (DashboardSummary, error) {
	var summary DashboardSummary
	err := s.pool.QueryRow(ctx,
		`SELECT
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1),
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1 AND state = 'VERIFIED'),
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1 AND state IN ('PENDING','SMS_RECEIVED','VALIDATION_PENDING','PROVISIONAL_MATCH')),
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1 AND state IN ('REJECTED','SENDER_REJECTED')),
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1 AND state = 'FRAUD_SUSPECTED'),
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1 AND state = 'UNDER_REVIEW'),
		   (SELECT COALESCE(sum(amount_paisa), 0) FROM transactions WHERE merchant_id = $1 AND state = 'VERIFIED'),
		   (SELECT count(*) FROM trusted_senders WHERE merchant_id = $1),
		   (SELECT count(*) FROM trusted_senders WHERE merchant_id = $1 AND status = 'active'),
		   (SELECT count(*) FROM devices WHERE merchant_id = $1 AND revoked_at IS NULL),
		   (SELECT count(*) FROM devices WHERE merchant_id = $1 AND revoked_at IS NULL AND monitoring_enabled AND paused_at IS NULL),
		   (SELECT count(*) FROM devices WHERE merchant_id = $1 AND revoked_at IS NULL AND paused_at IS NOT NULL),
		   (SELECT count(*) FROM fraud_events WHERE merchant_id = $1 AND state = 'open'),
		   (SELECT count(*) FROM restricted_identifiers WHERE merchant_id = $1 AND lifted_at IS NULL),
		   (SELECT count(*) FROM sms_evidence WHERE merchant_id = $1),
		   (SELECT count(*) FROM sms_evidence WHERE merchant_id = $1 AND state = 'SENDER_REJECTED'),
		   (SELECT count(*) FROM sms_evidence WHERE merchant_id = $1 AND parse_status = 'unparsed'),
		   (SELECT count(*) FROM payment_orders WHERE merchant_id = $1 AND state = 'VERIFIED'),
		   (SELECT count(*) FROM payment_orders WHERE merchant_id = $1 AND state = 'REJECTED'),
		   (SELECT count(*) FROM payment_orders WHERE merchant_id = $1 AND state IN ('PENDING','SMS_RECEIVED','VALIDATION_PENDING','PROVISIONAL_MATCH')),
		   (SELECT max(last_seen_at) FROM devices WHERE merchant_id = $1 AND revoked_at IS NULL)`,
		merchantID).Scan(&summary.TotalTransactions, &summary.VerifiedPayments, &summary.PendingPayments,
		&summary.RejectedTransactions, &summary.SuspiciousTransactions, &summary.UnderReview,
		&summary.VerifiedAmountPaisa, &summary.TrustedSenders, &summary.TrustedSendersActive,
		&summary.Devices, &summary.DevicesMonitoring, &summary.DevicesPaused, &summary.OpenFraudEvents,
		&summary.RestrictedIdentifiers, &summary.SmsEvidenceTotal, &summary.SenderRejectedEvidence,
		&summary.UnparsedEvidence, &summary.VerifiedOrderCount, &summary.RejectedOrderCount,
		&summary.PendingOrderCount, &summary.LastDeviceSyncAt)
	if err != nil {
		return DashboardSummary{}, err
	}
	summary.DeviceMonitoringStatus = monitoringStatus(summary)
	return summary, nil
}

func monitoringStatus(summary DashboardSummary) string {
	switch {
	case summary.Devices == 0:
		return "no_device"
	case summary.DevicesMonitoring == 0 && summary.DevicesPaused > 0:
		// The merchant switched every phone off from the dashboard, which is a
		// different situation from a phone whose own monitoring is off.
		return "paused"
	case summary.DevicesMonitoring == 0:
		return "monitoring_off"
	case summary.LastDeviceSyncAt == nil:
		return "never_synced"
	default:
		return "monitoring"
	}
}

// DeviceSummary is the phone dashboard: what this device has seen and how the
// merchant's payments stand. Every value is a real count over the device's own
// evidence and the merchant's transactions.
type DeviceSummary struct {
	Device           Device     `json:"device"`
	MerchantEmail    string     `json:"merchant_email"`
	TrustedSenders   int64      `json:"trusted_senders"`
	ActiveSenders    int64      `json:"active_senders"`
	SmsTotal         int64      `json:"sms_total"`
	SmsParsed        int64      `json:"sms_parsed"`
	SmsUnparsed      int64      `json:"sms_unparsed"`
	SenderRejected   int64      `json:"sender_rejected"`
	VerifiedPayments int64      `json:"verified_payments"`
	VerifiedAmount   int64      `json:"verified_amount_paisa"`
	PendingPayments  int64      `json:"pending_payments"`
	RejectedPayments int64      `json:"rejected_payments"`
	UnderReview      int64      `json:"under_review"`
	FraudSuspected   int64      `json:"fraud_suspected"`
	OpenFraudEvents  int64      `json:"open_fraud_events"`
	MonitoringState  string     `json:"monitoring_state"`
	Recent           []Evidence `json:"recent"`
}

// DeviceSummaryFor returns the dashboard for one device. The recent list is the
// device's own latest evidence, with the payer number masked.
func (s *Store) DeviceSummaryFor(ctx context.Context, merchantID, deviceID string, recentLimit int) (DeviceSummary, error) {
	device, err := s.GetDevice(ctx, merchantID, deviceID)
	if err != nil {
		return DeviceSummary{}, err
	}
	var summary DeviceSummary
	summary.Device = device
	err = s.pool.QueryRow(ctx,
		`SELECT
		   (SELECT email FROM merchants WHERE id = $1),
		   (SELECT count(*) FROM trusted_senders WHERE merchant_id = $1),
		   (SELECT count(*) FROM trusted_senders WHERE merchant_id = $1 AND status = 'active'),
		   (SELECT count(*) FROM sms_evidence WHERE merchant_id = $1 AND device_id = $2),
		   (SELECT count(*) FROM sms_evidence WHERE merchant_id = $1 AND device_id = $2 AND parse_status = 'parsed'),
		   (SELECT count(*) FROM sms_evidence WHERE merchant_id = $1 AND device_id = $2 AND parse_status = 'unparsed'),
		   (SELECT count(*) FROM sms_evidence WHERE merchant_id = $1 AND device_id = $2 AND state = 'SENDER_REJECTED'),
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1 AND state = 'VERIFIED'),
		   (SELECT COALESCE(sum(amount_paisa), 0) FROM transactions WHERE merchant_id = $1 AND state = 'VERIFIED'),
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1 AND state IN ('PENDING','SMS_RECEIVED','VALIDATION_PENDING','PROVISIONAL_MATCH')),
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1 AND state IN ('REJECTED','SENDER_REJECTED')),
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1 AND state = 'UNDER_REVIEW'),
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1 AND state = 'FRAUD_SUSPECTED'),
		   (SELECT count(*) FROM fraud_events WHERE merchant_id = $1 AND state = 'open')`,
		merchantID, deviceID).Scan(&summary.MerchantEmail, &summary.TrustedSenders, &summary.ActiveSenders,
		&summary.SmsTotal, &summary.SmsParsed, &summary.SmsUnparsed, &summary.SenderRejected,
		&summary.VerifiedPayments, &summary.VerifiedAmount, &summary.PendingPayments,
		&summary.RejectedPayments, &summary.UnderReview, &summary.FraudSuspected, &summary.OpenFraudEvents)
	if err != nil {
		return DeviceSummary{}, err
	}
	summary.MonitoringState = deviceMonitoringState(device)
	recent, err := s.ListDeviceEvidence(ctx, merchantID, deviceID, recentLimit)
	if err != nil {
		return DeviceSummary{}, err
	}
	summary.Recent = recent
	return summary, nil
}

func deviceMonitoringState(device Device) string {
	switch {
	case device.RevokedAt != nil:
		return "revoked"
	case !device.MonitoringEnabled:
		return "monitoring_off"
	case device.LastSeenAt == nil:
		return "never_synced"
	default:
		return "monitoring"
	}
}

// ListTransactionsFiltered returns transactions with optional state and provider
// filters, newest first.
func (s *Store) ListTransactionsFiltered(ctx context.Context, merchantID, state, provider string, limit int) ([]Transaction, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+transactionColumns+` FROM transactions
		 WHERE merchant_id = $1 AND ($2 = '' OR state = $2) AND ($3 = '' OR provider = $3)
		 ORDER BY created_at DESC LIMIT $4`, merchantID, state, provider, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	transactions := []Transaction{}
	for rows.Next() {
		var item Transaction
		if err := rows.Scan(transactionScanTargets(&item)...); err != nil {
			return nil, err
		}
		transactions = append(transactions, item)
	}
	return transactions, rows.Err()
}

// GetTransaction returns one transaction for the merchant.
func (s *Store) GetTransaction(ctx context.Context, merchantID, id string) (Transaction, error) {
	var item Transaction
	err := s.pool.QueryRow(ctx,
		`SELECT `+transactionColumns+` FROM transactions WHERE id = $1 AND merchant_id = $2`,
		id, merchantID).Scan(transactionScanTargets(&item)...)
	if err != nil {
		return Transaction{}, err
	}
	return item, nil
}

const transactionColumns = `id::text, provider, trx_id, amount_paisa, sender_number, reference, occurred_at,
	state, risk_score, risk_level, confidence, COALESCE(fingerprint, ''), claimed_order_id, claimed_at,
	reviewed_at, COALESCE(review_note, ''), COALESCE(review_verification_ref, ''), created_at,
	COALESCE((SELECT SUM(r.amount_paisa) FROM refunds r WHERE r.transaction_id = transactions.id), 0)::bigint`

func transactionScanTargets(t *Transaction) []any {
	return []any{&t.ID, &t.Provider, &t.TrxID, &t.AmountPaisa, &t.SenderNumber, &t.Reference,
		&t.OccurredAt, &t.State, &t.RiskScore, &t.RiskLevel, &t.Confidence, &t.Fingerprint,
		&t.ClaimedOrderID, &t.ClaimedAt, &t.ReviewedAt, &t.ReviewNote, &t.ReviewVerificationRef,
		&t.CreatedAt, &t.RefundedPaisa}
}
