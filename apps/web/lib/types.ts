export type Merchant = {
  id: string;
  email: string;
  created_at: string;
};

export type Provider = "bkash" | "nagad" | "rocket";

/** The nine payment states the server can put a payment in. */
export type PaymentState =
  | "PENDING"
  | "SMS_RECEIVED"
  | "SENDER_REJECTED"
  | "VALIDATION_PENDING"
  | "PROVISIONAL_MATCH"
  | "VERIFIED"
  | "UNDER_REVIEW"
  | "REJECTED"
  | "FRAUD_SUSPECTED";

export type RiskLevel = "none" | "low" | "medium" | "elevated" | "high" | "critical";

export type Confidence = "observed" | "derived" | "inferred" | "unconfirmed";

export type Device = {
  id: string;
  name: string;
  platform: string;
  app_version?: string;
  config_version: number;
  monitoring_enabled: boolean;
  last_seen_at: string | null;
  last_heartbeat_at: string | null;
  revoked_at: string | null;
  created_at: string;
  trusted_sender_count: number;
};

export type TrustedSender = {
  id: string;
  provider: Provider;
  sender_id: string;
  status: "active" | "disabled";
  source: "app_inbox" | "app_manual" | "server_admin" | "migrated";
  provider_confidence: "confirmed" | "catalog" | "unconfirmed";
  note?: string;
  device_id: string | null;
  device_name?: string;
  last_seen_at: string | null;
  message_count: number;
  created_at: string;
  updated_at: string;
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
  provider: Provider;
  trx_id: string;
  amount_paisa: number;
  sender_number: string;
  reference: string;
  occurred_at: string;
  state: PaymentState;
  risk_score: number;
  risk_level: RiskLevel;
  confidence: Confidence;
  fingerprint?: string;
  claimed_order_id: string | null;
  claimed_at: string | null;
  reviewed_at: string | null;
  review_note?: string;
  review_verification_ref?: string;
  created_at: string;
};

export type SmsEvidence = {
  id: string;
  provider: Provider;
  sender_address: string;
  trx_id?: string;
  amount_paisa?: number;
  payer_number?: string;
  reference?: string;
  occurred_at?: string;
  received_at: string;
  fingerprint?: string;
  config_version: number;
  device_signature_verified: boolean;
  sender_trusted: boolean;
  address_provider_match: boolean;
  parse_status: "parsed" | "unparsed" | "rejected";
  rejection_reason?: string;
  risk_score: number;
  risk_level: RiskLevel;
  confidence: Confidence;
  state: PaymentState;
  device_id: string | null;
  device_name?: string;
  transaction_id: string | null;
  message_id: string | null;
  created_at: string;
  delete_after: string;
};

export type PaymentOrder = {
  id: string;
  order_id: string;
  expected_amount_paisa: number | null;
  reference: string;
  state: PaymentState;
  matched_transaction_id: string | null;
  risk_score: number;
  risk_level: RiskLevel;
  reviewed_at: string | null;
  review_note?: string;
  review_verification_ref?: string;
  first_seen_at: string;
  updated_at: string;
};

export type FraudEvent = {
  id: string;
  kind: string;
  severity: RiskLevel;
  risk_score: number;
  confidence: Confidence;
  transaction_id: string | null;
  evidence_id: string | null;
  order_id?: string;
  provider?: string;
  identifier_masked?: string;
  detail: Record<string, unknown> | null;
  state: "open" | "resolved" | "dismissed";
  created_at: string;
  resolved_at: string | null;
  resolution_note?: string;
  resolution_actor?: string;
};

export type RestrictedIdentifier = {
  id: string;
  kind: "payer_number";
  value_masked: string;
  reason: string;
  severity: RiskLevel;
  source_event_id: string | null;
  created_at: string;
  lifted_at: string | null;
  lifted_by?: string;
  lift_note?: string;
};

export type AuditLog = {
  id: string;
  actor_type: "device" | "user" | "system" | "admin";
  actor_id?: string;
  action: string;
  subject_type: string;
  subject_id?: string;
  detail?: Record<string, unknown>;
  created_at: string;
};

export type DashboardSummary = {
  total_transactions: number;
  verified_payments: number;
  pending_payments: number;
  rejected_transactions: number;
  suspicious_transactions: number;
  under_review: number;
  verified_amount_paisa: number;
  trusted_senders: number;
  trusted_senders_active: number;
  devices: number;
  devices_monitoring: number;
  open_fraud_events: number;
  restricted_identifiers: number;
  sms_evidence_total: number;
  sender_rejected_evidence: number;
  unparsed_evidence: number;
  verified_orders: number;
  rejected_order_count: number;
  pending_order_count: number;
  device_monitoring_status: "no_device" | "monitoring_off" | "never_synced" | "monitoring";
  last_device_sync_at: string | null;
};

export type ProviderInfo = {
  provider: Provider;
  display_name: string;
  enabled: boolean;
  sender_addresses: string[];
  parser_version: string;
  min_amount_paisa: number;
  max_amount_paisa: number;
  confirmed: boolean;
  notes?: string;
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
