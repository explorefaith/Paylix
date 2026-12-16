DROP INDEX IF EXISTS transactions_merchant_risk_level_idx;
DROP INDEX IF EXISTS transactions_merchant_risk_score_idx;
DROP INDEX IF EXISTS transactions_merchant_state_idx;
DROP INDEX IF EXISTS transactions_merchant_amount_idx;
DROP INDEX IF EXISTS transactions_merchant_occurred_idx;

ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_risk_factors_array;

ALTER TABLE transactions
  DROP COLUMN IF EXISTS updated_at,
  DROP COLUMN IF EXISTS verified_by,
  DROP COLUMN IF EXISTS risk_rule_version,
  DROP COLUMN IF EXISTS risk_factors;
