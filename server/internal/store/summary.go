package store

import (
	"context"
	"time"
)

// DailySummary holds the counted totals for one merchant and one day. Every
// number comes from a query over the merchant's own rows.
type DailySummary struct {
	Date                string `json:"date"`
	VerifiedCount       int    `json:"verified_count"`
	VerifiedAmountPaisa int64  `json:"verified_amount_paisa"`
	UnderReview         int    `json:"under_review"`
	Rejected            int    `json:"rejected"`
	Suspicious          int    `json:"suspicious"`
	OfflineDevices      int    `json:"offline_devices"`
}

// DailySummaryFor counts the payments created in [start, end) by state, plus
// the merchant's phones that are offline right now.
func (s *Store) DailySummaryFor(ctx context.Context, merchantID string, start, end time.Time) (DailySummary, error) {
	var summary DailySummary
	err := s.pool.QueryRow(ctx,
		`SELECT
		   COUNT(*) FILTER (WHERE state = 'VERIFIED'),
		   COALESCE(SUM(amount_paisa) FILTER (WHERE state = 'VERIFIED'), 0),
		   COUNT(*) FILTER (WHERE state = 'UNDER_REVIEW'),
		   COUNT(*) FILTER (WHERE state IN ('REJECTED', 'SENDER_REJECTED')),
		   COUNT(*) FILTER (WHERE state = 'FRAUD_SUSPECTED'),
		   (SELECT COUNT(*) FROM devices d
		     WHERE d.merchant_id = $1 AND d.monitoring_enabled
		       AND d.revoked_at IS NULL AND d.paused_at IS NULL
		       AND GREATEST(d.last_seen_at, d.last_heartbeat_at, d.created_at) < now() - interval '15 minutes')
		 FROM transactions
		 WHERE merchant_id = $1 AND created_at >= $2 AND created_at < $3`,
		merchantID, start, end).Scan(
		&summary.VerifiedCount, &summary.VerifiedAmountPaisa, &summary.UnderReview,
		&summary.Rejected, &summary.Suspicious, &summary.OfflineDevices)
	return summary, err
}

// ClaimDailySummary reserves the one send for a merchant and day. It returns
// true only to the caller that inserted the row, so two API instances cannot
// both mail the same summary. A failed send releases the claim for the next tick.
func (s *Store) ClaimDailySummary(ctx context.Context, merchantID, date string) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		`INSERT INTO merchant_daily_summaries (merchant_id, summary_date) VALUES ($1, $2::date)
		 ON CONFLICT (merchant_id, summary_date) DO NOTHING`, merchantID, date)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ReleaseDailySummary removes a claim after a failed send or query.
func (s *Store) ReleaseDailySummary(ctx context.Context, merchantID, date string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM merchant_daily_summaries WHERE merchant_id = $1 AND summary_date = $2::date`,
		merchantID, date)
	return err
}
