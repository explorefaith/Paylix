-- SwipPay hosted schema is also kept here for the Supabase CLI.
-- The Go API runs server/migrations; keep this file in sync with version 8.
-- A phone can be paused without being unpaired.
--
-- A paused phone is refused for uploads but keeps everything else: its pairing,
-- its secret, its config version and its trusted sender list. Switching it back
-- on restores it exactly as it was. A revoked phone is different — that is
-- permanent and has to be paired again from scratch.
--
-- Pausing is therefore its own column rather than an overload of `revoked_at`
-- or `monitoring_enabled`. `monitoring_enabled` is what the *phone* reports
-- about its own service; `paused_at` is what the merchant decided from the
-- dashboard, and the two must not be confused when the dashboard explains why
-- a phone stopped sending.
ALTER TABLE devices ADD COLUMN paused_at timestamptz;

-- Partial index: the dashboard asks "which of this merchant's phones are
-- paused" and almost every row has a null here.
CREATE INDEX devices_paused_idx ON devices (merchant_id) WHERE paused_at IS NOT NULL;
