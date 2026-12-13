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

-- 1. Members. A member never owns the merchant, so deleting the merchant removes
--    them. `status` starts as `invited` and only an accepted invitation activates
--    the row.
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
  -- Lets other tables point at (merchant_id, id) and so prove that a member
  -- belongs to the same merchant.
  UNIQUE (merchant_id, id)
);
CREATE INDEX merchant_members_merchant_idx ON merchant_members (merchant_id, status);

-- 2. Invitations. There is no mailer in this project, so an invitation is a
--    one-time code the owner shares by hand, the same shape as a device pairing
--    code: stored only as a SHA-256 hash, expiring, and consumed once.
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

-- 3. Two-factor credentials. The owner has a `merchants` row but no member row,
--    so a credential belongs to exactly one of the two. The composite foreign key
--    ties a member credential to the right merchant. Recovery codes are stored
--    hashed and are single use.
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

-- 4. Sessions say who they belong to and what they may do, so the dashboard can
--    list and revoke them and the API can gate writes by role. Rows that already
--    exist all belong to owners, which is what the default records.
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

-- 5. The delivery log has to show why a delivery failed, and a replayed delivery
--    points back at the one it repeats.
ALTER TABLE webhook_deliveries
  ADD COLUMN response_body text,
  ADD COLUMN error text,
  ADD COLUMN replayed_from uuid REFERENCES webhook_deliveries(id) ON DELETE SET NULL;
CREATE INDEX webhook_deliveries_log_idx ON webhook_deliveries (webhook_id, created_at DESC);

-- 6. Audit rows now name the member that acted. `audit_logs.actor_type` already
--    allows 'user'; the actor id is the member id when a member acted, and the
--    merchant id when the owner did.
