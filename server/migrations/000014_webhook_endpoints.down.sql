-- Back to one endpoint per merchant: keep the oldest, remove the rest, then
-- restore the unique constraint. Deliveries of removed endpoints go with them.
DELETE FROM webhooks w
USING webhooks older
WHERE w.merchant_id = older.merchant_id
  AND (older.created_at, older.id) < (w.created_at, w.id);

DROP INDEX webhooks_merchant_idx;
ALTER TABLE webhooks DROP CONSTRAINT webhooks_name_check;
ALTER TABLE webhooks DROP COLUMN name;
ALTER TABLE webhooks ADD CONSTRAINT webhooks_merchant_id_key UNIQUE (merchant_id);
