package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

var (
	oldKey = []byte("0123456789abcdef0123456789abcdef")
	newKey = []byte("fedcba9876543210fedcba9876543210")
)

// A rotation moves every encrypted column to the new key, and a second run
// changes nothing.
func TestRekeyRotatesEveryEncryptedColumn(t *testing.T) {
	databaseURL := os.Getenv("PAYLIX_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PAYLIX_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx := context.Background()
	// The rekey command scans every row in the database, so this test uses its
	// own schema: a shared test database holds rows encrypted with other keys and
	// they would (correctly) be reported as unreadable by this rotation.
	schema := "rekey_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	bootstrap, err := store.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bootstrap.Pool().Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		bootstrap.Close()
		t.Fatal(err)
	}
	bootstrap.Close()
	t.Cleanup(func() {
		cleanup, err := store.Open(ctx, databaseURL)
		if err != nil {
			return
		}
		defer cleanup.Close()
		_, _ = cleanup.Pool().Exec(ctx, `DROP SCHEMA `+schema+` CASCADE`)
	})
	separator := "?"
	if strings.Contains(databaseURL, "?") {
		separator = "&"
	}
	scopedURL := databaseURL + separator + "search_path=" + schema
	if err := store.Migrate(scopedURL); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(ctx, scopedURL)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	oldEncryptor, err := crypto.NewEncryptor(oldKey)
	if err != nil {
		t.Fatal(err)
	}
	merchant, err := st.CreateMerchant(ctx, "rekey-"+uuid.NewString()+"@example.test", "not-a-real-hash")
	if err != nil {
		t.Fatal(err)
	}
	deviceSecret, err := oldEncryptor.Encrypt([]byte("device-secret-value"), []byte("device-secret"))
	if err != nil {
		t.Fatal(err)
	}
	deviceID := uuid.NewString()
	if _, err := st.Pool().Exec(ctx,
		`INSERT INTO devices (id, merchant_id, name, secret_encrypted) VALUES ($1, $2, 'Old phone', $3)`,
		deviceID, merchant.ID, deviceSecret); err != nil {
		t.Fatal(err)
	}
	messageBody, err := oldEncryptor.Encrypt([]byte("raw sms body"), []byte("message:"+merchant.ID))
	if err != nil {
		t.Fatal(err)
	}
	messageID := uuid.NewString()
	if _, err := st.Pool().Exec(ctx,
		`INSERT INTO messages (id, merchant_id, device_id, provider, raw_encrypted, status, received_at, delete_after)
		 VALUES ($1, $2, $3, 'bkash', $4, 'unparsed', now(), now() + interval '1 day')`,
		messageID, merchant.ID, deviceID, messageBody); err != nil {
		t.Fatal(err)
	}
	webhookSecret, err := oldEncryptor.Encrypt([]byte("whsec_old_value"), []byte("webhook-secret"))
	if err != nil {
		t.Fatal(err)
	}
	webhookID := uuid.NewString()
	if _, err := st.Pool().Exec(ctx,
		`INSERT INTO webhooks (id, merchant_id, url, secret_encrypted) VALUES ($1, $2, 'https://shop.example.test/hook', $3)`,
		webhookID, merchant.ID, webhookSecret); err != nil {
		t.Fatal(err)
	}
	totpSecret, err := oldEncryptor.Encrypt([]byte("JBSWY3DPEHPK3PXP"), []byte("totp-secret"))
	if err != nil {
		t.Fatal(err)
	}
	totpID := uuid.NewString()
	if _, err := st.Pool().Exec(ctx,
		`INSERT INTO totp_credentials (id, merchant_id, secret_encrypted) VALUES ($1, $2, $3)`,
		totpID, merchant.ID, totpSecret); err != nil {
		t.Fatal(err)
	}

	current, err := crypto.NewEncryptor(newKey, oldKey)
	if err != nil {
		t.Fatal(err)
	}
	oldOnly, err := crypto.NewEncryptor(oldKey)
	if err != nil {
		t.Fatal(err)
	}
	report, err := run(ctx, st, current, oldOnly)
	if err != nil {
		t.Fatal(err)
	}
	if report.VerifyOnly {
		t.Fatal("a rotation with a previous key was reported as verify-only")
	}
	if got := failures(report); got != 0 {
		t.Fatalf("rotation failures = %d", got)
	}
	for _, table := range report.Tables {
		if table.Rotated != 1 || table.Current != 0 || table.Scanned != 1 {
			t.Fatalf("unexpected report for %s: %+v", table.Name, table)
		}
	}

	newOnly, err := crypto.NewEncryptor(newKey)
	if err != nil {
		t.Fatal(err)
	}
	check := func(name string, value []byte, context []byte, want string) {
		t.Helper()
		plaintext, err := newOnly.Decrypt(value, context)
		if err != nil {
			t.Fatalf("%s was not moved to the new key: %v", name, err)
		}
		if string(plaintext) != want {
			t.Fatalf("%s plaintext = %q, want %q", name, plaintext, want)
		}
	}
	var deviceValue, messageValue, webhookValue, totpValue []byte
	if err := st.Pool().QueryRow(ctx, `SELECT secret_encrypted FROM devices WHERE id = $1`, deviceID).Scan(&deviceValue); err != nil {
		t.Fatal(err)
	}
	if err := st.Pool().QueryRow(ctx, `SELECT raw_encrypted FROM messages WHERE id = $1`, messageID).Scan(&messageValue); err != nil {
		t.Fatal(err)
	}
	if err := st.Pool().QueryRow(ctx, `SELECT secret_encrypted FROM webhooks WHERE id = $1`, webhookID).Scan(&webhookValue); err != nil {
		t.Fatal(err)
	}
	if err := st.Pool().QueryRow(ctx, `SELECT secret_encrypted FROM totp_credentials WHERE id = $1`, totpID).Scan(&totpValue); err != nil {
		t.Fatal(err)
	}
	check("device secret", deviceValue, []byte("device-secret"), "device-secret-value")
	check("message body", messageValue, []byte("message:"+merchant.ID), "raw sms body")
	check("webhook secret", webhookValue, []byte("webhook-secret"), "whsec_old_value")
	check("totp secret", totpValue, []byte("totp-secret"), "JBSWY3DPEHPK3PXP")

	// Running it again changes nothing and reports every row as current.
	second, err := run(ctx, st, current, oldOnly)
	if err != nil {
		t.Fatal(err)
	}
	if got := failures(second); got != 0 {
		t.Fatalf("second run failures = %d", got)
	}
	for _, table := range second.Tables {
		if table.Rotated != 0 || table.Current != 1 {
			t.Fatalf("second run should be a no-op for %s: %+v", table.Name, table)
		}
	}

	// Verify-only mode (no previous key) reports no failures for current rows.
	verify, err := run(ctx, st, newOnly, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !verify.VerifyOnly || failures(verify) != 0 {
		t.Fatalf("verify-only run failed: %+v", verify)
	}
}
