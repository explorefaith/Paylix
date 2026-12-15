-- Mirrors server/migrations/000016.
-- Manual refund and cancel records. A row records that a merchant marked a
-- payment as refunded; it never moves money and never changes transactions.state.
-- A fully refunded payment cannot settle another order.

CREATE TABLE refunds (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  transaction_id uuid NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
  amount_paisa bigint NOT NULL CHECK (amount_paisa > 0),
  reason text NOT NULL CHECK (char_length(btrim(reason)) BETWEEN 2 AND 500),
  reference text NOT NULL CHECK (char_length(btrim(reference)) BETWEEN 2 AND 120),
  actor_type text NOT NULL DEFAULT 'user' CHECK (actor_type IN ('user', 'admin', 'system')),
  actor_id text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX refunds_merchant_transaction_idx ON refunds (merchant_id, transaction_id, created_at DESC);
