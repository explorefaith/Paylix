-- Reverse of 000005_verify_results.up.sql.
DROP INDEX fraud_events_evidence_idx;

ALTER TABLE verifications DROP CONSTRAINT verifications_result_check;
ALTER TABLE verifications ADD CONSTRAINT verifications_result_check
  CHECK (result IN ('verified', 'not_found', 'amount_mismatch', 'already_used'));
