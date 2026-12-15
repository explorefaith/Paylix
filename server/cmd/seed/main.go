package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"paylix/server/internal/config"
	"paylix/server/internal/crypto"
	"paylix/server/internal/fraud"
	"paylix/server/internal/store"
)

const (
	demoEmail    = "demo@swippay.test"
	demoPassword = "swippay-demo-password"
	demoAPIKey   = "plx_demo_DEV_ONLY_KEY_do_not_use_in_production"
)

func main() {
	// Seed only in an explicitly named development environment. A missing or
	// misspelled PAYLIX_ENV must never fall through to demo credentials.
	if env := strings.ToLower(strings.TrimSpace(os.Getenv("PAYLIX_ENV"))); env != "development" {
		log.Fatal("refusing to seed demo data: PAYLIX_ENV must be exactly \"development\"")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	merchantID, err := ensureMerchant(ctx, st)
	if err != nil {
		log.Fatal(err)
	}
	encryptor, err := crypto.NewEncryptor(cfg.MasterKey)
	if err != nil {
		log.Fatal(err)
	}
	deviceSecret := "demo-device-secret-do-not-use-in-production"
	encryptedDevice, err := encryptor.Encrypt([]byte(deviceSecret), []byte("device-secret"))
	if err != nil {
		log.Fatal(err)
	}
	if _, err := st.Pool().Exec(ctx,
		`INSERT INTO devices (merchant_id, name, secret_encrypted)
		 SELECT $1, 'Demo phone', $2
		 WHERE NOT EXISTS (SELECT 1 FROM devices WHERE merchant_id = $1 AND name = 'Demo phone')`,
		merchantID, encryptedDevice); err != nil {
		log.Fatal(err)
	}
	var deviceID string
	if err := st.Pool().QueryRow(ctx,
		`SELECT id::text FROM devices WHERE merchant_id = $1 AND name = 'Demo phone' LIMIT 1`,
		merchantID).Scan(&deviceID); err != nil {
		log.Fatal(err)
	}
	// Trusted senders live in trusted_senders now. The seed marks its rows as
	// server_admin demo data so they are clearly not configured by a real phone.
	for _, sender := range [][2]string{{"bkash", "bKash"}, {"nagad", "Nagad"}} {
		if _, err := st.Pool().Exec(ctx,
			`INSERT INTO trusted_senders (merchant_id, device_id, provider, sender_id, source, provider_confidence, note)
			 VALUES ($1, $2, $3, $4, 'server_admin', 'catalog', 'Demo data created by the seed.')
			 ON CONFLICT DO NOTHING`,
			merchantID, deviceID, sender[0], sender[1]); err != nil {
			log.Fatal(err)
		}
	}
	if _, err := st.Pool().Exec(ctx,
		`INSERT INTO api_keys (merchant_id, name, prefix, key_hash) VALUES ($1, 'Demo store key', $2, $3)
		 ON CONFLICT (key_hash) DO NOTHING`,
		merchantID, demoAPIKey[:12], crypto.SHA256(demoAPIKey)); err != nil {
		log.Fatal(err)
	}
	now := time.Now().UTC()
	transactions := []struct {
		provider string
		trx      string
		amount   int64
		sender   string
		order    string
		state    string
	}{
		{"bkash", "FAKE12345A", 125000, "01700000000", "seed-order-1", store.StateVerified},
		{"nagad", "NGD12345FAKE", 75000, "01800000000", "seed-order-2", store.StateSMSReceived},
	}
	for index, item := range transactions {
		occurredAt := now.Add(time.Duration(-index) * time.Hour)
		// The fingerprint is built the same way the server builds it, so the demo
		// rows behave like real ones.
		fingerprint := fraud.Fingerprint(item.provider, item.provider, item.trx, item.amount, item.sender, occurredAt, item.order)
		var transactionID string
		err := st.Pool().QueryRow(ctx,
			`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, reference, occurred_at,
			   state, risk_score, risk_level, confidence, fingerprint)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 0, 'none', 'observed', $9)
			 ON CONFLICT (merchant_id, provider, trx_id) DO NOTHING
			 RETURNING id::text`,
			merchantID, item.provider, item.trx, item.amount, item.sender, item.order, occurredAt,
			item.state, fingerprint).Scan(&transactionID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Fatal(err)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			if err := st.Pool().QueryRow(ctx,
				`SELECT id::text FROM transactions WHERE merchant_id = $1 AND provider = $2 AND trx_id = $3`,
				merchantID, item.provider, item.trx).Scan(&transactionID); err != nil {
				log.Fatal(err)
			}
		}
		// One evidence row and one order per demo payment, so the dashboard has
		// real rows behind every statistic.
		if _, err := st.Pool().Exec(ctx,
			`INSERT INTO sms_evidence (merchant_id, device_id, transaction_id, provider, sender_address,
			   trx_id, amount_paisa, payer_number, reference, occurred_at, received_at, fingerprint,
			   config_version, device_signature_verified, sender_trusted, address_provider_match,
			   parse_status, risk_score, risk_level, confidence, state, delete_after)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10, $11, 1, true, true, true,
			   'parsed', 0, 'none', 'observed', $12, now() + interval '30 days')
			 ON CONFLICT DO NOTHING`,
			merchantID, deviceID, transactionID, item.provider, item.provider, item.trx, item.amount,
			item.sender, item.order, occurredAt, fingerprint, item.state); err != nil {
			log.Fatal(err)
		}
		if _, err := st.Pool().Exec(ctx,
			`INSERT INTO payment_orders (merchant_id, order_id, expected_amount_paisa, reference, state, matched_transaction_id)
			 VALUES ($1, $2, $3, $2, $4, $5)
			 ON CONFLICT DO NOTHING`,
			merchantID, item.order, item.amount, item.state, transactionID); err != nil {
			log.Fatal(err)
		}
		// A verified demo payment also carries the order that claimed it, so the
		// demo rows are internally consistent.
		if item.state == store.StateVerified {
			if _, err := st.Pool().Exec(ctx,
				`UPDATE transactions SET claimed_order_id = $3, claimed_at = $4
				 WHERE merchant_id = $1 AND trx_id = $2 AND claimed_order_id IS NULL`,
				merchantID, item.trx, item.order, occurredAt); err != nil {
				log.Fatal(err)
			}
		}
	}
	// One clearly labelled demo fraud event so the review centre is not empty.
	demoPayer := "01779469204"
	if _, err := st.Pool().Exec(ctx,
		`INSERT INTO fraud_events (merchant_id, kind, severity, risk_score, confidence, provider,
		   identifier_hash, identifier_masked, detail)
		 VALUES ($1, 'untrusted_sender', 'critical', 60, 'observed', 'bkash', $2, $3,
		   jsonb_build_object('reason', 'Demo data: a payment message arrived from an address that is not trusted.',
		                      'demo', true))
		 ON CONFLICT DO NOTHING`,
		merchantID,
		crypto.HashedIdentifier(cfg.MasterKey, merchantID, demoPayer),
		fraud.MaskNumber(demoPayer)); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Demo merchant: %s\nDemo password: %s\nDemo API key: %s\nDemo device secret: %s\n", demoEmail, demoPassword, demoAPIKey, deviceSecret)
}

func ensureMerchant(ctx context.Context, st *store.Store) (string, error) {
	merchant, _, err := st.MerchantByEmail(ctx, demoEmail)
	if err == nil {
		return merchant.ID, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return "", err
	}
	hash, err := crypto.HashPassword(demoPassword)
	if err != nil {
		return "", err
	}
	merchant, err = st.CreateMerchant(ctx, demoEmail, hash)
	if err != nil {
		return "", err
	}
	return merchant.ID, nil
}
