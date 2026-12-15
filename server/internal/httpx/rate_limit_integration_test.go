package httpx

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/config"
)

// A server configured the way Load configures it uses the shared database
// counter, so the limit holds across requests and servers on one database.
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
