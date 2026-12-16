-- SwipPay initial schema for Supabase (Postgres 15/16).
-- Run once in Supabase SQL Editor, or via `supabase db push`.
-- App connects directly as `postgres` role; RLS stays DISABLED on purpose:
-- the Go API is the only client and enforces tenant isolation in queries.
-- Do NOT expose these tables via PostgREST/anon key.

CREATE TABLE merchants (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT merchants_email_lower CHECK (email = lower(email))
);

CREATE TABLE sessions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  token_hash bytea NOT NULL UNIQUE,
  csrf_token text NOT NULL,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_merchant_idx ON sessions (merchant_id);
CREATE INDEX sessions_expires_idx ON sessions (expires_at);

CREATE TABLE devices (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  name text NOT NULL,
  secret_encrypted bytea NOT NULL,
  last_seen_at timestamptz,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX devices_merchant_idx ON devices (merchant_id);

CREATE TABLE pairing_codes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  code_hash bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  used_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX pairing_codes_merchant_idx ON pairing_codes (merchant_id);

CREATE TABLE allowed_senders (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  provider text NOT NULL,
  sender_id text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT allowed_senders_provider_check CHECK (provider IN ('bkash', 'nagad')),
  CONSTRAINT allowed_senders_sender_check CHECK (sender_id ~ '^[A-Za-z0-9+ -]{3,32}$'),
  UNIQUE (merchant_id, provider, sender_id)
);

CREATE TABLE api_keys (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  name text NOT NULL,
  prefix text NOT NULL,
  key_hash bytea NOT NULL UNIQUE,
  last_used_at timestamptz,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX api_keys_merchant_idx ON api_keys (merchant_id);
CREATE INDEX api_keys_prefix_idx ON api_keys (prefix);

CREATE TABLE messages (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  device_id uuid REFERENCES devices(id) ON DELETE SET NULL,
  provider text NOT NULL,
  raw_encrypted bytea NOT NULL,
  status text NOT NULL,
  received_at timestamptz NOT NULL,
  delete_after timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT messages_provider_check CHECK (provider IN ('bkash', 'nagad')),
  CONSTRAINT messages_status_check CHECK (status IN ('parsed', 'unparsed'))
);
CREATE INDEX messages_merchant_received_idx ON messages (merchant_id, received_at DESC);
CREATE INDEX messages_delete_after_idx ON messages (delete_after);

CREATE TABLE transactions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  provider text NOT NULL,
  trx_id text NOT NULL,
  amount_paisa bigint NOT NULL,
  sender_number text NOT NULL,
  reference text NOT NULL DEFAULT '',
  occurred_at timestamptz NOT NULL,
  claimed_order_id text,
  claimed_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT transactions_provider_check CHECK (provider IN ('bkash', 'nagad')),
  CONSTRAINT transactions_amount_check CHECK (amount_paisa > 0),
  CONSTRAINT transactions_claim_pair CHECK ((claimed_order_id IS NULL) = (claimed_at IS NULL)),
  UNIQUE (merchant_id, provider, trx_id)
);
CREATE INDEX transactions_merchant_created_idx ON transactions (merchant_id, created_at DESC);

CREATE TABLE verifications (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  order_id text NOT NULL,
  provider text NOT NULL,
  trx_id text NOT NULL,
  amount_paisa bigint NOT NULL,
  result text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT verifications_provider_check CHECK (provider IN ('bkash', 'nagad')),
  CONSTRAINT verifications_amount_check CHECK (amount_paisa > 0),
  CONSTRAINT verifications_result_check CHECK (result IN ('verified', 'not_found', 'amount_mismatch', 'already_used')),
  UNIQUE (merchant_id, order_id)
);
CREATE INDEX verifications_merchant_created_idx ON verifications (merchant_id, created_at DESC);

CREATE TABLE webhooks (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL UNIQUE REFERENCES merchants(id) ON DELETE CASCADE,
  url text NOT NULL,
  secret_encrypted bytea NOT NULL,
  active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE webhook_deliveries (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  webhook_id uuid NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
  event text NOT NULL,
  payload jsonb NOT NULL,
  status_code integer,
  attempt integer NOT NULL DEFAULT 0,
  next_attempt_at timestamptz NOT NULL DEFAULT now(),
  delivered_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX webhook_deliveries_pending_idx ON webhook_deliveries (next_attempt_at) WHERE delivered_at IS NULL;

CREATE TABLE nonces (
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  nonce text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (device_id, nonce)
);
CREATE INDEX nonces_created_idx ON nonces (created_at);

-- migration 000002: case-insensitive sender uniqueness
ALTER TABLE allowed_senders DROP CONSTRAINT allowed_senders_merchant_id_provider_sender_id_key;
CREATE UNIQUE INDEX allowed_senders_merchant_provider_sender_key
  ON allowed_senders (merchant_id, provider, lower(sender_id));
