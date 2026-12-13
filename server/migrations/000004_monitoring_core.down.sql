-- Reverse of 000004_monitoring_core.up.sql.
ALTER TABLE allowed_senders DROP CONSTRAINT allowed_senders_provider_check;
ALTER TABLE allowed_senders ADD CONSTRAINT allowed_senders_provider_check CHECK (provider IN ('bkash', 'nagad'));

ALTER TABLE verifications DROP CONSTRAINT verifications_provider_check;
ALTER TABLE verifications ADD CONSTRAINT verifications_provider_check CHECK (provider IN ('bkash', 'nagad'));

ALTER TABLE transactions DROP CONSTRAINT transactions_provider_check;
ALTER TABLE transactions ADD CONSTRAINT transactions_provider_check CHECK (provider IN ('bkash', 'nagad'));

ALTER TABLE messages DROP CONSTRAINT messages_provider_check;
ALTER TABLE messages ADD CONSTRAINT messages_provider_check CHECK (provider IN ('bkash', 'nagad'));

DROP TABLE audit_logs;
DROP TABLE restricted_identifiers;
DROP TABLE fraud_events;
DROP TABLE payment_orders;

DROP INDEX transactions_state_idx;
DROP INDEX transactions_fingerprint_unique;
ALTER TABLE transactions DROP CONSTRAINT transactions_risk_score_check;
ALTER TABLE transactions DROP CONSTRAINT transactions_confidence_check;
ALTER TABLE transactions DROP CONSTRAINT transactions_risk_level_check;
ALTER TABLE transactions DROP CONSTRAINT transactions_state_check;
ALTER TABLE transactions
  DROP COLUMN review_verification_ref,
  DROP COLUMN review_note,
  DROP COLUMN reviewed_at,
  DROP COLUMN fingerprint,
  DROP COLUMN confidence,
  DROP COLUMN risk_level,
  DROP COLUMN risk_score,
  DROP COLUMN state;

DROP TABLE sms_evidence;
DROP TABLE trusted_senders;

ALTER TABLE devices DROP CONSTRAINT devices_config_version_check;
ALTER TABLE devices
  DROP COLUMN last_heartbeat_at,
  DROP COLUMN monitoring_enabled,
  DROP COLUMN config_version,
  DROP COLUMN app_version,
  DROP COLUMN platform;

DROP TABLE provider_catalog;
