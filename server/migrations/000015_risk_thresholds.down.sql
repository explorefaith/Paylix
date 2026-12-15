ALTER TABLE merchants
  DROP CONSTRAINT merchants_risk_order_check,
  DROP CONSTRAINT merchants_risk_quarantine_from_check,
  DROP CONSTRAINT merchants_risk_review_from_check,
  DROP COLUMN risk_quarantine_from,
  DROP COLUMN risk_review_from;
