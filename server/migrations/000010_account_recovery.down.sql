DROP INDEX IF EXISTS auth_tokens_expires_idx;
DROP INDEX IF EXISTS auth_tokens_merchant_idx;
DROP TABLE IF EXISTS auth_tokens;

ALTER TABLE merchant_members DROP COLUMN IF EXISTS email_verified_at;
ALTER TABLE merchants DROP COLUMN IF EXISTS email_verified_at;
