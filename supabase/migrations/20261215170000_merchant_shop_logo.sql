-- SwipPay hosted schema is also kept here for the Supabase CLI.
-- The Go API runs server/migrations; keep this file in sync with version 18.
-- Mirrors server/migrations/000018_merchant_shop_logo.

-- The shop logo a merchant uploads for the checkout window and the receipt.
-- It is stored as a small image data URL (PNG, JPEG or WebP, at most 300 KB)
-- after the API validates the bytes, so a buyer's browser can show it without
-- reaching another host.
ALTER TABLE merchants ADD COLUMN shop_logo text;

ALTER TABLE merchants ADD CONSTRAINT merchants_shop_logo_length_check
  CHECK (shop_logo IS NULL OR (char_length(shop_logo) <= 450000 AND shop_logo LIKE 'data:image/%'));
