package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"paylix/server/internal/config"
	"paylix/server/internal/crypto"
	"paylix/server/internal/store"
)

const (
	demoEmail    = "demo@paylix.test"
	demoPassword = "paylix-demo-password"
	demoAPIKey   = "plx_demo_DEV_ONLY_KEY_do_not_use_in_production"
)

func main() {
	if os.Getenv("PAYLIX_ENV") == "production" {
		log.Fatal("refusing to seed demo data in production")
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
	for _, sender := range [][2]string{{"bkash", "bKash"}, {"nagad", "Nagad"}} {
		if _, err := st.Pool().Exec(ctx,
			`INSERT INTO allowed_senders (merchant_id, provider, sender_id) VALUES ($1, $2, $3)
			 ON CONFLICT (merchant_id, provider, sender_id) DO NOTHING`,
			merchantID, sender[0], sender[1]); err != nil {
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
	}{
		{"bkash", "FAKE12345A", 125000, "01700000000", "seed-order-1"},
		{"nagad", "NGD12345FAKE", 75000, "01800000000", "seed-order-2"},
	}
	for index, item := range transactions {
		if _, err := st.Pool().Exec(ctx,
			`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, reference, occurred_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 ON CONFLICT (merchant_id, provider, trx_id) DO NOTHING`,
			merchantID, item.provider, item.trx, item.amount, item.sender, item.order, now.Add(time.Duration(-index)*time.Hour)); err != nil {
			log.Fatal(err)
		}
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
