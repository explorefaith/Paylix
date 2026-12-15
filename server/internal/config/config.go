package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr        string
	Env         string
	DatabaseURL string
	PublicURL   string
	CORSOrigins []string
	// TrustedProxies are the socket peers whose X-Forwarded-For header is read
	// to find the visitor's address. Empty means the header is ignored and the
	// socket peer is always the client, which is the safe default.
	TrustedProxies []netip.Prefix
	// ProxySecret authenticates the client IP forwarded by our own web proxy.
	// Without it the forwarded client-IP header is ignored, so a direct caller
	// cannot choose a rate-limit bucket.
	ProxySecret string
	// SharedRateLimits turns on the PostgreSQL-backed rate-limit counter. Load
	// sets it so every process on the database shares one limit. A Server built
	// directly from a Config literal (unit tests) keeps the in-memory limiter.
	SharedRateLimits bool
	CookieSecure     bool
	SessionTTL       time.Duration
	MasterKey        []byte
	// PreviousMasterKey is the old key during a rotation. New values are always
	// written with MasterKey; the old key is only tried when decrypting, until
	// cmd/rekey has re-encrypted every row and the old key can be removed.
	PreviousMasterKey []byte
	RetentionDays     int
	// MessageMaxAgeDays bounds how old a `received_at` a device may claim. The
	// app imports the phone's inbox when a sender is trusted, so this has to sit
	// at or above the app's own lookback; it defaults to one day more than the
	// retention window so a message at the very edge is never refused by a
	// few seconds of clock drift.
	MessageMaxAgeDays int
	// CheckoutTTL is how long a hosted checkout link stays usable. It is short on
	// purpose: the link stands for one amount and one order, and a stale link is a
	// stale promise about a price.
	CheckoutTTL time.Duration
	// SMTP settings for account-recovery mail. Any relay that speaks SMTP works —
	// the operator's own mailbox, Resend, SendGrid, a company server. All of them
	// are optional as a set: with no host configured, recovery mail is logged
	// instead of sent in development and refused in production (see mailer).
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	MailFrom     string
	// MailRelayURL is an HTTPS relay (the Vercel route when the API host blocks
	// outbound SMTP ports). When set it is used instead of direct SMTP, and the
	// shared secret authenticates the API to the relay.
	MailRelayURL    string
	MailRelaySecret string
	SkipMigrate     bool
}

// SMTPConfigured reports whether a complete SMTP relay was configured.
func (c Config) SMTPConfigured() bool {
	return c.SMTPHost != "" && c.MailFrom != ""
}

// MailRelayConfigured reports whether an HTTPS mail relay was configured.
func (c Config) MailRelayConfigured() bool {
	return c.MailRelayURL != "" && c.MailRelaySecret != ""
}

func Load() (Config, error) {
	sessionHours, err := envInt("PAYLIX_SESSION_TTL_HOURS", 168)
	if err != nil {
		return Config{}, err
	}
	retentionDays, err := envInt("PAYLIX_RETENTION_DAYS", 30)
	if err != nil {
		return Config{}, err
	}
	messageMaxAgeDays, err := envInt("PAYLIX_MESSAGE_MAX_AGE_DAYS", 31)
	if err != nil {
		return Config{}, err
	}
	checkoutMinutes, err := envInt("PAYLIX_CHECKOUT_TTL_MINUTES", 30)
	if err != nil {
		return Config{}, err
	}
	smtpPort, err := envInt("PAYLIX_SMTP_PORT", 587)
	if err != nil {
		return Config{}, err
	}
	trustedProxies, err := parseTrustedProxies(env("PAYLIX_TRUSTED_PROXIES", ""))
	if err != nil {
		return Config{}, err
	}
	envName := strings.ToLower(strings.TrimSpace(env("PAYLIX_ENV", "development")))
	if envName != "development" && envName != "production" {
		return Config{}, errors.New("PAYLIX_ENV must be development or production")
	}
	cfg := Config{
		Addr:              env("PAYLIX_ADDR", ":8080"),
		Env:               envName,
		DatabaseURL:       env("DATABASE_URL", "postgres://paylix:paylix-dev-password@localhost:5432/paylix?sslmode=disable"),
		PublicURL:         strings.TrimRight(env("PAYLIX_PUBLIC_URL", "http://localhost:3000"), "/"),
		CORSOrigins:       split(env("PAYLIX_CORS_ORIGINS", "http://localhost:3000")),
		TrustedProxies:    trustedProxies,
		ProxySecret:       os.Getenv("PAYLIX_PROXY_SECRET"),
		SharedRateLimits:  true,
		SessionTTL:        time.Duration(sessionHours) * time.Hour,
		RetentionDays:     retentionDays,
		MessageMaxAgeDays: messageMaxAgeDays,
		CheckoutTTL:       time.Duration(checkoutMinutes) * time.Minute,
		SMTPHost:          env("PAYLIX_SMTP_HOST", ""),
		SMTPPort:          smtpPort,
		SMTPUsername:      env("PAYLIX_SMTP_USERNAME", ""),
		SMTPPassword:      os.Getenv("PAYLIX_SMTP_PASSWORD"),
		MailFrom:          env("PAYLIX_MAIL_FROM", ""),
		MailRelayURL:      env("PAYLIX_MAIL_RELAY_URL", ""),
		MailRelaySecret:   os.Getenv("PAYLIX_MAIL_RELAY_SECRET"),
	}
	secure, err := strconv.ParseBool(env("PAYLIX_COOKIE_SECURE", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("PAYLIX_COOKIE_SECURE: %w", err)
	}
	cfg.CookieSecure = secure
	skip, err := strconv.ParseBool(env("PAYLIX_SKIP_MIGRATE", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("PAYLIX_SKIP_MIGRATE: %w", err)
	}
	cfg.SkipMigrate = skip
	key, err := base64.StdEncoding.DecodeString(os.Getenv("PAYLIX_MASTER_KEY"))
	if err != nil || len(key) != 32 {
		return Config{}, errors.New("PAYLIX_MASTER_KEY must be a base64-encoded 32-byte key")
	}
	cfg.MasterKey = key
	previousRaw := strings.TrimSpace(os.Getenv("PAYLIX_MASTER_KEY_PREVIOUS"))
	if previousRaw != "" {
		previous, err := base64.StdEncoding.DecodeString(previousRaw)
		if err != nil || len(previous) != 32 {
			return Config{}, errors.New("PAYLIX_MASTER_KEY_PREVIOUS must be a base64-encoded 32-byte key")
		}
		if string(previous) == string(key) {
			return Config{}, errors.New("PAYLIX_MASTER_KEY_PREVIOUS must differ from PAYLIX_MASTER_KEY")
		}
		cfg.PreviousMasterKey = previous
	}
	if cfg.SessionTTL <= 0 {
		return Config{}, errors.New("PAYLIX_SESSION_TTL_HOURS must be positive")
	}
	if cfg.RetentionDays < 1 || cfg.RetentionDays > 365 {
		return Config{}, errors.New("PAYLIX_RETENTION_DAYS must be between 1 and 365")
	}
	if cfg.MessageMaxAgeDays < 1 || cfg.MessageMaxAgeDays > 365 {
		return Config{}, errors.New("PAYLIX_MESSAGE_MAX_AGE_DAYS must be between 1 and 365")
	}
	if cfg.CheckoutTTL < time.Minute || cfg.CheckoutTTL > 24*time.Hour {
		return Config{}, errors.New("PAYLIX_CHECKOUT_TTL_MINUTES must be between 1 and 1440")
	}
	if cfg.SMTPPort < 1 || cfg.SMTPPort > 65535 {
		return Config{}, errors.New("PAYLIX_SMTP_PORT must be a valid port")
	}
	// SMTP is configured as a set. A host without a sender (or the reverse) would
	// silently drop recovery mail, which is worse than not configuring it at all.
	if (cfg.SMTPHost == "") != (cfg.MailFrom == "") {
		return Config{}, errors.New("PAYLIX_SMTP_HOST and PAYLIX_MAIL_FROM must be set together")
	}
	if cfg.SMTPUsername != "" && cfg.SMTPPassword == "" {
		return Config{}, errors.New("PAYLIX_SMTP_USERNAME is set without PAYLIX_SMTP_PASSWORD")
	}
	if (cfg.MailRelayURL == "") != (cfg.MailRelaySecret == "") {
		return Config{}, errors.New("PAYLIX_MAIL_RELAY_URL and PAYLIX_MAIL_RELAY_SECRET must be set together")
	}
	if cfg.MailRelayURL != "" {
		parsed, err := url.Parse(cfg.MailRelayURL)
		if err != nil || parsed.Host == "" {
			return Config{}, errors.New("PAYLIX_MAIL_RELAY_URL must be a valid URL")
		}
		if cfg.Env == "production" && parsed.Scheme != "https" {
			return Config{}, errors.New("PAYLIX_MAIL_RELAY_URL must use https in production")
		}
	}
	if cfg.Env == "production" {
		if string(cfg.MasterKey) == "dev-only-32-byte-key-do-not-use-" {
			return Config{}, errors.New("PAYLIX_MASTER_KEY must not use the development default in production")
		}
		if !cfg.CookieSecure {
			return Config{}, errors.New("PAYLIX_COOKIE_SECURE must be true in production")
		}
		if !strings.HasPrefix(cfg.PublicURL, "https://") {
			return Config{}, errors.New("PAYLIX_PUBLIC_URL must use https in production")
		}
		for _, origin := range cfg.CORSOrigins {
			if !strings.HasPrefix(origin, "https://") {
				return Config{}, errors.New("CORS origins must use https in production")
			}
		}
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	value, err := strconv.Atoi(env(key, strconv.Itoa(fallback)))
	if err != nil {
		return 0, fmt.Errorf("%s must be a whole number", key)
	}
	return value, nil
}

// parseTrustedProxies reads a comma-separated list of CIDRs or bare IPs. A bare
// address is accepted as a single-host prefix, because an operator naming one
// proxy should not have to remember whether it needs /32 or /128.
func parseTrustedProxies(value string) ([]netip.Prefix, error) {
	var proxies []netip.Prefix
	for _, item := range split(value) {
		if prefix, err := netip.ParsePrefix(item); err == nil {
			proxies = append(proxies, prefix.Masked())
			continue
		}
		addr, err := netip.ParseAddr(item)
		if err != nil {
			return nil, fmt.Errorf("PAYLIX_TRUSTED_PROXIES: %q is not an IP address or CIDR", item)
		}
		proxies = append(proxies, netip.PrefixFrom(addr.Unmap(), addr.Unmap().BitLen()))
	}
	return proxies, nil
}

func split(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if item := strings.TrimSpace(part); item != "" {
			result = append(result, item)
		}
	}
	return result
}
