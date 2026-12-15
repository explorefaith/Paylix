package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// RiskThresholds are the merchant's two risk level boundaries.
type RiskThresholds struct {
	ReviewFrom     string `json:"review_from"`
	QuarantineFrom string `json:"quarantine_from"`
}

func (s *Store) GetRiskThresholds(ctx context.Context, merchantID string) (RiskThresholds, error) {
	var thresholds RiskThresholds
	err := s.pool.QueryRow(ctx,
		`SELECT risk_review_from, risk_quarantine_from FROM merchants WHERE id = $1`, merchantID).
		Scan(&thresholds.ReviewFrom, &thresholds.QuarantineFrom)
	if errors.Is(err, pgx.ErrNoRows) {
		return RiskThresholds{}, ErrNotFound
	}
	return thresholds, err
}

func (s *Store) SetRiskThresholds(ctx context.Context, merchantID string, thresholds RiskThresholds) (RiskThresholds, error) {
	var stored RiskThresholds
	err := s.pool.QueryRow(ctx,
		`UPDATE merchants SET risk_review_from = $2, risk_quarantine_from = $3
		 WHERE id = $1 RETURNING risk_review_from, risk_quarantine_from`,
		merchantID, thresholds.ReviewFrom, thresholds.QuarantineFrom).
		Scan(&stored.ReviewFrom, &stored.QuarantineFrom)
	if errors.Is(err, pgx.ErrNoRows) {
		return RiskThresholds{}, ErrNotFound
	}
	return stored, err
}
