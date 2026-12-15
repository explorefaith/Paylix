-- Mirrors server/migrations/000012.
-- Merchant email alerts and the log that keeps them to one mail per event.
--
-- An alert is operational: a payment went to review, a fraud event opened, or a
-- phone stopped syncing while monitoring is on. The log row is written only after
-- the mail was accepted, so a failed send is retried on the next tick and a sent
-- one is never repeated. For a device, a row older than the phone's last contact
-- marks a previous offline period: the next offline period alerts again.

ALTER TABLE merchants ADD COLUMN alert_emails boolean NOT NULL DEFAULT true;

CREATE TABLE merchant_alert_log (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  kind text NOT NULL,
  subject_id text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT merchant_alert_log_kind_check CHECK (kind IN ('payment_review', 'fraud_event', 'device_offline')),
  UNIQUE (merchant_id, kind, subject_id)
);

CREATE INDEX merchant_alert_log_created_idx ON merchant_alert_log (created_at);
