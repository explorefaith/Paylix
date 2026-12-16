package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrLimit    = errors.New("limit reached")
)

type Store struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, url string) (*Store, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	config.MaxConns = 10
	config.MinConns = 1
	config.MaxConnLifetime = 30 * time.Minute
	config.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

type Merchant struct {
	ID              string     `json:"id"`
	Email           string     `json:"email"`
	FullName        string     `json:"full_name,omitempty"`
	Username        string     `json:"username,omitempty"`
	DateOfBirth     *time.Time `json:"dob,omitempty"`
	Gender          string     `json:"gender,omitempty"`
	BusinessType    string     `json:"business_type,omitempty"`
	BusinessName    string     `json:"business_name,omitempty"`
	ShopLogo        string     `json:"shop_logo,omitempty"`
	WhatsAppNumber  string     `json:"whatsapp_number,omitempty"`
	PhoneNumber     string     `json:"phone_number,omitempty"`
	Country         string     `json:"country,omitempty"`
	City            string     `json:"city,omitempty"`
	Address         string     `json:"address,omitempty"`
	Website         string     `json:"website,omitempty"`
	TaxID           string     `json:"tax_id,omitempty"`
	LegalDocName    string     `json:"legal_document_name,omitempty"`
	LegalDocType    string     `json:"legal_document_type,omitempty"`
	ProfileComplete bool       `json:"profile_completed"`
	CreatedAt       time.Time  `json:"created_at"`
}


type MerchantProfile struct {
	FullName       string
	Username       string
	DateOfBirth    *time.Time
	Gender         string
	BusinessType   string
	BusinessName   string
	ShopLogo       string
	WhatsAppNumber string
	PhoneNumber    string
	Country        string
	City           string
	Address        string
	Website        string
	TaxID          string
	LegalDocName   string
	LegalDocType   string
}

type AuthSession struct {
	ID                string
	MerchantID        string
	MemberID          string
	Role              string
	CSRFToken         string
	Email             string
	MerchantCreatedAt time.Time
}

type Device struct {
	ID                string     `json:"id"`
	Name              string     `json:"name"`
	Platform          string     `json:"platform"`
	Model             string     `json:"model,omitempty"`
	OSVersion         string     `json:"os_version,omitempty"`
	AppVersion        string     `json:"app_version,omitempty"`
	LastForwardedAt   *time.Time `json:"last_forwarded_at"`
	ConfigVersion     int        `json:"config_version"`
	MonitoringEnabled bool       `json:"monitoring_enabled"`
	LastSeenAt        *time.Time `json:"last_seen_at"`
	LastHeartbeatAt   *time.Time `json:"last_heartbeat_at"`
	PausedAt          *time.Time `json:"paused_at"`
	RevokedAt         *time.Time `json:"revoked_at"`
	CreatedAt         time.Time  `json:"created_at"`
	TrustedSenders    int        `json:"trusted_sender_count"`
}

type DeviceAuth struct {
	ID                string
	MerchantID        string
	SecretEncrypted   []byte
	ConfigVersion     int
	MonitoringEnabled bool
	PausedAt          *time.Time
	RevokedAt         *time.Time
}

type APIKey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Scopes     []string   `json:"scopes"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

type APIKeyAuth struct {
	ID         string
	MerchantID string
	Scopes     []string
}






const (
	ScopeVerify   = "verify"
	ScopeRead     = "read"
	ScopeCheckout = "checkout"
)



func (k APIKeyAuth) HasScope(scope string) bool {
	return slices.Contains(k.Scopes, scope)
}



const (
	CheckoutOpen     = "OPEN"
	CheckoutVerified = "VERIFIED"
	CheckoutFailed   = "FAILED"
	CheckoutReview   = "REVIEW"
	CheckoutExpired  = "EXPIRED"
)



type CheckoutSession struct {
	ID                  string
	MerchantID          string
	OrderID             string
	ExpectedAmountPaisa int64
	State               string
	Provider            string
	TrxID               string
	Result              string
	TransactionID       *string
	CreatedAt           time.Time
	ExpiresAt           time.Time
	CompletedAt         *time.Time
	
	
	MerchantBusinessName string
	MerchantFullName     string
	MerchantPhone        string
	MerchantLogo         string
	MerchantAddress      string
	MerchantWebsite      string
}



func (c CheckoutSession) MerchantDisplayName() string {
	if c.MerchantBusinessName != "" {
		return c.MerchantBusinessName
	}
	return c.MerchantFullName
}

type MessageRecord struct {
	ID           string
	MerchantID   string
	DeviceID     string
	Provider     string
	RawEncrypted []byte
	Status       string
	ReceivedAt   time.Time
	DeleteAfter  time.Time
}




type RiskFactor struct {
	Kind       string `json:"kind"`
	Severity   string `json:"severity"`
	Score      int    `json:"score"`
	Confidence string `json:"confidence"`
	Reason     string `json:"reason"`
}

type TransactionInput struct {
	Provider        string
	TrxID           string
	AmountPaisa     int64
	SenderNumber    string
	Reference       string
	OccurredAt      time.Time
	Fingerprint     string
	State           string
	RiskScore       int
	RiskLevel       string
	Confidence      string
	RiskFactors     []RiskFactor
	RiskRuleVersion string
}

type Transaction struct {
	ID          string `json:"id"`
	Provider    string `json:"provider"`
	TrxID       string `json:"trx_id"`
	AmountPaisa int64  `json:"amount_paisa"`
	
	SenderNumber          string       `json:"-"`
	SenderMasked          string       `json:"sender_masked"`
	Reference             string       `json:"reference"`
	OccurredAt            time.Time    `json:"occurred_at"`
	State                 string       `json:"state"`
	RiskScore             int          `json:"risk_score"`
	RiskLevel             string       `json:"risk_level"`
	Confidence            string       `json:"confidence"`
	RiskFactors           []RiskFactor `json:"risk_factors"`
	RiskRuleVersion       string       `json:"risk_rule_version"`
	HasDuplicate          bool         `json:"has_duplicate"`
	Fingerprint           string       `json:"fingerprint,omitempty"`
	ClaimedOrderID        *string      `json:"claimed_order_id"`
	ClaimedAt             *time.Time   `json:"claimed_at"`
	RefundedPaisa         int64        `json:"refunded_paisa"`
	ReviewedAt            *time.Time   `json:"reviewed_at"`
	ReviewNote            string       `json:"review_note,omitempty"`
	ReviewVerificationRef string       `json:"review_verification_ref,omitempty"`
	VerifiedBy            string       `json:"verified_by,omitempty"`
	UpdatedAt             time.Time    `json:"updated_at"`
	CreatedAt             time.Time    `json:"created_at"`
}

type Webhook struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

type Delivery struct {
	ID              string
	URL             string
	EncryptedSecret []byte
	Event           string
	Payload         []byte
	Attempt         int
}
