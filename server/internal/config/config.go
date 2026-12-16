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
	
	
	
	TrustedProxies []netip.Prefix
	
	
	
	ProxySecret string
	
	
	
	SharedRateLimits bool
	CookieSecure     bool
	SessionTTL       time.Duration
	MasterKey        []byte
	
	
	
	PreviousMasterKey []byte
	RetentionDays     int
	
	
	
	
	
	MessageMaxAgeDays int
	
	
	
	CheckoutTTL time.Duration
	
	
	
	
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	MailFrom     string
	
	
	
	MailRelayURL    string
	MailRelaySecret string
	SkipMigrate     bool
}


func (c Config) SMTPConfigured() bool {
	return c.SMTPHost != "" && c.MailFrom != ""
}


func (c Config) MailRelayConfigured() bool {
	return c.MailRelayURL != "" && c.MailRelaySecret != ""
}

func Load() (Config, error) {
	sessionHours, err := envInt("SWIPPAY_SESSION_TTL_HOURS", 168)
	if err != nil {
		return Config{}, err
	}
	retentionDays, err := envInt("SWIPPAY_RETENTION_DAYS", 30)
	if err != nil {
		return Config{}, err
	}
	messageMaxAgeDays, err := envInt("SWIPPAY_MESSAGE_MAX_AGE_DAYS", 31)
	if err != nil {
		return Config{}, err
	}
	checkoutMinutes, err := envInt("SWIPPAY_CHECKOUT_TTL_MINUTES", 30)
	if err != nil {
		return Config{}, err
	}
	smtpPort, err := envInt("SWIPPAY_SMTP_PORT", 587)
	if err != nil {
		return Config{}, err
	}
	trustedProxies, err := parseTrustedProxies(env("SWIPPAY_TRUSTED_PROXIES", ""))
	if err != nil {
		return Config{}, err
	}
	envName := strings.ToLower(strings.TrimSpace(env("SWIPPAY_ENV", "development")))
	if envName != "development" && envName != "production" {
		return Config{}, errors.New("SWIPPAY_ENV must be development or production")
	}
	cfg := Config{
		Addr:              env("SWIPPAY_ADDR", ":8080"),
		Env:               envName,
		DatabaseURL:       env("DATABASE_URL", "postgres://swippay:swippay-dev-password@localhost:5432/swippay?sslmode=disable"),
		PublicURL:         strings.TrimRight(env("SWIPPAY_PUBLIC_URL", "http://localhost:3000"), "/"),
		CORSOrigins:       split(env("SWIPPAY_CORS_ORIGINS", "http://localhost:3000")),
		TrustedProxies:    trustedProxies,
		ProxySecret:       os.Getenv("SWIPPAY_PROXY_SECRET"),
		SharedRateLimits:  true,
		SessionTTL:        time.Duration(sessionHours) * time.Hour,
		RetentionDays:     retentionDays,
		MessageMaxAgeDays: messageMaxAgeDays,
		CheckoutTTL:       time.Duration(checkoutMinutes) * time.Minute,
		SMTPHost:          env("SWIPPAY_SMTP_HOST", ""),
		SMTPPort:          smtpPort,
		SMTPUsername:      env("SWIPPAY_SMTP_USERNAME", ""),
		SMTPPassword:      os.Getenv("SWIPPAY_SMTP_PASSWORD"),
		MailFrom:          env("SWIPPAY_MAIL_FROM", ""),
		MailRelayURL:      env("SWIPPAY_MAIL_RELAY_URL", ""),
		MailRelaySecret:   os.Getenv("SWIPPAY_MAIL_RELAY_SECRET"),
	}
	secure, err := strconv.ParseBool(env("SWIPPAY_COOKIE_SECURE", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("SWIPPAY_COOKIE_SECURE: %w", err)
	}
	cfg.CookieSecure = secure
	skip, err := strconv.ParseBool(env("SWIPPAY_SKIP_MIGRATE", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("SWIPPAY_SKIP_MIGRATE: %w", err)
	}
	cfg.SkipMigrate = skip
	key, err := base64.StdEncoding.DecodeString(os.Getenv("SWIPPAY_MASTER_KEY"))
	if err != nil || len(key) != 32 {
		return Config{}, errors.New("SWIPPAY_MASTER_KEY must be a base64-encoded 32-byte key")
	}
	cfg.MasterKey = key
	previousRaw := strings.TrimSpace(os.Getenv("SWIPPAY_MASTER_KEY_PREVIOUS"))
	if previousRaw != "" {
		previous, err := base64.StdEncoding.DecodeString(previousRaw)
		if err != nil || len(previous) != 32 {
			return Config{}, errors.New("SWIPPAY_MASTER_KEY_PREVIOUS must be a base64-encoded 32-byte key")
		}
		if string(previous) == string(key) {
			return Config{}, errors.New("SWIPPAY_MASTER_KEY_PREVIOUS must differ from SWIPPAY_MASTER_KEY")
		}
		cfg.PreviousMasterKey = previous
	}
	if cfg.SessionTTL <= 0 {
		return Config{}, errors.New("SWIPPAY_SESSION_TTL_HOURS must be positive")
	}
	if cfg.RetentionDays < 1 || cfg.RetentionDays > 365 {
		return Config{}, errors.New("SWIPPAY_RETENTION_DAYS must be between 1 and 365")
	}
	if cfg.MessageMaxAgeDays < 1 || cfg.MessageMaxAgeDays > 365 {
		return Config{}, errors.New("SWIPPAY_MESSAGE_MAX_AGE_DAYS must be between 1 and 365")
	}
	if cfg.CheckoutTTL < time.Minute || cfg.CheckoutTTL > 24*time.Hour {
		return Config{}, errors.New("SWIPPAY_CHECKOUT_TTL_MINUTES must be between 1 and 1440")
	}
	if cfg.SMTPPort < 1 || cfg.SMTPPort > 65535 {
		return Config{}, errors.New("SWIPPAY_SMTP_PORT must be a valid port")
	}
	
	
	if (cfg.SMTPHost == "") != (cfg.MailFrom == "") {
		return Config{}, errors.New("SWIPPAY_SMTP_HOST and SWIPPAY_MAIL_FROM must be set together")
	}
	if cfg.SMTPUsername != "" && cfg.SMTPPassword == "" {
		return Config{}, errors.New("SWIPPAY_SMTP_USERNAME is set without SWIPPAY_SMTP_PASSWORD")
	}
	if (cfg.MailRelayURL == "") != (cfg.MailRelaySecret == "") {
		return Config{}, errors.New("SWIPPAY_MAIL_RELAY_URL and SWIPPAY_MAIL_RELAY_SECRET must be set together")
	}
	if cfg.MailRelayURL != "" {
		parsed, err := url.Parse(cfg.MailRelayURL)
		if err != nil || parsed.Host == "" {
			return Config{}, errors.New("SWIPPAY_MAIL_RELAY_URL must be a valid URL")
		}
		if cfg.Env == "production" && parsed.Scheme != "https" {
			return Config{}, errors.New("SWIPPAY_MAIL_RELAY_URL must use https in production")
		}
	}
	if cfg.Env == "production" {
		if string(cfg.MasterKey) == "dev-only-32-byte-key-do-not-use-" {
			return Config{}, errors.New("SWIPPAY_MASTER_KEY must not use the development default in production")
		}
		if !cfg.CookieSecure {
			return Config{}, errors.New("SWIPPAY_COOKIE_SECURE must be true in production")
		}
		if !strings.HasPrefix(cfg.PublicURL, "https://") {
			return Config{}, errors.New("SWIPPAY_PUBLIC_URL must use https in production")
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




func parseTrustedProxies(value string) ([]netip.Prefix, error) {
	var proxies []netip.Prefix
	for _, item := range split(value) {
		if prefix, err := netip.ParsePrefix(item); err == nil {
			proxies = append(proxies, prefix.Masked())
			continue
		}
		addr, err := netip.ParseAddr(item)
		if err != nil {
			return nil, fmt.Errorf("SWIPPAY_TRUSTED_PROXIES: %q is not an IP address or CIDR", item)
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
