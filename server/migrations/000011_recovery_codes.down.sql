DROP INDEX IF EXISTS auth_tokens_code_idx;
ALTER TABLE auth_tokens DROP COLUMN IF EXISTS attempts;
ALTER TABLE auth_tokens DROP COLUMN IF EXISTS code_hash;