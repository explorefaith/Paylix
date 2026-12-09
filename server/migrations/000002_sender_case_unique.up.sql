ALTER TABLE allowed_senders DROP CONSTRAINT allowed_senders_merchant_id_provider_sender_id_key;
CREATE UNIQUE INDEX allowed_senders_merchant_provider_sender_key
  ON allowed_senders (merchant_id, provider, lower(sender_id));
