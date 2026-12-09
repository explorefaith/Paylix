package config

import "testing"

func TestLoadRejectsInvalidNumbers(t *testing.T) {
	t.Setenv("PAYLIX_ENV", "development")
	t.Setenv("PAYLIX_MASTER_KEY", "ZGV2LW9ubHktMzItYnl0ZS1rZXktZG8tbm90LXVzZS0=")
	t.Setenv("PAYLIX_SESSION_TTL_HOURS", "not-a-number")
	if _, err := Load(); err == nil {
		t.Fatal("invalid session lifetime was accepted")
	}
}
