-- SwipPay hosted schema is also kept here for the Supabase CLI.
-- The Go API runs server/migrations; keep this file in sync with version 5.
-- Mirrors server/migrations/000004 and 000005.

-- Monitoring core: provider catalog, device driven trust, SMS evidence,
-- the payment state machine, fraud review and the audit trail.

-- 1. Provider catalog. This is server-side (admin owned) provider configuration.
--    The sender_addresses values below are UNVERIFIED PLACEHOLDERS: no real
--    anonymised provider message has been available to confirm them. Replace
--    them with addresses observed on a real device before relying on them.
CREATE TABLE provider_catalog (
  provider text PRIMARY KEY,
  display_name text NOT NULL,
  enabled boolean NOT NULL DEFAULT true,
  sender_addresses text[] NOT NULL DEFAULT '{}',
  parser_version text NOT NULL DEFAULT 'v1',
  min_amount_paisa bigint NOT NULL DEFAULT 100,
  max_amount_paisa bigint NOT NULL DEFAULT 10000000000,
  confirmed boolean NOT NULL DEFAULT false,
  notes text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT provider_catalog_key_check CHECK (provider ~ '^[a-z][a-z0-9_]{2,31}$'),
  CONSTRAINT provider_catalog_amount_check CHECK (min_amount_paisa > 0 AND max_amount_paisa > min_amount_paisa)
);

INSERT INTO provider_catalog (provider, display_name, sender_addresses, confirmed, notes) VALUES
  ('bkash', 'bKash', ARRAY['bkash', 'bKash'], false,
   'Unconfirmed: no real anonymised bKash message has been tested. sender_addresses are placeholders.'),
  ('nagad', 'Nagad', ARRAY['nagad', 'Nagad'], false,
   'Unconfirmed: no real anonymised Nagad message has been tested. sender_addresses are placeholders.'),
  ('rocket', 'Rocket (DBBL)', ARRAY['rocket', 'Rocket'], false,
   'Unconfirmed: no real anonymised Rocket message has been tested. sender_addresses are placeholders.');

-- 2. Devices carry a configuration version and a monitoring flag so evidence can
--    be tied to the exact phone configuration that produced it.
ALTER TABLE devices
  ADD COLUMN platform text NOT NULL DEFAULT 'android',
  ADD COLUMN app_version text,
  ADD COLUMN config_version integer NOT NULL DEFAULT 1,
  ADD COLUMN monitoring_enabled boolean NOT NULL DEFAULT true,
  ADD COLUMN last_heartbeat_at timestamptz;

ALTER TABLE devices ADD CONSTRAINT devices_config_version_check CHECK (config_version > 0);

-- 3. Trusted senders. This is the single source of truth for SMS trust and it is
--    written only by a signed device request or by a server administrator.
CREATE TABLE trusted_senders (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  device_id uuid REFERENCES devices(id) ON DELETE SET NULL,
  provider text NOT NULL,
  sender_id text NOT NULL,
  status text NOT NULL DEFAULT 'active',
  source text NOT NULL DEFAULT 'app_manual',
  provider_confidence text NOT NULL DEFAULT 'unconfirmed',
  note text,
  last_seen_at timestamptz,
  message_count integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT trusted_senders_status_check CHECK (status IN ('active', 'disabled')),
  CONSTRAINT trusted_senders_source_check CHECK (source IN ('app_inbox', 'app_manual', 'server_admin', 'migrated')),
  CONSTRAINT trusted_senders_confidence_check CHECK (provider_confidence IN ('confirmed', 'catalog', 'unconfirmed')),
  CONSTRAINT trusted_senders_sender_check CHECK (sender_id ~ '^[A-Za-z0-9+ -]{3,32}$'),
  CONSTRAINT trusted_senders_count_check CHECK (message_count >= 0)
);

CREATE UNIQUE INDEX trusted_senders_unique ON trusted_senders (merchant_id, provider, lower(sender_id));
CREATE INDEX trusted_senders_merchant_status_idx ON trusted_senders (merchant_id, status);
CREATE INDEX trusted_senders_device_idx ON trusted_senders (device_id);

-- Preserve the senders that were configured before this migration. The old
-- allowed_senders table stays in place (read only legacy) for one release so a
-- rollback remains possible; nothing reads or writes it after this migration.
INSERT INTO trusted_senders (merchant_id, provider, sender_id, source, provider_confidence, note)
SELECT merchant_id, provider, sender_id, 'migrated', 'unconfirmed',
       'Carried over from the previous web-configured allowed_senders list.'
FROM allowed_senders;

-- 4. SMS evidence. One row per device claim, recording exactly what was claimed
--    and which server-side checks it passed. Message bodies stay in messages,
--    encrypted, under the existing retention job.
CREATE TABLE sms_evidence (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  device_id uuid REFERENCES devices(id) ON DELETE SET NULL,
  message_id uuid REFERENCES messages(id) ON DELETE SET NULL,
  transaction_id uuid REFERENCES transactions(id) ON DELETE SET NULL,
  provider text NOT NULL,
  sender_address text NOT NULL,
  trx_id text,
  amount_paisa bigint,
  payer_number text,
  reference text NOT NULL DEFAULT '',
  occurred_at timestamptz,
  received_at timestamptz NOT NULL,
  fingerprint text,
  config_version integer,
  device_signature_verified boolean NOT NULL DEFAULT false,
  sender_trusted boolean NOT NULL DEFAULT false,
  address_provider_match boolean NOT NULL DEFAULT false,
  parse_status text NOT NULL,
  rejection_reason text,
  risk_score integer NOT NULL DEFAULT 0,
  risk_level text NOT NULL DEFAULT 'none',
  confidence text NOT NULL DEFAULT 'unconfirmed',
  state text NOT NULL DEFAULT 'SMS_RECEIVED',
  delete_after timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT sms_evidence_parse_status_check CHECK (parse_status IN ('parsed', 'unparsed', 'rejected')),
  CONSTRAINT sms_evidence_risk_level_check CHECK (risk_level IN ('none', 'low', 'medium', 'elevated', 'high', 'critical')),
  CONSTRAINT sms_evidence_confidence_check CHECK (confidence IN ('observed', 'derived', 'inferred', 'unconfirmed')),
  CONSTRAINT sms_evidence_state_check CHECK (state IN ('PENDING', 'SMS_RECEIVED', 'SENDER_REJECTED', 'VALIDATION_PENDING',
    'PROVISIONAL_MATCH', 'VERIFIED', 'UNDER_REVIEW', 'REJECTED', 'FRAUD_SUSPECTED')),
  CONSTRAINT sms_evidence_risk_score_check CHECK (risk_score BETWEEN 0 AND 100)
);

CREATE UNIQUE INDEX sms_evidence_fingerprint_unique ON sms_evidence (merchant_id, fingerprint) WHERE fingerprint IS NOT NULL;
CREATE INDEX sms_evidence_merchant_created_idx ON sms_evidence (merchant_id, created_at DESC);
CREATE INDEX sms_evidence_delete_after_idx ON sms_evidence (delete_after);
CREATE INDEX sms_evidence_transaction_idx ON sms_evidence (transaction_id);
CREATE INDEX sms_evidence_trx_idx ON sms_evidence (merchant_id, provider, trx_id);

-- 5. Transaction state machine, risk and fingerprint.
ALTER TABLE transactions
  ADD COLUMN state text NOT NULL DEFAULT 'SMS_RECEIVED',
  ADD COLUMN risk_score integer NOT NULL DEFAULT 0,
  ADD COLUMN risk_level text NOT NULL DEFAULT 'none',
  ADD COLUMN confidence text NOT NULL DEFAULT 'observed',
  ADD COLUMN fingerprint text,
  ADD COLUMN reviewed_at timestamptz,
  ADD COLUMN review_note text,
  ADD COLUMN review_verification_ref text;

ALTER TABLE transactions ADD CONSTRAINT transactions_state_check
  CHECK (state IN ('PENDING', 'SMS_RECEIVED', 'SENDER_REJECTED', 'VALIDATION_PENDING',
    'PROVISIONAL_MATCH', 'VERIFIED', 'UNDER_REVIEW', 'REJECTED', 'FRAUD_SUSPECTED'));
ALTER TABLE transactions ADD CONSTRAINT transactions_risk_level_check
  CHECK (risk_level IN ('none', 'low', 'medium', 'elevated', 'high', 'critical'));
ALTER TABLE transactions ADD CONSTRAINT transactions_confidence_check
  CHECK (confidence IN ('observed', 'derived', 'inferred', 'unconfirmed'));
ALTER TABLE transactions ADD CONSTRAINT transactions_risk_score_check CHECK (risk_score BETWEEN 0 AND 100);

CREATE UNIQUE INDEX transactions_fingerprint_unique ON transactions (merchant_id, fingerprint) WHERE fingerprint IS NOT NULL;
CREATE INDEX transactions_state_idx ON transactions (merchant_id, state, created_at DESC);

-- 6. Payment orders. The order intent the store asked about, tracked so the
--    dashboard can show pending, under review and rejected orders.
CREATE TABLE payment_orders (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  order_id text NOT NULL,
  expected_amount_paisa bigint,
  reference text NOT NULL DEFAULT '',
  state text NOT NULL DEFAULT 'PENDING',
  matched_transaction_id uuid REFERENCES transactions(id) ON DELETE SET NULL,
  risk_score integer NOT NULL DEFAULT 0,
  risk_level text NOT NULL DEFAULT 'none',
  reviewed_at timestamptz,
  review_note text,
  review_verification_ref text,
  first_seen_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT payment_orders_order_check CHECK (order_id ~ '^[A-Za-z0-9_.:/-]{1,64}$'),
  CONSTRAINT payment_orders_amount_check CHECK (expected_amount_paisa IS NULL OR expected_amount_paisa > 0),
  CONSTRAINT payment_orders_state_check CHECK (state IN ('PENDING', 'SMS_RECEIVED', 'SENDER_REJECTED', 'VALIDATION_PENDING',
    'PROVISIONAL_MATCH', 'VERIFIED', 'UNDER_REVIEW', 'REJECTED', 'FRAUD_SUSPECTED')),
  CONSTRAINT payment_orders_risk_level_check CHECK (risk_level IN ('none', 'low', 'medium', 'elevated', 'high', 'critical'))
);

CREATE UNIQUE INDEX payment_orders_unique ON payment_orders (merchant_id, order_id);
CREATE INDEX payment_orders_state_idx ON payment_orders (merchant_id, state, updated_at DESC);
CREATE INDEX payment_orders_matched_idx ON payment_orders (matched_transaction_id);

INSERT INTO payment_orders (merchant_id, order_id, expected_amount_paisa, state, first_seen_at, matched_transaction_id)
SELECT v.merchant_id, v.order_id, v.amount_paisa,
       CASE v.result
         WHEN 'verified' THEN 'VERIFIED'
         WHEN 'amount_mismatch' THEN 'REJECTED'
         WHEN 'already_used' THEN 'REJECTED'
         ELSE 'PENDING'
       END,
       v.created_at,
       (SELECT t.id FROM transactions t
         WHERE t.merchant_id = v.merchant_id AND t.claimed_order_id = v.order_id LIMIT 1)
FROM verifications v
ON CONFLICT DO NOTHING;

-- 7. Fraud events. Each row carries the reason a merchant can read.
CREATE TABLE fraud_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  kind text NOT NULL,
  severity text NOT NULL,
  risk_score integer NOT NULL DEFAULT 0,
  confidence text NOT NULL DEFAULT 'inferred',
  transaction_id uuid REFERENCES transactions(id) ON DELETE SET NULL,
  evidence_id uuid REFERENCES sms_evidence(id) ON DELETE SET NULL,
  order_id text,
  provider text,
  identifier_hash text,
  identifier_masked text,
  detail jsonb NOT NULL DEFAULT '{}'::jsonb,
  state text NOT NULL DEFAULT 'open',
  created_at timestamptz NOT NULL DEFAULT now(),
  resolved_at timestamptz,
  resolution_note text,
  resolution_actor text,
  CONSTRAINT fraud_events_kind_check CHECK (kind IN ('untrusted_sender', 'duplicate_transaction', 'cross_merchant_reuse',
    'invalid_format', 'amount_mismatch', 'invalid_reference', 'repeated_suspicious', 'device_integrity',
    'unusual_pattern', 'restricted_identifier')),
  CONSTRAINT fraud_events_severity_check CHECK (severity IN ('low', 'medium', 'elevated', 'high', 'critical')),
  CONSTRAINT fraud_events_confidence_check CHECK (confidence IN ('observed', 'derived', 'inferred', 'unconfirmed')),
  CONSTRAINT fraud_events_state_check CHECK (state IN ('open', 'resolved', 'dismissed')),
  CONSTRAINT fraud_events_risk_score_check CHECK (risk_score BETWEEN 0 AND 100)
);

CREATE INDEX fraud_events_merchant_created_idx ON fraud_events (merchant_id, created_at DESC);
CREATE INDEX fraud_events_open_idx ON fraud_events (merchant_id, severity) WHERE state = 'open';
CREATE INDEX fraud_events_transaction_idx ON fraud_events (transaction_id);
CREATE UNIQUE INDEX fraud_events_dedupe ON fraud_events (
  merchant_id, kind,
  COALESCE(transaction_id, '00000000-0000-0000-0000-000000000000'::uuid),
  COALESCE(order_id, ''));

-- 8. Restricted payer identifiers. Only a keyed hash and a masked form are kept.
CREATE TABLE restricted_identifiers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  kind text NOT NULL DEFAULT 'payer_number',
  value_hash text NOT NULL,
  value_masked text NOT NULL,
  reason text NOT NULL,
  severity text NOT NULL DEFAULT 'high',
  source_event_id uuid REFERENCES fraud_events(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  lifted_at timestamptz,
  lifted_by text,
  lift_note text,
  CONSTRAINT restricted_identifiers_kind_check CHECK (kind IN ('payer_number')),
  CONSTRAINT restricted_identifiers_severity_check CHECK (severity IN ('low', 'medium', 'elevated', 'high', 'critical'))
);

CREATE UNIQUE INDEX restricted_identifiers_unique ON restricted_identifiers (merchant_id, kind, value_hash);
CREATE INDEX restricted_identifiers_active_idx ON restricted_identifiers (merchant_id, kind) WHERE lifted_at IS NULL;

-- 9. Audit trail. Every trusted-sender change, review action and restriction
--    lift is recorded here.
CREATE TABLE audit_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid REFERENCES merchants(id) ON DELETE CASCADE,
  actor_type text NOT NULL,
  actor_id text,
  action text NOT NULL,
  subject_type text NOT NULL,
  subject_id text,
  detail jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT audit_logs_actor_type_check CHECK (actor_type IN ('device', 'user', 'system', 'admin'))
);

CREATE INDEX audit_logs_merchant_created_idx ON audit_logs (merchant_id, created_at DESC);
CREATE INDEX audit_logs_subject_idx ON audit_logs (merchant_id, subject_type, subject_id);

-- 10. Widen the provider check constraints now that Rocket is a catalog entry.
ALTER TABLE messages DROP CONSTRAINT messages_provider_check;
ALTER TABLE messages ADD CONSTRAINT messages_provider_check CHECK (provider IN ('bkash', 'nagad', 'rocket'));

ALTER TABLE transactions DROP CONSTRAINT transactions_provider_check;
ALTER TABLE transactions ADD CONSTRAINT transactions_provider_check CHECK (provider IN ('bkash', 'nagad', 'rocket'));

ALTER TABLE verifications DROP CONSTRAINT verifications_provider_check;
ALTER TABLE verifications ADD CONSTRAINT verifications_provider_check CHECK (provider IN ('bkash', 'nagad', 'rocket'));

ALTER TABLE allowed_senders DROP CONSTRAINT allowed_senders_provider_check;
ALTER TABLE allowed_senders ADD CONSTRAINT allowed_senders_provider_check CHECK (provider IN ('bkash', 'nagad', 'rocket'));


-- The verify API keeps its original four results and adds the states a payment
-- can now stop in. An order that already has a result keeps returning it.
ALTER TABLE verifications DROP CONSTRAINT verifications_result_check;
ALTER TABLE verifications ADD CONSTRAINT verifications_result_check
  CHECK (result IN ('verified', 'not_found', 'amount_mismatch', 'already_used',
                    'under_review', 'rejected', 'fraud_suspected'));

-- Fraud events are raised per signal, so the same order can hold more than one
-- event of a different kind. Keep the dedupe key but include the signal kind,
-- which the original index already did; this index only adds the evidence link
-- so a rejected message can be traced to its event.
CREATE INDEX fraud_events_evidence_idx ON fraud_events (evidence_id) WHERE evidence_id IS NOT NULL;
