package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// DeliveryLogEntry is one webhook delivery attempt as the developer tools show
// it: what the event was, how many times we tried, what the receiver answered,
// and whether it is still going to be retried.
type DeliveryLogEntry struct {
	ID            string     `json:"id"`
	Event         string     `json:"event"`
	StatusCode    *int       `json:"status_code"`
	Attempt       int        `json:"attempt"`
	Delivered     bool       `json:"delivered"`
	ResponseBody  string     `json:"response_body,omitempty"`
	Error         string     `json:"error,omitempty"`
	ReplayedFrom  string     `json:"replayed_from,omitempty"`
	NextAttemptAt time.Time  `json:"next_attempt_at"`
	DeliveredAt   *time.Time `json:"delivered_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

// ListDeliveries returns a merchant's webhook delivery log, newest first.
func (s *Store) ListDeliveries(ctx context.Context, merchantID string, limit int) ([]DeliveryLogEntry, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT d.id::text, d.event, d.status_code, d.attempt, d.delivered_at IS NOT NULL,
		        COALESCE(d.response_body, ''), COALESCE(d.error, ''), COALESCE(d.replayed_from::text, ''),
		        d.next_attempt_at, d.delivered_at, d.created_at
		 FROM webhook_deliveries d
		 JOIN webhooks w ON w.id = d.webhook_id
		 WHERE w.merchant_id = $1
		 ORDER BY d.created_at DESC
		 LIMIT $2`, merchantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := make([]DeliveryLogEntry, 0, 8)
	for rows.Next() {
		var entry DeliveryLogEntry
		if err := rows.Scan(&entry.ID, &entry.Event, &entry.StatusCode, &entry.Attempt, &entry.Delivered,
			&entry.ResponseBody, &entry.Error, &entry.ReplayedFrom, &entry.NextAttemptAt,
			&entry.DeliveredAt, &entry.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

// ReplayDelivery copies an existing delivery into a fresh pending attempt, so a
// merchant can resend an event their endpoint missed. The original row is left
// untouched as the record of what happened.
func (s *Store) ReplayDelivery(ctx context.Context, merchantID, deliveryID string) (DeliveryLogEntry, error) {
	var entry DeliveryLogEntry
	err := s.pool.QueryRow(ctx,
		`INSERT INTO webhook_deliveries (webhook_id, event, payload, attempt, next_attempt_at, replayed_from)
		 SELECT w.id, d.event, d.payload, 0, now(), d.id
		 FROM webhook_deliveries d
		 JOIN webhooks w ON w.id = d.webhook_id
		 WHERE d.id = $2 AND w.merchant_id = $1
		 RETURNING id::text, event, status_code, attempt, delivered_at IS NOT NULL,
		           COALESCE(response_body, ''), COALESCE(error, ''), COALESCE(replayed_from::text, ''),
		           next_attempt_at, delivered_at, created_at`,
		merchantID, deliveryID).Scan(&entry.ID, &entry.Event, &entry.StatusCode, &entry.Attempt,
		&entry.Delivered, &entry.ResponseBody, &entry.Error, &entry.ReplayedFrom,
		&entry.NextAttemptAt, &entry.DeliveredAt, &entry.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return DeliveryLogEntry{}, ErrNotFound
	}
	return entry, err
}

// RecordDeliveryOutcome stores what the receiver answered. The response body is
// truncated by the caller; it is shown to the merchant to explain a failure.
func (s *Store) RecordDeliveryOutcome(ctx context.Context, id string, statusCode *int, responseBody, failure string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE webhook_deliveries SET response_body = NULLIF($2, ''), error = NULLIF($3, '')
		 WHERE id = $1`, id, responseBody, failure)
	return err
}
