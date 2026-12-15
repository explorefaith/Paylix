-- Mirrors server/migrations/000017.
-- One row per merchant and summary day, so the daily summary email is sent at
-- most once per day even when the worker ticks many times.

CREATE TABLE merchant_daily_summaries (
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  summary_date date NOT NULL,
  sent_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (merchant_id, summary_date)
);
