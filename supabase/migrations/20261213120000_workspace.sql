-- SwipPay hosted schema is also kept here for the Supabase CLI.
-- The Go API runs server/migrations; keep this file in sync with version 7.
-- Mirrors server/migrations/000006 and 000007.

-- Workspace: more than one person per merchant, one-time invitations, two-factor
-- credentials, session metadata, and a readable webhook delivery log.
--
-- The account model was one login per merchant: the `merchants` row *is* the
-- owner. That row stays exactly as it is, and members are added beside it, so
-- existing accounts, devices, API keys and sessions keep working unchanged.
--
-- Roles:
--   owner    - the `merchants` row itself. Everything, including the team.
--   admin    - manages keys, the webhook and the team; cannot remove the owner.
--   operator - reviews payments and resolves fraud; cannot change settings.
--   viewer   - read only.

CREATE TABLE merchant_members (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  email text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  role text NOT NULL,
  status text NOT NULL DEFAULT 'invited',
  last_login_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT merchant_members_email_lower CHECK (email = lower(email)),
  CONSTRAINT merchant_members_role_check CHECK (role IN ('admin', 'operator', 'viewer')),
  CONSTRAINT merchant_members_status_check CHECK (status IN ('invited', 'active', 'revoked')),
  UNIQUE (merchant_id, id)
);
CREATE INDEX merchant_members_merchant_idx ON merchant_members (merchant_id, status);

CREATE TABLE member_invites (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  email text NOT NULL,
  role text NOT NULL,
  code_hash bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  accepted_at timestamptz,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT member_invites_email_lower CHECK (email = lower(email)),
  CONSTRAINT member_invites_role_check CHECK (role IN ('admin', 'operator', 'viewer'))
);
CREATE INDEX member_invites_merchant_idx ON member_invites (merchant_id, created_at DESC);
CREATE INDEX member_invites_pending_idx ON member_invites (email)
  WHERE accepted_at IS NULL AND revoked_at IS NULL;

CREATE TABLE totp_credentials (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  member_id uuid,
  secret_encrypted bytea NOT NULL,
  confirmed_at timestamptz,
  recovery_code_hashes bytea[] NOT NULL DEFAULT '{}',
  last_used_step bigint,
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (merchant_id, member_id)
    REFERENCES merchant_members (merchant_id, id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX totp_credentials_owner_unique ON totp_credentials (merchant_id)
  WHERE member_id IS NULL;
CREATE UNIQUE INDEX totp_credentials_member_unique ON totp_credentials (member_id)
  WHERE member_id IS NOT NULL;

ALTER TABLE sessions
  ADD COLUMN member_id uuid,
  ADD COLUMN role text NOT NULL DEFAULT 'owner',
  ADD COLUMN user_agent text,
  ADD COLUMN ip text,
  ADD COLUMN last_seen_at timestamptz,
  ADD COLUMN revoked_at timestamptz,
  ADD CONSTRAINT sessions_role_check CHECK (role IN ('owner', 'admin', 'operator', 'viewer')),
  ADD CONSTRAINT sessions_member_fk FOREIGN KEY (merchant_id, member_id)
    REFERENCES merchant_members (merchant_id, id) ON DELETE CASCADE;
CREATE INDEX sessions_member_idx ON sessions (member_id) WHERE member_id IS NOT NULL;
CREATE INDEX sessions_active_idx ON sessions (merchant_id, expires_at DESC) WHERE revoked_at IS NULL;

ALTER TABLE webhook_deliveries
  ADD COLUMN response_body text,
  ADD COLUMN error text,
  ADD COLUMN replayed_from uuid REFERENCES webhook_deliveries(id) ON DELETE SET NULL;
CREATE INDEX webhook_deliveries_log_idx ON webhook_deliveries (webhook_id, created_at DESC);

-- Workspace queries: API key scopes and expiry, and the indexes the dashboard's
-- search, sorting and pagination need.

ALTER TABLE api_keys
  ADD COLUMN scopes text[] NOT NULL DEFAULT ARRAY['verify']::text[],
  ADD COLUMN expires_at timestamptz,
  ADD CONSTRAINT api_keys_scopes_check
    CHECK (scopes <@ ARRAY['verify', 'read']::text[] AND coalesce(array_length(scopes, 1), 0) >= 1);
CREATE INDEX api_keys_merchant_created_idx ON api_keys (merchant_id, created_at DESC);

CREATE INDEX transactions_trx_upper_idx ON transactions (merchant_id, upper(trx_id));
CREATE INDEX transactions_reference_lower_idx ON transactions (merchant_id, lower(reference));
CREATE INDEX transactions_sender_idx ON transactions (merchant_id, sender_number);
CREATE INDEX transactions_provider_created_idx ON transactions (merchant_id, provider, created_at DESC);

CREATE INDEX payment_orders_order_lower_idx ON payment_orders (merchant_id, lower(order_id));
CREATE INDEX payment_orders_updated_idx ON payment_orders (merchant_id, updated_at DESC);

CREATE INDEX sms_evidence_sender_lower_idx ON sms_evidence (merchant_id, lower(sender_address));
CREATE INDEX sms_evidence_received_idx ON sms_evidence (merchant_id, received_at DESC);

CREATE INDEX fraud_events_kind_created_idx ON fraud_events (merchant_id, kind, created_at DESC);
