package httpx

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"swippay/server/internal/config"
)



func TestSharedRateLimitUsesTheStore(t *testing.T) {
	first := newTestServerWithConfig(t, func(cfg *config.Config) { cfg.SharedRateLimits = true })
	second := newTestServerWithConfig(t, func(cfg *config.Config) { cfg.SharedRateLimits = true })
	ctx := context.Background()
	key := "shared-limit-test:" + uuid.NewString()

	if !first.allow(ctx, key, 2, time.Minute) {
		t.Fatal("first request was refused")
	}
	if !second.allow(ctx, key, 2, time.Minute) {
		t.Fatal("second request, on a second server, was refused")
	}
	if second.allow(ctx, key, 2, time.Minute) {
		t.Fatal("third request was allowed past the shared limit")
	}
}
