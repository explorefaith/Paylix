package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)



func TestRateLimitIsSharedAndPersistent(t *testing.T) {
	databaseURL := os.Getenv("SWIPPAY_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set SWIPPAY_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	if err := Migrate(databaseURL); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	first, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Open(ctx, databaseURL)
	if err != nil {
		first.Close()
		t.Fatal(err)
	}
	key := "test-limit:" + uuid.NewString()

	allowed, err := first.AllowRateLimit(ctx, key, 2, time.Minute)
	if err != nil || !allowed {
		t.Fatalf("first request: allowed=%v err=%v", allowed, err)
	}
	allowed, err = second.AllowRateLimit(ctx, key, 2, time.Minute)
	if err != nil || !allowed {
		t.Fatalf("second request on a second pool: allowed=%v err=%v", allowed, err)
	}
	allowed, err = second.AllowRateLimit(ctx, key, 2, time.Minute)
	if err != nil || allowed {
		t.Fatalf("third request should be refused across pools: allowed=%v err=%v", allowed, err)
	}

	
	first.Close()
	second.Close()
	restarted, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	databaseRestarted := true
	defer func() {
		if databaseRestarted {
			restarted.Close()
		}
	}()
	allowed, err = restarted.AllowRateLimit(ctx, key, 2, time.Minute)
	if err != nil || allowed {
		t.Fatalf("a restart reset the rate limit: allowed=%v err=%v", allowed, err)
	}
}
