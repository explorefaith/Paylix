-- SwipPay hosted schema is also kept here for the Supabase CLI.
-- The Go API runs server/migrations; keep this file in sync with version 9.
-- Mirrors server/migrations/000009.

-- Hosted checkout: a publishable key scope and the sessions a buyer pays against.
--
-- A checkout session is the server-side answer to "this merchant expects this
-- amount for this order". The buyer's browser never states the amount: it
-- receives a token that stands for one amount and one order, and the only thing
-- it can send back is a TrxID. That is what stops a popup from being talked into
-- settling a Tk 10,000 order with a Tk 1 payment.
--
-- 1. `checkout` joins the scope vocabulary. A publishable (`pk_`) key carries it
--    and nothing else, so the key a merchant embeds in their shop page can open
--    a session and can do nothing else at all. Existing keys keep the default
--    ARRAY['verify'] and are unaffected.
ALTER TABLE api_keys DROP CONSTRAINT api_keys_scopes_check;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_scopes_check
  CHECK (scopes <@ ARRAY['verify', 'read', 'checkout']::text[] AND coalesce(array_length(scopes, 1), 0) >= 1);

-- 2. The sessions.
--
--    `token_hash` is a SHA-256, never the token: a database read cannot replay a
--    live checkout link. `expected_amount_paisa` is fixed here, at creation, from
--    the merchant's own API call.
--
--    The states are:
--      OPEN      waiting for the buyer
--      VERIFIED  the payment was approved; `transaction_id` names it
--      FAILED    a terminal refusal: amount mismatch, an already-used TrxID or a
--                payment the monitoring side rejected
--      REVIEW    the payment is real but held for a merchant review
--      EXPIRED   the window closed before a decision
--
--    Only `OPEN` is retryable, which is what makes a `not_found` — the SMS has
--    not arrived yet — a normal step rather than a failure. Every other state is
--    terminal, and the underlying order state machine is idempotent besides, so
--    a buyer cannot re-decide a session by sending the same request twice.
CREATE TABLE checkout_sessions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  order_id text NOT NULL,
  token_hash bytea NOT NULL UNIQUE,
  expected_amount_paisa bigint NOT NULL,
  state text NOT NULL DEFAULT 'OPEN',
  provider text,
  trx_id text,
  result text,
  transaction_id uuid REFERENCES transactions(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL,
  completed_at timestamptz,
  CONSTRAINT checkout_sessions_order_check CHECK (order_id ~ '^[A-Za-z0-9_.:/-]{1,64}$'),
  CONSTRAINT checkout_sessions_amount_check CHECK (expected_amount_paisa > 0),
  CONSTRAINT checkout_sessions_state_check CHECK (state IN ('OPEN', 'VERIFIED', 'FAILED', 'REVIEW', 'EXPIRED'))
);

-- The dashboard and the merchant's own list read the newest first; the token
-- lookup uses the unique index above.
CREATE INDEX checkout_sessions_merchant_idx ON checkout_sessions (merchant_id, created_at DESC);

-- One order can be opened more than once — a buyer who closed the popup and came
-- back gets a new link — so this is an ordinary index. What keeps a second link
-- from settling the same payment twice is the order's own state machine, not
-- this table.
CREATE INDEX checkout_sessions_order_idx ON checkout_sessions (merchant_id, order_id);
