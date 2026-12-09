export type Merchant = {
  id: string;
  email: string;
  created_at: string;
};

export type Device = {
  id: string;
  name: string;
  last_seen_at: string | null;
  revoked_at: string | null;
  created_at: string;
};

export type AllowedSender = {
  id: string;
  provider: "bkash" | "nagad";
  sender_id: string;
  created_at: string;
};

export type APIKeySummary = {
  id: string;
  name: string;
  prefix: string;
  last_used_at: string | null;
  created_at: string;
};

export type PaymentTransaction = {
  id: string;
  provider: "bkash" | "nagad";
  trx_id: string;
  amount_paisa: number;
  sender_number: string;
  reference: string;
  occurred_at: string;
  claimed_order_id: string | null;
  claimed_at: string | null;
  created_at: string;
};

export type WebhookSettings = {
  id: string;
  url: string;
  active: boolean;
  created_at: string;
};

export type Pairing = {
  code: string;
  uri: string;
  expires_at: string;
};
