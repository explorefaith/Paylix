DROP INDEX IF EXISTS devices_paused_idx;
ALTER TABLE devices DROP COLUMN IF EXISTS paused_at;
