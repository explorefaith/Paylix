-- Mirrors server/migrations/000013.
-- Shared rate-limit counters. One row per key and fixed window; the atomic
-- upsert makes the limit hold across every API process that shares this
-- database, and the counter survives a restart. Old windows are removed by the
-- daily retention job.

CREATE TABLE rate_limits (
  bucket_key text NOT NULL,
  window_start timestamptz NOT NULL,
  count integer NOT NULL,
  PRIMARY KEY (bucket_key, window_start),
  CONSTRAINT rate_limits_count_check CHECK (count > 0)
);

CREATE INDEX rate_limits_window_idx ON rate_limits (window_start);
