import type { Confidence, PaymentState, Provider, RiskLevel } from "./types";
import type { Tone } from "@/components/ui/Primitives";

export function formatBDT(paisa: number) {
  return new Intl.NumberFormat("en-BD", {
    style: "currency",
    currency: "BDT",
    minimumFractionDigits: 2,
  }).format(paisa / 100);
}

export function formatDate(value: string | null) {
  if (!value) return "Never";
  return new Intl.DateTimeFormat("en-GB", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(new Date(value));
}


export function formatDateBD(value: string | null) {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "—";
  return new Intl.DateTimeFormat("en-GB", {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone: "Asia/Dhaka",
  }).format(date);
}


export function transactionStatusLabel(state: PaymentState | string, hasDuplicate = false) {
  switch (state) {
    case "VERIFIED":
      return "Verified";
    case "UNDER_REVIEW":
      return "Under Review";
    case "REJECTED":
    case "SENDER_REJECTED":
      return "Rejected";
    case "FRAUD_SUSPECTED":
      return hasDuplicate ? "Duplicate" : "Under Review";
    default:
      return "Received";
  }
}

export function transactionStatusTone(state: PaymentState | string, hasDuplicate = false): Tone {
  switch (state) {
    case "VERIFIED":
      return "verified";
    case "UNDER_REVIEW":
      return "review";
    case "REJECTED":
    case "SENDER_REJECTED":
      return "rejected";
    case "FRAUD_SUSPECTED":
      return hasDuplicate ? "fraud" : "review";
    default:
      return "progress";
  }
}


export function formatSince(value: string | null) {
  if (!value) return "Never";
  const then = new Date(value).getTime();
  if (Number.isNaN(then)) return "Never";
  const seconds = Math.round((Date.now() - then) / 1000);
  if (seconds < 60) return "Just now";
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) return `${minutes} min ago`;
  const hours = Math.round(minutes / 60);
  if (hours < 24) return `${hours} h ago`;
  const days = Math.round(hours / 24);
  if (days < 30) return `${days} d ago`;
  return formatDate(value);
}

export function providerName(provider: Provider | string) {
  switch (provider) {
    case "bkash":
      return "bKash";
    case "nagad":
      return "Nagad";
    case "rocket":
      return "Rocket";
    default:
      return provider;
  }
}

const stateLabels: Record<PaymentState, string> = {
  PENDING: "Waiting for payment",
  SMS_RECEIVED: "Payment message received",
  SENDER_REJECTED: "Sender not trusted",
  VALIDATION_PENDING: "Message not readable",
  PROVISIONAL_MATCH: "Provisional match",
  VERIFIED: "Verified",
  UNDER_REVIEW: "Under review",
  REJECTED: "Rejected",
  FRAUD_SUSPECTED: "Fraud suspected",
};

export function stateLabel(state: PaymentState | string) {
  return stateLabels[state as PaymentState] ?? state;
}

export function stateTone(state: PaymentState | string): Tone {
  switch (state) {
    case "VERIFIED":
      return "verified";
    case "PENDING":
      return "pending";
    case "SMS_RECEIVED":
    case "VALIDATION_PENDING":
    case "PROVISIONAL_MATCH":
      return "progress";
    case "UNDER_REVIEW":
      return "review";
    case "REJECTED":
    case "SENDER_REJECTED":
      return "rejected";
    case "FRAUD_SUSPECTED":
      return "fraud";
    default:
      return "neutral";
  }
}

const riskLabels: Record<RiskLevel, string> = {
  none: "No risk found",
  low: "Low risk",
  medium: "Medium risk",
  elevated: "Elevated risk",
  high: "High risk",
  critical: "Critical risk",
};

export function riskLabel(level: RiskLevel | string) {
  return riskLabels[level as RiskLevel] ?? level;
}

export function riskTone(level: RiskLevel | string): Tone {
  switch (level) {
    case "critical":
    case "high":
      return "fraud";
    case "elevated":
      return "review";
    case "medium":
      return "pending";
    default:
      return "neutral";
  }
}

export function confidenceLabel(confidence: Confidence | string) {
  switch (confidence) {
    case "observed":
      return "Observed fact";
    case "derived":
      return "Derived by comparison";
    case "inferred":
      return "Inferred signal";
    default:
      return "Unconfirmed";
  }
}

const fraudKindLabels: Record<string, string> = {
  untrusted_sender: "Untrusted sender",
  duplicate_transaction: "Duplicate transaction",
  cross_merchant_reuse: "Payment reused in another account",
  invalid_format: "Unreadable message",
  amount_mismatch: "Amount mismatch",
  invalid_reference: "Reference mismatch",
  repeated_suspicious: "Repeated suspicious attempts",
  device_integrity: "Device signature warning",
  unusual_pattern: "Unusual payment pattern",
  restricted_identifier: "Restricted payer",
};

export function fraudKindLabel(kind: string) {
  return fraudKindLabels[kind] ?? kind;
}

export function monitorStatusLabel(status: string) {
  switch (status) {
    case "no_device":
      return "No phone paired";
    case "monitoring_off":
      return "Monitoring switched off";
    case "never_synced":
      return "Paired, waiting for the first sync";
    case "monitoring":
      return "Monitoring";
    default:
      return status;
  }
}

export function monitorStatusTone(status: string): Tone {
  switch (status) {
    case "monitoring":
      return "verified";
    case "never_synced":
    case "monitoring_off":
      return "review";
    default:
      return "neutral";
  }
}

export function trustedSourceLabel(source: string) {
  switch (source) {
    case "app_inbox":
      return "Chosen in the app from the message inbox";
    case "app_manual":
      return "Added by hand in the app";
    case "server_admin":
      return "Set by SwipPay administration";
    case "migrated":
      return "Carried over from the earlier website setting";
    default:
      return source;
  }
}


export function fraudReason(detail: Record<string, unknown> | null | undefined) {
  if (!detail) return "";
  if (typeof detail.reason === "string") return detail.reason;
  if (Array.isArray(detail.reasons)) return detail.reasons.filter((item) => typeof item === "string").join(" ");
  return "";
}
