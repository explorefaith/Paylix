DROP INDEX IF EXISTS checkout_sessions_order_idx;
DROP INDEX IF EXISTS checkout_sessions_merchant_idx;
DROP TABLE IF EXISTS checkout_sessions;

-- Any key left holding 'checkout' keeps a scope the old constraint rejects, so
-- those scopes are narrowed to their remaining usable purpose first. A key whose
-- only scope was 'checkout' becomes a 'verify' key, which is the documented
-- default rather than a scope-less key the constraint refuses.
UPDATE api_keys SET scopes = ARRAY['verify']::text[] WHERE scopes = ARRAY['checkout']::text[];
UPDATE api_keys SET scopes = array_remove(scopes, 'checkout') WHERE 'checkout' = ANY(scopes);

ALTER TABLE api_keys DROP CONSTRAINT api_keys_scopes_check;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_scopes_check
  CHECK (scopes <@ ARRAY['verify', 'read']::text[] AND coalesce(array_length(scopes, 1), 0) >= 1);
