package store

import (
	"encoding/json"
	"time"
)

// Transaction and order states. A payment is never approved by a client: every
// transition below happens inside a server-side rule.
const (
	StatePending           = "PENDING"
	StateSMSReceived       = "SMS_RECEIVED"
	StateSenderRejected    = "SENDER_REJECTED"
	StateValidationPending = "VALIDATION_PENDING"
	StateProvisionalMatch  = "PROVISIONAL_MATCH"
	StateVerified          = "VERIFIED"
	StateUnderReview       = "UNDER_REVIEW"
	StateRejected          = "REJECTED"
	StateFraudSuspected    = "FRAUD_SUSPECTED"
)

// Risk levels are ordered from least to most serious.
const (
	RiskNone     = "none"
	RiskLow      = "low"
	RiskMedium   = "medium"
	RiskElevated = "elevated"
	RiskHigh     = "high"
	RiskCritical = "critical"
)

// Confidence is kept separate from risk. A weak signal must never be presented
// with the same certainty as an observed one.
const (
	ConfidenceObserved    = "observed"
	ConfidenceDerived     = "derived"
	ConfidenceInferred    = "inferred"
	ConfidenceUnconfirmed = "unconfirmed"
)

// Fraud event kinds.
const (
	FraudUntrustedSender      = "untrusted_sender"
	FraudDuplicateTransaction = "duplicate_transaction"
	FraudCrossMerchantReuse   = "cross_merchant_reuse"
	FraudInvalidFormat        = "invalid_format"
	FraudAmountMismatch       = "amount_mismatch"
	FraudInvalidReference     = "invalid_reference"
	FraudRepeatedSuspicious   = "repeated_suspicious"
	FraudDeviceIntegrity      = "device_integrity"
	FraudUnusualPattern       = "unusual_pattern"
	FraudRestrictedIdentifier = "restricted_identifier"
)

// Sender sources and provider confidence for a trusted sender row.
const (
	SenderSourceInbox    = "app_inbox"
	SenderSourceManual   = "app_manual"
	SenderSourceAdmin    = "server_admin"
	SenderSourceMigrated = "migrated"
	SenderStatusActive   = "active"
	SenderStatusDisabled = "disabled"
	ProviderConfirmed    = "confirmed"
	ProviderFromCatalog  = "catalog"
	ProviderUnconfirmed  = "unconfirmed"
)

// TrustedSender is one sender the merchant has chosen to trust for one provider.
//
// LastSeenAt and MessageCount are derived from the sender's evidence rows by
// ListTrustedSenders; the columns of the same name on the table are no longer
// authoritative and are left in place only for the schema's sake.
type TrustedSender struct {
	ID                 string     `json:"id"`
	Provider           string     `json:"provider"`
	SenderID           string     `json:"sender_id"`
	Status             string     `json:"status"`
	Source             string     `json:"source"`
	ProviderConfidence string     `json:"provider_confidence"`
	Note               string     `json:"note,omitempty"`
	DeviceID           *string    `json:"device_id"`
	DeviceName         string     `json:"device_name,omitempty"`
	LastSeenAt         *time.Time `json:"last_seen_at"`
	MessageCount       int        `json:"message_count"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// TrustedSenderInput adds or updates one trusted sender.
type TrustedSenderInput struct {
	Provider           string
	SenderID           string
	Source             string
	ProviderConfidence string
	DeviceID           *string
	Note               string
}

// ProviderInfo is a catalog entry. Addresses are hints for identifying a sender
// by its real originating address, never by the message body.
type ProviderInfo struct {
	Provider        string   `json:"provider"`
	DisplayName     string   `json:"display_name"`
	Enabled         bool     `json:"enabled"`
	SenderAddresses []string `json:"sender_addresses"`
	ParserVersion   string   `json:"parser_version"`
	MinAmountPaisa  int64    `json:"min_amount_paisa"`
	MaxAmountPaisa  int64    `json:"max_amount_paisa"`
	Confirmed       bool     `json:"confirmed"`
	Notes           string   `json:"notes,omitempty"`
}

// EvidenceInput is what a device claimed, before any server-side decision.
type EvidenceInput struct {
	ID                      string
	MerchantID              string
	DeviceID                string
	MessageID               string
	Provider                string
	SenderAddress           string
	TrxID                   string
	AmountPaisa             int64
	PayerNumber             string
	Reference               string
	OccurredAt              time.Time
	ReceivedAt              time.Time
	Fingerprint             string
	ConfigVersion           int
	DeviceSignatureVerified bool
	SenderTrusted           bool
	AddressProviderMatch    bool
	ParseStatus             string
	RejectionReason         string
	RiskScore               int
	RiskLevel               string
	Confidence              string
	State                   string
	DeleteAfter             time.Time
}

// Evidence is one stored device claim.
type Evidence struct {
	ID                      string     `json:"id"`
	Provider                string     `json:"provider"`
	SenderAddress           string     `json:"sender_address"`
	TrxID                   string     `json:"trx_id,omitempty"`
	AmountPaisa             *int64     `json:"amount_paisa,omitempty"`
	PayerNumber             string     `json:"payer_number,omitempty"`
	Reference               string     `json:"reference,omitempty"`
	OccurredAt              *time.Time `json:"occurred_at,omitempty"`
	ReceivedAt              time.Time  `json:"received_at"`
	Fingerprint             string     `json:"fingerprint,omitempty"`
	ConfigVersion           int        `json:"config_version"`
	DeviceSignatureVerified bool       `json:"device_signature_verified"`
	SenderTrusted           bool       `json:"sender_trusted"`
	AddressProviderMatch    bool       `json:"address_provider_match"`
	ParseStatus             string     `json:"parse_status"`
	RejectionReason         string     `json:"rejection_reason,omitempty"`
	RiskScore               int        `json:"risk_score"`
	RiskLevel               string     `json:"risk_level"`
	Confidence              string     `json:"confidence"`
	State                   string     `json:"state"`
	DeviceID                *string    `json:"device_id"`
	DeviceName              string     `json:"device_name,omitempty"`
	TransactionID           *string    `json:"transaction_id"`
	MessageID               *string    `json:"message_id"`
	CreatedAt               time.Time  `json:"created_at"`
	DeleteAfter             time.Time  `json:"delete_after"`
}

// PaymentOrder is the order intent a store asked about.
type PaymentOrder struct {
	ID                    string     `json:"id"`
	OrderID               string     `json:"order_id"`
	ExpectedAmountPaisa   *int64     `json:"expected_amount_paisa"`
	Reference             string     `json:"reference"`
	State                 string     `json:"state"`
	MatchedTransactionID  *string    `json:"matched_transaction_id"`
	RiskScore             int        `json:"risk_score"`
	RiskLevel             string     `json:"risk_level"`
	ReviewedAt            *time.Time `json:"reviewed_at"`
	ReviewNote            string     `json:"review_note,omitempty"`
	ReviewVerificationRef string     `json:"review_verification_ref,omitempty"`
	FirstSeenAt           time.Time  `json:"first_seen_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// OrderInput upserts an order intent.
type OrderInput struct {
	MerchantID          string
	OrderID             string
	ExpectedAmountPaisa int64
	Reference           string
}

// FraudEvent is a recorded suspicious event with a reason the merchant can read.
type FraudEvent struct {
	ID               string          `json:"id"`
	Kind             string          `json:"kind"`
	Severity         string          `json:"severity"`
	RiskScore        int             `json:"risk_score"`
	Confidence       string          `json:"confidence"`
	TransactionID    *string         `json:"transaction_id"`
	EvidenceID       *string         `json:"evidence_id"`
	OrderID          string          `json:"order_id,omitempty"`
	Provider         string          `json:"provider,omitempty"`
	IdentifierMasked string          `json:"identifier_masked,omitempty"`
	Detail           json.RawMessage `json:"detail"`
	State            string          `json:"state"`
	CreatedAt        time.Time       `json:"created_at"`
	ResolvedAt       *time.Time      `json:"resolved_at"`
	ResolutionNote   string          `json:"resolution_note,omitempty"`
	ResolutionActor  string          `json:"resolution_actor,omitempty"`
}

// FraudEventInput records one suspicious event. IdentifierHash and
// IdentifierMasked are only set for payer identifiers.
type FraudEventInput struct {
	MerchantID       string
	Kind             string
	Severity         string
	RiskScore        int
	Confidence       string
	TransactionID    *string
	EvidenceID       *string
	OrderID          string
	Provider         string
	IdentifierHash   string
	IdentifierMasked string
	Detail           map[string]any
}

// RestrictedIdentifier is a payer identifier that may not auto-approve payments.
// Only a keyed hash and a masked form are stored.
type RestrictedIdentifier struct {
	ID            string     `json:"id"`
	Kind          string     `json:"kind"`
	ValueMasked   string     `json:"value_masked"`
	Reason        string     `json:"reason"`
	Severity      string     `json:"severity"`
	SourceEventID *string    `json:"source_event_id"`
	CreatedAt     time.Time  `json:"created_at"`
	LiftedAt      *time.Time `json:"lifted_at"`
	LiftedBy      string     `json:"lifted_by,omitempty"`
	LiftNote      string     `json:"lift_note,omitempty"`
}

// AuditEntry is one recorded configuration or review action.
type AuditEntry struct {
	ID          string         `json:"id"`
	ActorType   string         `json:"actor_type"`
	ActorID     string         `json:"actor_id,omitempty"`
	Action      string         `json:"action"`
	SubjectType string         `json:"subject_type"`
	SubjectID   string         `json:"subject_id,omitempty"`
	Detail      map[string]any `json:"detail,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

// AuditInput records one action in the audit trail.
type AuditInput struct {
	MerchantID  string
	ActorType   string
	ActorID     string
	Action      string
	SubjectType string
	SubjectID   string
	Detail      map[string]any
}

// DashboardSummary holds the payment activity counters. Every value comes from a
// query over real rows.
type DashboardSummary struct {
	TotalTransactions      int64      `json:"total_transactions"`
	VerifiedPayments       int64      `json:"verified_payments"`
	PendingPayments        int64      `json:"pending_payments"`
	RejectedTransactions   int64      `json:"rejected_transactions"`
	SuspiciousTransactions int64      `json:"suspicious_transactions"`
	UnderReview            int64      `json:"under_review"`
	VerifiedAmountPaisa    int64      `json:"verified_amount_paisa"`
	TrustedSenders         int64      `json:"trusted_senders"`
	TrustedSendersActive   int64      `json:"trusted_senders_active"`
	Devices                int64      `json:"devices"`
	DevicesMonitoring      int64      `json:"devices_monitoring"`
	DevicesPaused          int64      `json:"devices_paused"`
	OpenFraudEvents        int64      `json:"open_fraud_events"`
	RestrictedIdentifiers  int64      `json:"restricted_identifiers"`
	SmsEvidenceTotal       int64      `json:"sms_evidence_total"`
	SenderRejectedEvidence int64      `json:"sender_rejected_evidence"`
	UnparsedEvidence       int64      `json:"unparsed_evidence"`
	VerifiedOrderCount     int64      `json:"verified_orders"`
	RejectedOrderCount     int64      `json:"rejected_order_count"`
	PendingOrderCount      int64      `json:"pending_order_count"`
	DeviceMonitoringStatus string     `json:"device_monitoring_status"`
	LastDeviceSyncAt       *time.Time `json:"last_device_sync_at"`
}
