-- Workspace queries: API key scopes and expiry, and the indexes the dashboard's
-- search, sorting and pagination need.

-- 1. API keys can be limited in purpose and can expire. Existing keys keep the
--    full 'verify' scope and never expire, so nothing that works today changes.
ALTER TABLE api_keys
  ADD COLUMN scopes text[] NOT NULL DEFAULT ARRAY['verify']::text[],
  ADD COLUMN expires_at timestamptz,
  ADD CONSTRAINT api_keys_scopes_check
    CHECK (scopes <@ ARRAY['verify', 'read']::text[] AND coalesce(array_length(scopes, 1), 0) >= 1);
CREATE INDEX api_keys_merchant_created_idx ON api_keys (merchant_id, created_at DESC);

-- 2. Search and sort indexes. Free-text search runs ILIKE over one merchant's
--    rows: these btree indexes help exact and prefix matches but not a leading
--    wildcard scan, which stays a sequential scan over the merchant's own rows.
--    That is acceptable at this size and is listed as a limitation in
--    docs/monitoring.md.
CREATE INDEX transactions_trx_upper_idx ON transactions (merchant_id, upper(trx_id));
CREATE INDEX transactions_reference_lower_idx ON transactions (merchant_id, lower(reference));
CREATE INDEX transactions_sender_idx ON transactions (merchant_id, sender_number);
CREATE INDEX transactions_provider_created_idx ON transactions (merchant_id, provider, created_at DESC);

CREATE INDEX payment_orders_order_lower_idx ON payment_orders (merchant_id, lower(order_id));
CREATE INDEX payment_orders_updated_idx ON payment_orders (merchant_id, updated_at DESC);

CREATE INDEX sms_evidence_sender_lower_idx ON sms_evidence (merchant_id, lower(sender_address));
CREATE INDEX sms_evidence_received_idx ON sms_evidence (merchant_id, received_at DESC);

CREATE INDEX fraud_events_kind_created_idx ON fraud_events (merchant_id, kind, created_at DESC);
