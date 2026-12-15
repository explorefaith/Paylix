-- Mirrors server/migrations/000015.
-- Per-merchant risk thresholds. The scoring table is fixed; each merchant moves
-- the two level boundaries: from which risk level a payment goes to review, and
-- from which level it is quarantined. The defaults reproduce the original policy.

ALTER TABLE merchants
  ADD COLUMN risk_review_from text NOT NULL DEFAULT 'low',
  ADD COLUMN risk_quarantine_from text NOT NULL DEFAULT 'high',
  ADD CONSTRAINT merchants_risk_review_from_check CHECK (risk_review_from IN ('low', 'medium', 'elevated', 'high')),
  ADD CONSTRAINT merchants_risk_quarantine_from_check CHECK (risk_quarantine_from IN ('medium', 'elevated', 'high', 'critical')),
  ADD CONSTRAINT merchants_risk_order_check CHECK (
    array_position(ARRAY['low', 'medium', 'elevated', 'high', 'critical'], risk_quarantine_from) >
    array_position(ARRAY['low', 'medium', 'elevated', 'high', 'critical'], risk_review_from));
