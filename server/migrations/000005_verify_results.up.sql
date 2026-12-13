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
