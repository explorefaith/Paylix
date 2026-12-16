-- Merchant-scoped payment provider configuration. The provider_catalog table
-- remains the server-owned catalog of supported providers and parser versions;
-- this table records which providers a merchant has actually configured.

CREATE TABLE merchant_providers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  merchant_id uuid NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
  provider text NOT NULL REFERENCES provider_catalog(provider) ON DELETE RESTRICT,
  display_name text NOT NULL,
  enabled boolean NOT NULL DEFAULT true,
  parser_version text NOT NULL DEFAULT 'v1',
  config jsonb NOT NULL DEFAULT '{}'::jsonb,
  last_tested_at timestamptz,
  last_test_status text,
  last_test_detail jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT merchant_providers_status_check CHECK (last_test_status IS NULL OR last_test_status IN ('success', 'warning', 'failure')),
  CONSTRAINT merchant_providers_unique UNIQUE (merchant_id, provider)
);

CREATE INDEX merchant_providers_merchant_idx ON merchant_providers (merchant_id);
CREATE INDEX merchant_providers_provider_idx ON merchant_providers (provider);

-- Keep the trusted sender foreign key to the catalog implicit through provider
-- text; the existing trusted_senders table already stores merchant-scoped
-- sender identities. Add a useful index for provider-scoped reads.
CREATE INDEX trusted_senders_merchant_provider_idx ON trusted_senders (merchant_id, provider);