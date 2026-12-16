package config

import "testing"

func TestLoadParsesTrustedProxies(t *testing.T) {
	t.Setenv("SWIPPAY_ENV", "development")
	t.Setenv("SWIPPAY_MASTER_KEY", "ZGV2LW9ubHktMzItYnl0ZS1rZXktZG8tbm90LXVzZS0=")
	t.Setenv("SWIPPAY_TRUSTED_PROXIES", "10.0.0.0/8, 127.0.0.1, 2001:db8::/32")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.TrustedProxies) != 3 {
		t.Fatalf("trusted proxies = %v, want three", cfg.TrustedProxies)
	}
	if cfg.TrustedProxies[1].String() != "127.0.0.1/32" {
		t.Fatalf("a bare IP should become a single-host prefix, got %s", cfg.TrustedProxies[1])
	}
}

func TestLoadRejectsInvalidTrustedProxy(t *testing.T) {
	t.Setenv("SWIPPAY_ENV", "development")
	t.Setenv("SWIPPAY_MASTER_KEY", "ZGV2LW9ubHktMzItYnl0ZS1rZXktZG8tbm90LXVzZS0=")
	t.Setenv("SWIPPAY_TRUSTED_PROXIES", "10.0.0.0/8, not-an-ip")
	if _, err := Load(); err == nil {
		t.Fatal("an invalid trusted proxy was accepted")
	}
}

func TestLoadRejectsInvalidNumbers(t *testing.T) {
	t.Setenv("SWIPPAY_ENV", "development")
	t.Setenv("SWIPPAY_MASTER_KEY", "ZGV2LW9ubHktMzItYnl0ZS1rZXktZG8tbm90LXVzZS0=")
	t.Setenv("SWIPPAY_SESSION_TTL_HOURS", "not-a-number")
	if _, err := Load(); err == nil {
		t.Fatal("invalid session lifetime was accepted")
	}
}




func TestLoadRejectsPartialSMTPConfiguration(t *testing.T) {
	setValidBase := func(t *testing.T) {
		t.Setenv("SWIPPAY_ENV", "development")
		t.Setenv("SWIPPAY_MASTER_KEY", "ZGV2LW9ubHktMzItYnl0ZS1rZXktZG8tbm90LXVzZS0=")
	}

	t.Run("host without sender", func(t *testing.T) {
		setValidBase(t)
		t.Setenv("SWIPPAY_SMTP_HOST", "smtp.example.test")
		if _, err := Load(); err == nil {
			t.Fatal("a relay host with no sender was accepted")
		}
	})

	t.Run("sender without host", func(t *testing.T) {
		setValidBase(t)
		t.Setenv("SWIPPAY_MAIL_FROM", "SwipPay <swippay@example.test>")
		if _, err := Load(); err == nil {
			t.Fatal("a sender with no relay was accepted")
		}
	})

	t.Run("username without password", func(t *testing.T) {
		setValidBase(t)
		t.Setenv("SWIPPAY_SMTP_HOST", "smtp.example.test")
		t.Setenv("SWIPPAY_MAIL_FROM", "swippay@example.test")
		t.Setenv("SWIPPAY_SMTP_USERNAME", "swippay")
		if _, err := Load(); err == nil {
			t.Fatal("a relay username with no password was accepted")
		}
	})

	t.Run("complete configuration loads", func(t *testing.T) {
		setValidBase(t)
		t.Setenv("SWIPPAY_SMTP_HOST", "smtp.example.test")
		t.Setenv("SWIPPAY_MAIL_FROM", "swippay@example.test")
		t.Setenv("SWIPPAY_SMTP_USERNAME", "swippay")
		t.Setenv("SWIPPAY_SMTP_PASSWORD", "app-password")
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.SMTPConfigured() {
			t.Fatal("a complete relay was reported as unconfigured")
		}
		if cfg.SMTPPort != 587 {
			t.Fatalf("default port = %d, want 587", cfg.SMTPPort)
		}
	})

	t.Run("no relay at all is allowed", func(t *testing.T) {
		setValidBase(t)
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.SMTPConfigured() {
			t.Fatal("an empty relay was reported as configured")
		}
	})
}
