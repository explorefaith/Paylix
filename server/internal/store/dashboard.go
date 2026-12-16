package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)



func (s *Store) DashboardSummary(ctx context.Context, merchantID string) (DashboardSummary, error) {
	var summary DashboardSummary
	err := s.pool.QueryRow(ctx,
		`SELECT
		   (SELECT count(*) FROM transactions WHERE merchant_id = $1),
		   (SELECT count(DISTINCT sender_number) FROM transactions WHERE merchant_id = $1 AND sender_number <> ''),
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
		merchantID).Scan(&summary.TotalTransactions, &summary.UniqueCustomers, &summary.VerifiedPayments, &summary.PendingPayments,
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
		
		
		return "paused"
	case summary.DevicesMonitoring == 0:
		return "monitoring_off"
	case summary.LastDeviceSyncAt == nil:
		return "never_synced"
	default:
		return "monitoring"
	}
}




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


func (s *Store) GetTransaction(ctx context.Context, merchantID, id string) (Transaction, error) {
	var item Transaction
	err := s.pool.QueryRow(ctx,
		`SELECT `+transactionColumns+` FROM transactions WHERE id = $1 AND merchant_id = $2`,
		id, merchantID).Scan(transactionScanTargets(&item)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	if err != nil {
		return Transaction{}, err
	}
	return item, nil
}

const transactionColumns = `id::text, provider, trx_id, amount_paisa, sender_number,
	CASE WHEN length(sender_number) > 4 THEN left(sender_number, 4) || repeat('*', GREATEST(length(sender_number) - 6, 0)) || right(sender_number, 2) ELSE '****' END,
	reference, occurred_at,
	state, risk_score, risk_level, confidence, COALESCE(fingerprint, ''), claimed_order_id, claimed_at,
	reviewed_at, COALESCE(review_note, ''), COALESCE(review_verification_ref, ''), COALESCE(verified_by, ''),
	COALESCE(risk_factors, '[]'::jsonb), COALESCE(risk_rule_version, 'v1'), updated_at, created_at,
	COALESCE((SELECT SUM(r.amount_paisa) FROM refunds r WHERE r.transaction_id = transactions.id), 0)::bigint,
	EXISTS (SELECT 1 FROM fraud_events fe WHERE fe.merchant_id = transactions.merchant_id
	        AND fe.transaction_id = transactions.id AND fe.kind = 'duplicate_transaction')`

func transactionScanTargets(t *Transaction) []any {
	return []any{&t.ID, &t.Provider, &t.TrxID, &t.AmountPaisa, &t.SenderNumber, &t.SenderMasked,
		&t.Reference, &t.OccurredAt, &t.State, &t.RiskScore, &t.RiskLevel, &t.Confidence, &t.Fingerprint,
		&t.ClaimedOrderID, &t.ClaimedAt, &t.ReviewedAt, &t.ReviewNote, &t.ReviewVerificationRef,
		&t.VerifiedBy, &t.RiskFactors, &t.RiskRuleVersion, &t.UpdatedAt, &t.CreatedAt,
		&t.RefundedPaisa, &t.HasDuplicate}
}
