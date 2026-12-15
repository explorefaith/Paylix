package store

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestConcurrentClaims(t *testing.T) {
	databaseURL := os.Getenv("PAYLIX_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PAYLIX_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	if err := Migrate(databaseURL); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	st, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)

	merchant, err := st.CreateMerchant(ctx, fmt.Sprintf("claims-%s@example.test", uuid.NewString()), "not-a-real-hash")
	if err != nil {
		t.Fatal(err)
	}
	trxID := "CONC" + uuid.NewString()[:8]
	insertTransaction(t, ctx, st, merchant.ID, trxID, 125000)

	type claimResult struct {
		order  string
		result string
	}
	results := make(chan claimResult, 2)
	errors := make(chan error, 2)
	start := make(chan struct{})
	var wait sync.WaitGroup
	for _, order := range []string{"order-one", "order-two"} {
		wait.Add(1)
		go func(orderID string) {
			defer wait.Done()
			<-start
			result, err := st.ClaimVerification(ctx, merchant.ID, "bkash", trxID, orderID, 125000)
			if err != nil {
				errors <- err
				return
			}
			results <- claimResult{order: orderID, result: result}
		}(order)
	}
	close(start)
	wait.Wait()
	close(results)
	close(errors)
	for err := range errors {
		t.Fatal(err)
	}
	counts := map[string]int{}
	winner := ""
	for claim := range results {
		counts[claim.result]++
		if claim.result == ResultVerified {
			winner = claim.order
		}
	}
	if counts[ResultVerified] != 1 || counts[ResultAlreadyUsed] != 1 || winner == "" {
		t.Fatalf("expected one verified and one already_used, got %#v", counts)
	}

	replay, err := st.ClaimVerification(ctx, merchant.ID, "bkash", trxID, winner, 125000)
	if err != nil {
		t.Fatal(err)
	}
	if replay != ResultVerified {
		t.Fatalf("same order did not replay its result: %s", replay)
	}
	replay, err = st.ClaimVerification(ctx, merchant.ID, "bkash", trxID, winner, 1)
	if err != nil {
		t.Fatal(err)
	}
	if replay != ResultVerified {
		t.Fatalf("same order changed its result: %s", replay)
	}

	secondTrx := "MISM" + uuid.NewString()[:8]
	insertTransaction(t, ctx, st, merchant.ID, secondTrx, 90000)
	mismatch, err := st.ClaimVerification(ctx, merchant.ID, "bkash", secondTrx, "order-three", 100)
	if err != nil {
		t.Fatal(err)
	}
	if mismatch != ResultAmountMismatch {
		t.Fatalf("expected amount_mismatch, got %s", mismatch)
	}
	missing, err := st.ClaimVerification(ctx, merchant.ID, "bkash", "NOSUCH"+uuid.NewString()[:6], "order-four", 100)
	if err != nil {
		t.Fatal(err)
	}
	if missing != ResultNotFound {
		t.Fatalf("expected not_found, got %s", missing)
	}
}

func TestCleanupDeletesExpiredMessages(t *testing.T) {
	databaseURL := os.Getenv("PAYLIX_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PAYLIX_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	if err := Migrate(databaseURL); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	st, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	merchant, err := st.CreateMerchant(ctx, fmt.Sprintf("retention-%s@example.test", uuid.NewString()), "not-a-real-hash")
	if err != nil {
		t.Fatal(err)
	}
	expiredID := uuid.NewString()
	freshID := uuid.NewString()
	for _, item := range []struct {
		id     string
		delete time.Time
	}{
		{expiredID, time.Now().Add(-time.Hour)},
		{freshID, time.Now().Add(time.Hour)},
	} {
		_, err := st.Pool().Exec(ctx,
			`INSERT INTO messages (id, merchant_id, provider, raw_encrypted, status, received_at, delete_after)
			 VALUES ($1, $2, 'bkash', $3, 'unparsed', now(), $4)`,
			item.id, merchant.ID, []byte("ciphertext"), item.delete)
		if err != nil {
			t.Fatal(err)
		}
	}
	// Recovery tokens are dead once they expire, so the retention job should
	// remove an old one and keep a live one. A week of grace means only a token
	// expired for longer than that is collected.
	oldTokenID := uuid.NewString()
	liveTokenID := uuid.NewString()
	for _, item := range []struct {
		id      string
		expires time.Time
	}{
		{oldTokenID, time.Now().Add(-8 * 24 * time.Hour)},
		{liveTokenID, time.Now().Add(-time.Hour)},
	} {
		if _, err := st.Pool().Exec(ctx,
			`INSERT INTO auth_tokens (id, merchant_id, purpose, token_hash, expires_at)
			 VALUES ($1, $2, 'email_verify', $3, $4)`,
			item.id, merchant.ID, []byte(uuid.NewString()), item.expires); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.Cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	var expiredExists, freshExists, oldTokenExists, liveTokenExists bool
	if err := st.Pool().QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE id = $1)`, expiredID).Scan(&expiredExists); err != nil {
		t.Fatal(err)
	}
	if err := st.Pool().QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE id = $1)`, freshID).Scan(&freshExists); err != nil {
		t.Fatal(err)
	}
	if err := st.Pool().QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM auth_tokens WHERE id = $1)`, oldTokenID).Scan(&oldTokenExists); err != nil {
		t.Fatal(err)
	}
	if err := st.Pool().QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM auth_tokens WHERE id = $1)`, liveTokenID).Scan(&liveTokenExists); err != nil {
		t.Fatal(err)
	}
	if expiredExists || !freshExists {
		t.Fatalf("unexpected retention result: expired=%v fresh=%v", expiredExists, freshExists)
	}
	if oldTokenExists || !liveTokenExists {
		t.Fatalf("unexpected token retention: expired=%v live=%v", oldTokenExists, liveTokenExists)
	}
}

func insertTransaction(t *testing.T, ctx context.Context, st *Store, merchantID, trxID string, amount int64) {
	t.Helper()
	_, err := st.Pool().Exec(ctx,
		`INSERT INTO transactions (merchant_id, provider, trx_id, amount_paisa, sender_number, occurred_at)
		 VALUES ($1, 'bkash', $2, $3, '01700000000', $4)`,
		merchantID, trxID, amount, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
}
