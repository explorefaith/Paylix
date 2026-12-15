-- SwipPay hosted schema is also kept here for the Supabase CLI.
-- The Go API runs server/migrations; keep this file in sync with version 10.
-- Mirrors server/migrations/000010.

-- Account recovery: proving who you are when you have lost your password.
--
-- Until now SwipPay had no way back into an account. There was no email verification, no password
-- reset and no recovery at all, so a forgotten password — or a lost second factor — meant the
-- account, its devices and its payment history were gone. This migration adds the two things that
-- close that: a way to mark an inbox as proven, and one-time tokens that stand in for "the owner of
-- this inbox asked us to".
--
-- 1. Verification markers on both principals. The login resolves an owner row or a member row
--    (findPrincipal), so a reset has to work for either. Verification is soft by design: it never
--    blocks sign-in, it only shows the dashboard a reminder with a resend button. Existing
--    accounts are unverified until they prove their inbox, which is announced rather than enforced.
ALTER TABLE merchants ADD COLUMN email_verified_at timestamptz;
ALTER TABLE merchant_members ADD COLUMN email_verified_at timestamptz;

-- 2. One-time tokens, for the two jobs an inbox can vouch for.
--
--    Only the SHA-256 of the token is stored (never the token), expiry is checked at consume time,
--    and used_at makes each token single-use: the consume is one conditional UPDATE, so two
--    submissions of the same link cannot both succeed even at the same moment.
--
--    `purpose` matters. A verification token must never be able to reset a password, which is the
--    whole reason an inbox is trusted — so the purpose is part of what a consume checks, not a hint
--    the caller passes along.
--
--    merchant_id is NOT NULL (the account the token acts on always exists), while member_id is
--    NULL for the owner, who has no member row. That pair is the same shape totp_credentials uses.
CREATE TABLE auth_tokens (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  member_id uuid,
  purpose text NOT NULL,
  token_hash bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  used_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT auth_tokens_purpose_check CHECK (purpose IN ('email_verify', 'password_reset')),
  CONSTRAINT auth_tokens_member_fk
    FOREIGN KEY (merchant_id, member_id) REFERENCES merchant_members (merchant_id, id) ON DELETE CASCADE
);

-- The dashboard asks "does this principal have a live token", and cleanup deletes by expiry. The
-- hash lookup has its unique index above.
CREATE INDEX auth_tokens_merchant_idx ON auth_tokens (merchant_id, created_at DESC);
CREATE INDEX auth_tokens_expires_idx ON auth_tokens (expires_at) WHERE used_at IS NULL;
