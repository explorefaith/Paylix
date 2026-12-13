-- Reverse of 000007_workspace_queries.up.sql.

DROP INDEX fraud_events_kind_created_idx;
DROP INDEX sms_evidence_received_idx;
DROP INDEX sms_evidence_sender_lower_idx;
DROP INDEX payment_orders_updated_idx;
DROP INDEX payment_orders_order_lower_idx;
DROP INDEX transactions_provider_created_idx;
DROP INDEX transactions_sender_idx;
DROP INDEX transactions_reference_lower_idx;
DROP INDEX transactions_trx_upper_idx;
DROP INDEX api_keys_merchant_created_idx;

ALTER TABLE api_keys
  DROP CONSTRAINT api_keys_scopes_check,
  DROP COLUMN expires_at,
  DROP COLUMN scopes;
