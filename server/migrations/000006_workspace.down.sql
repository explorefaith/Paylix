-- Reverse of 000006_workspace.up.sql.

DROP INDEX webhook_deliveries_log_idx;
ALTER TABLE webhook_deliveries
  DROP COLUMN replayed_from,
  DROP COLUMN error,
  DROP COLUMN response_body;

DROP INDEX sessions_active_idx;
DROP INDEX sessions_member_idx;
ALTER TABLE sessions
  DROP CONSTRAINT sessions_member_fk,
  DROP CONSTRAINT sessions_role_check,
  DROP COLUMN revoked_at,
  DROP COLUMN last_seen_at,
  DROP COLUMN ip,
  DROP COLUMN user_agent,
  DROP COLUMN role,
  DROP COLUMN member_id;

DROP TABLE totp_credentials;
DROP TABLE member_invites;
DROP TABLE merchant_members;
