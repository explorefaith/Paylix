-- SwipPay hosted schema is also kept here for the Supabase CLI.
-- The Go API runs server/migrations; keep this file in sync with version 19.
-- Mirrors server/migrations/000019_checkout_orders.

-- Orders a merchant's server has registered before a publishable key may open
-- a checkout window for them. This stops a public pk_ key from choosing an
-- arbitrary order id and amount.
CREATE TABLE checkout_orders (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  order_id text NOT NULL,
  amount_paisa bigint NOT NULL,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT checkout_orders_order_check CHECK (order_id ~ '^[A-Za-z0-9_.:/-]{1,64}$'),
  CONSTRAINT checkout_orders_amount_check CHECK (amount_paisa > 0),
  CONSTRAINT checkout_orders_merchant_order_unique UNIQUE (merchant_id, order_id)
);

CREATE INDEX checkout_orders_merchant_expires_idx ON checkout_orders (merchant_id, expires_at);
