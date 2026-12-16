-- Transaction workspace: persist the risk factors and rule version that produced
-- the score, record who verified a payment, and index the server-side list sorts.

ALTER TABLE transactions
  ADD COLUMN risk_factors jsonb NOT NULL DEFAULT '[]'::jsonb,
  ADD COLUMN risk_rule_version text NOT NULL DEFAULT 'v1',
  ADD COLUMN verified_by text,
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();

ALTER TABLE transactions
  ADD CONSTRAINT transactions_risk_factors_array CHECK (jsonb_typeof(risk_factors) = 'array');

CREATE INDEX transactions_merchant_occurred_idx ON transactions (merchant_id, occurred_at DESC, id DESC);
CREATE INDEX transactions_merchant_amount_idx ON transactions (merchant_id, amount_paisa DESC, id DESC);
CREATE INDEX transactions_merchant_state_idx ON transactions (merchant_id, state, occurred_at DESC, id DESC);
CREATE INDEX transactions_merchant_risk_score_idx ON transactions (merchant_id, risk_score DESC, id DESC);
CREATE INDEX transactions_merchant_risk_level_idx ON transactions (merchant_id, risk_level);
