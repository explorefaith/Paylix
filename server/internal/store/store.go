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

// MerchantProfile holds the extra signup fields. Optional fields may be empty.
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
	AppVersion        string     `json:"app_version,omitempty"`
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

// The scopes an API key can carry. `secret` keys get ScopeVerify: they call the
// verify API from the merchant's own server. `publishable` keys get
// ScopeCheckout and nothing else, because they are meant to be readable in a
// shop's page. ScopeRead is reserved for read-only admin keys and is not issued
// by the dashboard today.
const (
	ScopeVerify   = "verify"
	ScopeRead     = "read"
	ScopeCheckout = "checkout"
)

// HasScope reports whether the key may use one scope. A key whose scopes were
// somehow read as empty is refused everywhere rather than allowed everywhere.
func (k APIKeyAuth) HasScope(scope string) bool {
	return slices.Contains(k.Scopes, scope)
}

// Checkout session states. Only CheckoutOpen is retryable; everything else is a
// decision the buyer cannot change by sending the request again.
const (
	CheckoutOpen     = "OPEN"
	CheckoutVerified = "VERIFIED"
	CheckoutFailed   = "FAILED"
	CheckoutReview   = "REVIEW"
	CheckoutExpired  = "EXPIRED"
)

// CheckoutSession is one buyer-facing payment window. The amount and the order
// are decided by the merchant's API call, never by the browser.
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
	// Display fields for the public checkout page and its invoice, joined from
	// the merchant's own profile.
	MerchantBusinessName string
	MerchantFullName     string
	MerchantPhone        string
	MerchantLogo         string
	MerchantAddress      string
	MerchantWebsite      string
}

// MerchantDisplayName is what a buyer should see as the payee: the business name
// when the merchant gave one, otherwise the account holder's name.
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

type TransactionInput struct {
	Provider     string
	TrxID        string
	AmountPaisa  int64
	SenderNumber string
	Reference    string
	OccurredAt   time.Time
	Fingerprint  string
	State        string
	RiskScore    int
	RiskLevel    string
	Confidence   string
}

type Transaction struct {
	ID                    string     `json:"id"`
	Provider              string     `json:"provider"`
	TrxID                 string     `json:"trx_id"`
	AmountPaisa           int64      `json:"amount_paisa"`
	SenderNumber          string     `json:"sender_number"`
	Reference             string     `json:"reference"`
	OccurredAt            time.Time  `json:"occurred_at"`
	State                 string     `json:"state"`
	RiskScore             int        `json:"risk_score"`
	RiskLevel             string     `json:"risk_level"`
	Confidence            string     `json:"confidence"`
	Fingerprint           string     `json:"fingerprint,omitempty"`
	ClaimedOrderID        *string    `json:"claimed_order_id"`
	ClaimedAt             *time.Time `json:"claimed_at"`
	RefundedPaisa         int64      `json:"refunded_paisa"`
	ReviewedAt            *time.Time `json:"reviewed_at"`
	ReviewNote            string     `json:"review_note,omitempty"`
	ReviewVerificationRef string     `json:"review_verification_ref,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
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
