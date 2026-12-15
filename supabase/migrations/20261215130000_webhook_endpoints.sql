-- Mirrors server/migrations/000014.
-- More than one webhook endpoint per merchant. The old one-row-per-merchant
-- rule was a launch limit, not a design one: each endpoint has its own signing
-- secret and its own delivery rows, and every active endpoint receives a copy
-- of each event. The first existing row becomes the default endpoint.

ALTER TABLE webhooks DROP CONSTRAINT webhooks_merchant_id_key;
ALTER TABLE webhooks ADD COLUMN name text NOT NULL DEFAULT 'Default';
ALTER TABLE webhooks ADD CONSTRAINT webhooks_name_check CHECK (char_length(name) BETWEEN 1 AND 80);
CREATE INDEX webhooks_merchant_idx ON webhooks (merchant_id, created_at);
