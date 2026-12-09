DROP INDEX allowed_senders_merchant_provider_sender_key;
ALTER TABLE allowed_senders
  ADD CONSTRAINT allowed_senders_merchant_id_provider_sender_id_key
  UNIQUE (merchant_id, provider, sender_id);
