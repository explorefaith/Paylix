package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// Alert kinds. They are also the `kind` values the migration's check constraint
// accepts, so a typo fails at the database rather than becoming a silent no-op.
const (
	AlertPaymentReview = "payment_review"
	AlertFraudEvent    = "fraud_event"
	AlertDeviceOffline = "device_offline"
)

// AlertRecipient is one merchant with email alerts turned on.
type AlertRecipient struct {
	MerchantID string
	Email      string
}

// Alert is one unsent notification. The store returns facts; the HTTP layer
// writes the words, so the wording lives in one place.
type Alert struct {
	Kind        string
	SubjectID   string
	Provider    string
	TrxID       string
	AmountPaisa int64
	OrderID     string
	FraudKind   string
	Severity    string
	Identifier  string
	DeviceName  string
}

// GetAlertSettings reports whether the merchant wants alert mail.
func (s *Store) GetAlertSettings(ctx context.Context, merchantID string) (bool, error) {
	var enabled bool
	err := s.pool.QueryRow(ctx, `SELECT alert_emails FROM merchants WHERE id = $1`, merchantID).Scan(&enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	}
	return enabled, err
}

// SetAlertSettings stores the merchant's choice and returns it.
func (s *Store) SetAlertSettings(ctx context.Context, merchantID string, enabled bool) (bool, error) {
	var stored bool
	err := s.pool.QueryRow(ctx,
		`UPDATE merchants SET alert_emails = $2 WHERE id = $1 RETURNING alert_emails`,
		merchantID, enabled).Scan(&stored)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	}
	return stored, err
}

// AlertRecipients lists the merchants that have alert mail turned on and a
// verified inbox. Mail is sent only to an addressed the account proved it
// controls, so a registration with someone else's address cannot send payment
// alerts or daily summaries to that inbox.
func (s *Store) AlertRecipients(ctx context.Context) ([]AlertRecipient, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, email FROM merchants
		 WHERE alert_emails = true AND email_verified_at IS NOT NULL ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var recipients []AlertRecipient
	for rows.Next() {
		var recipient AlertRecipient
		if err := rows.Scan(&recipient.MerchantID, &recipient.Email); err != nil {
			return nil, err
		}
		recipients = append(recipients, recipient)
	}
	return recipients, rows.Err()
}

// PendingAlerts returns the events for one merchant that have not been mailed yet.
// Each query is bounded: a merchant with a large backlog gets the oldest twenty
// of each kind per tick instead of a mail-bomb loop.
func (s *Store) PendingAlerts(ctx context.Context, merchantID string) ([]Alert, error) {
	var alerts []Alert

	reviewRows, err := s.pool.Query(ctx,
		`SELECT t.id::text, t.provider, t.trx_id, t.amount_paisa, COALESCE(t.claimed_order_id, '')
		 FROM transactions t
		 WHERE t.merchant_id = $1 AND t.state = 'UNDER_REVIEW'
		   AND NOT EXISTS (
		     SELECT 1 FROM merchant_alert_log l
		     WHERE l.merchant_id = t.merchant_id AND l.kind = $2 AND l.subject_id = t.id::text)
		 ORDER BY t.created_at
		 LIMIT 20`, merchantID, AlertPaymentReview)
	if err != nil {
		return nil, err
	}
	for reviewRows.Next() {
		alert := Alert{Kind: AlertPaymentReview}
		if err := reviewRows.Scan(&alert.SubjectID, &alert.Provider, &alert.TrxID, &alert.AmountPaisa, &alert.OrderID); err != nil {
			reviewRows.Close()
			return nil, err
		}
		alerts = append(alerts, alert)
	}
	if err := reviewRows.Err(); err != nil {
		reviewRows.Close()
		return nil, err
	}
	reviewRows.Close()

	fraudRows, err := s.pool.Query(ctx,
		`SELECT f.id::text, f.kind, f.severity, COALESCE(f.order_id, ''), COALESCE(f.identifier_masked, '')
		 FROM fraud_events f
		 WHERE f.merchant_id = $1 AND f.state = 'open'
		   AND NOT EXISTS (
		     SELECT 1 FROM merchant_alert_log l
		     WHERE l.merchant_id = f.merchant_id AND l.kind = $2 AND l.subject_id = f.id::text)
		 ORDER BY f.created_at
		 LIMIT 20`, merchantID, AlertFraudEvent)
	if err != nil {
		return nil, err
	}
	for fraudRows.Next() {
		alert := Alert{Kind: AlertFraudEvent}
		if err := fraudRows.Scan(&alert.SubjectID, &alert.FraudKind, &alert.Severity, &alert.OrderID, &alert.Identifier); err != nil {
			fraudRows.Close()
			return nil, err
		}
		alerts = append(alerts, alert)
	}
	if err := fraudRows.Err(); err != nil {
		fraudRows.Close()
		return nil, err
	}
	fraudRows.Close()

	// A device is offline when monitoring is on, it is neither paused nor
	// revoked, and nothing has reached the server for fifteen minutes. GREATEST
	// ignores NULLs in PostgreSQL, so a device that only ever sent messages or
	// only ever sent heartbeats still has an activity time. The log comparison
	// makes one alert per offline period: once the phone contacts the server
	// again, its activity time is newer than the logged alert, so the next
	// offline period alerts again.
	deviceRows, err := s.pool.Query(ctx,
		`SELECT d.id::text, d.name
		 FROM devices d
		 WHERE d.merchant_id = $1 AND d.monitoring_enabled
		   AND d.revoked_at IS NULL AND d.paused_at IS NULL
		   AND GREATEST(d.last_seen_at, d.last_heartbeat_at, d.created_at) < now() - interval '15 minutes'
		   AND NOT EXISTS (
		     SELECT 1 FROM merchant_alert_log l
		     WHERE l.merchant_id = d.merchant_id AND l.kind = $2 AND l.subject_id = d.id::text
		       AND l.created_at >= GREATEST(d.last_seen_at, d.last_heartbeat_at, d.created_at))
		 ORDER BY d.created_at
		 LIMIT 20`, merchantID, AlertDeviceOffline)
	if err != nil {
		return nil, err
	}
	for deviceRows.Next() {
		alert := Alert{Kind: AlertDeviceOffline}
		if err := deviceRows.Scan(&alert.SubjectID, &alert.DeviceName); err != nil {
			deviceRows.Close()
			return nil, err
		}
		alerts = append(alerts, alert)
	}
	if err := deviceRows.Err(); err != nil {
		deviceRows.Close()
		return nil, err
	}
	deviceRows.Close()

	return alerts, nil
}

// MarkAlertSent records that one alert was mailed. The upsert also moves the
// timestamp forward for a device's second offline period.
func (s *Store) MarkAlertSent(ctx context.Context, merchantID, kind, subjectID string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO merchant_alert_log (merchant_id, kind, subject_id)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (merchant_id, kind, subject_id) DO UPDATE SET created_at = now()`,
		merchantID, kind, subjectID)
	return err
}
