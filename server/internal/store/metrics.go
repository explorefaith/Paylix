package store

import (
	"context"
	"math"
	"time"
)

// MetricPoint is one day of payment activity. Days with no activity are present
// with zeroes, so a chart has no gaps.
type MetricPoint struct {
	Day              string `json:"day"`
	VerifiedCount    int64  `json:"verified_count"`
	VerifiedPaisa    int64  `json:"verified_amount_paisa"`
	ReceivedCount    int64  `json:"received_count"`
	RejectedCount    int64  `json:"rejected_count"`
	UnderReviewCount int64  `json:"under_review_count"`
	SuspiciousCount  int64  `json:"suspicious_count"`
}

// BreakdownRow is one row of a grouped count, for example per provider or per
// state.
type BreakdownRow struct {
	Key         string `json:"key"`
	Count       int64  `json:"count"`
	AmountPaisa int64  `json:"amount_paisa"`
	Verified    int64  `json:"verified"`
}

// DashboardMetrics is the payment activity for one window.
type DashboardMetrics struct {
	From                 time.Time `json:"from"`
	To                   time.Time `json:"to"`
	TotalTransactions    int64     `json:"total_transactions"`
	VerifiedPayments     int64     `json:"verified_payments"`
	VerifiedAmountPaisa  int64     `json:"verified_amount_paisa"`
	RejectedTransactions int64     `json:"rejected_transactions"`
	UnderReview          int64     `json:"under_review"`
	Suspicious           int64     `json:"suspicious_transactions"`
	// SuccessRate is verified divided by the transactions that reached a decision
	// inside the window (verified, rejected or suspected). Payments still pending
	// are left out because they have not been decided yet. It is 0 when nothing
	// was decided.
	SuccessRate float64        `json:"verification_success_rate"`
	Series      []MetricPoint  `json:"series"`
	ByProvider  []BreakdownRow `json:"by_provider"`
	ByState     []BreakdownRow `json:"by_state"`
}

// The pending and rejected state groups, in one place so every query agrees.
const (
	pendingStates  = `('PENDING','SMS_RECEIVED','VALIDATION_PENDING','PROVISIONAL_MATCH')`
	rejectedStates = `('REJECTED','SENDER_REJECTED')`
	// windowFilter constrains a query to the inclusive day window $2..$3. The
	// dates are passed as text and turned into UTC timestamps explicitly, so the
	// result does not depend on the server's timezone setting.
	windowFilter = `t.occurred_at >= ($2::date::timestamp AT TIME ZONE 'UTC')
	            AND t.occurred_at <  (($3::date + 1)::timestamp AT TIME ZONE 'UTC')`
)

func midnightUTC(at time.Time) time.Time {
	utc := at.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

// DashboardMetricsFor returns the daily series and the per-provider and
// per-state breakdowns for the inclusive day window [from, to]. Every value is a
// real aggregate over the merchant's own transactions, bucketed by when the
// payment happened (`occurred_at`), which is the business event rather than the
// moment the phone reported it.
func (s *Store) DashboardMetricsFor(ctx context.Context, merchantID string, from, to time.Time) (DashboardMetrics, error) {
	start, end := midnightUTC(from), midnightUTC(to)
	if end.Before(start) {
		start, end = end, start
	}
	fromText, toText := start.Format("2006-01-02"), end.Format("2006-01-02")

	metrics := DashboardMetrics{
		From:       start,
		To:         end,
		Series:     []MetricPoint{},
		ByProvider: []BreakdownRow{},
		ByState:    []BreakdownRow{},
	}

	series, err := s.pool.Query(ctx,
		`WITH days AS (
		   SELECT generate_series($2::date, $3::date, interval '1 day')::date AS day
		 )
		 SELECT to_char(d.day, 'YYYY-MM-DD'),
		   count(t.id) FILTER (WHERE t.state = 'VERIFIED'),
		   COALESCE(sum(t.amount_paisa) FILTER (WHERE t.state = 'VERIFIED'), 0),
		   count(t.id) FILTER (WHERE t.state IN `+pendingStates+`),
		   count(t.id) FILTER (WHERE t.state IN `+rejectedStates+`),
		   count(t.id) FILTER (WHERE t.state = 'UNDER_REVIEW'),
		   count(t.id) FILTER (WHERE t.state = 'FRAUD_SUSPECTED')
		 FROM days d
		 LEFT JOIN transactions t
		   ON t.merchant_id = $1
		  AND (t.occurred_at AT TIME ZONE 'UTC')::date = d.day
		 GROUP BY d.day
		 ORDER BY d.day`, merchantID, fromText, toText)
	if err != nil {
		return DashboardMetrics{}, err
	}
	for series.Next() {
		var point MetricPoint
		if err := series.Scan(&point.Day, &point.VerifiedCount, &point.VerifiedPaisa,
			&point.ReceivedCount, &point.RejectedCount, &point.UnderReviewCount,
			&point.SuspiciousCount); err != nil {
			series.Close()
			return DashboardMetrics{}, err
		}
		metrics.Series = append(metrics.Series, point)
	}
	series.Close()
	if err := series.Err(); err != nil {
		return DashboardMetrics{}, err
	}

	stateRows, err := s.grouped(ctx,
		`SELECT t.state, count(*), COALESCE(sum(t.amount_paisa), 0),
		        count(*) FILTER (WHERE t.state = 'VERIFIED')
		 FROM transactions t
		 WHERE t.merchant_id = $1 AND `+windowFilter+`
		 GROUP BY t.state
		 ORDER BY t.state`, merchantID, fromText, toText)
	if err != nil {
		return DashboardMetrics{}, err
	}
	metrics.ByState = stateRows

	providerRows, err := s.grouped(ctx,
		`SELECT t.provider, count(*), COALESCE(sum(t.amount_paisa), 0),
		        count(*) FILTER (WHERE t.state = 'VERIFIED')
		 FROM transactions t
		 WHERE t.merchant_id = $1 AND `+windowFilter+`
		 GROUP BY t.provider
		 ORDER BY t.provider`, merchantID, fromText, toText)
	if err != nil {
		return DashboardMetrics{}, err
	}
	metrics.ByProvider = providerRows

	// The totals are the sum of the state breakdown, so the two can never
	// disagree.
	for _, row := range metrics.ByState {
		metrics.TotalTransactions += row.Count
		switch row.Key {
		case StateVerified:
			metrics.VerifiedPayments = row.Count
			metrics.VerifiedAmountPaisa = row.AmountPaisa
		case StateRejected, StateSenderRejected:
			metrics.RejectedTransactions += row.Count
		case StateUnderReview:
			metrics.UnderReview = row.Count
		case StateFraudSuspected:
			metrics.Suspicious = row.Count
		}
	}
	decided := metrics.VerifiedPayments + metrics.RejectedTransactions + metrics.Suspicious
	if decided > 0 {
		metrics.SuccessRate = math.Round(float64(metrics.VerifiedPayments)/float64(decided)*10000) / 10000
	}
	return metrics, nil
}

// grouped runs a query whose rows are (key, count, amount, verified) triples.
func (s *Store) grouped(ctx context.Context, query string, args ...any) ([]BreakdownRow, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BreakdownRow, 0, 4)
	for rows.Next() {
		var row BreakdownRow
		if err := rows.Scan(&row.Key, &row.Count, &row.AmountPaisa, &row.Verified); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
