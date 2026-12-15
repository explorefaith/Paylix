-- SwipPay hosted schema is also kept here for the Supabase CLI.
-- The Go API runs server/migrations; keep this file in sync with version 11.
-- Mirrors server/migrations/000011.

-- Recovery codes: the same one-time token the email link carries, offered as a
-- six-digit code for someone who cannot or does not want to follow the link.
--
-- The code is not a second token type. It hangs off the auth_tokens row, so a
-- code and its link stand for exactly the same reset (or verification): using
-- either one spends the row and kills the other.
--
-- Only the SHA-256 of the code is stored. The safety comes from the attempt
-- counter: `attempts` is incremented on every submission and the row stops
-- being accepted at five.
ALTER TABLE auth_tokens ADD COLUMN code_hash bytea;
ALTER TABLE auth_tokens ADD COLUMN attempts integer NOT NULL DEFAULT 0;

CREATE INDEX auth_tokens_code_idx ON auth_tokens (merchant_id, member_id, purpose)
  WHERE used_at IS NULL AND code_hash IS NOT NULL;