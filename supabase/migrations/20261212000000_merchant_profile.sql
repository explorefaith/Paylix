-- SwipPay hosted schema is also kept here for the Supabase CLI.
-- The Go API runs server/migrations; keep this file in sync with version 3.
ALTER TABLE merchants ADD COLUMN full_name text;
ALTER TABLE merchants ADD COLUMN username text;
ALTER TABLE merchants ADD COLUMN dob date;
ALTER TABLE merchants ADD COLUMN gender text;
ALTER TABLE merchants ADD COLUMN business_type text;
ALTER TABLE merchants ADD COLUMN business_name text;
ALTER TABLE merchants ADD COLUMN whatsapp_number text;
ALTER TABLE merchants ADD COLUMN phone_number text;
ALTER TABLE merchants ADD COLUMN country text;
ALTER TABLE merchants ADD COLUMN city text;
ALTER TABLE merchants ADD COLUMN address text;
ALTER TABLE merchants ADD COLUMN website text;
ALTER TABLE merchants ADD COLUMN tax_id text;
ALTER TABLE merchants ADD COLUMN legal_document_name text;
ALTER TABLE merchants ADD COLUMN legal_document_type text;
ALTER TABLE merchants ADD COLUMN profile_completed boolean NOT NULL DEFAULT false;

CREATE UNIQUE INDEX merchants_username_unique
  ON merchants (lower(username)) WHERE username IS NOT NULL;

ALTER TABLE merchants ADD CONSTRAINT merchants_gender_check
  CHECK (gender IS NULL OR gender IN ('male', 'female', 'other', 'prefer_not_to_say'));
ALTER TABLE merchants ADD CONSTRAINT merchants_business_type_check
  CHECK (business_type IS NULL OR business_type IN ('sole_proprietorship', 'partnership', 'limited_company', 'freelancer', 'other'));
ALTER TABLE merchants ADD CONSTRAINT merchants_username_format_check
  CHECK (username IS NULL OR username ~ '^[A-Za-z0-9_.-]{3,30}$');
ALTER TABLE merchants ADD CONSTRAINT merchants_whatsapp_length_check
  CHECK (whatsapp_number IS NULL OR char_length(whatsapp_number) BETWEEN 7 AND 20);
ALTER TABLE merchants ADD CONSTRAINT merchants_legal_doc_type_check
  CHECK (legal_document_type IS NULL OR legal_document_type IN ('trade_license', 'nid', 'passport', 'company_registration', 'tax_certificate', 'other'));
