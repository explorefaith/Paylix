package httpx

import (
	"context"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"paylix/server/internal/config"
)

func mustPrefix(t *testing.T, value string) netip.Prefix {
	t.Helper()
	prefix, err := netip.ParsePrefix(value)
	if err != nil {
		t.Fatal(err)
	}
	return prefix
}

func TestClientIPBehindTrustedProxy(t *testing.T) {
	server := &Server{cfg: config.Config{TrustedProxies: []netip.Prefix{
		mustPrefix(t, "10.0.0.0/8"),
		mustPrefix(t, "2001:db8::/32"),
	}}}
	cases := []struct {
		name       string
		remoteAddr string
		forwarded  []string
		want       string
	}{
		{"direct caller, header ignored", "203.0.113.9:4000", []string{"1.2.3.4"}, "203.0.113.9"},
		{"one trusted proxy", "10.0.0.2:443", []string{"203.0.113.7"}, "203.0.113.7"},
		{"spoofed left-hand list is ignored", "10.0.0.2:443", []string{"198.51.100.1, 203.0.113.7"}, "203.0.113.7"},
		{"two trusted proxies in the chain", "10.0.0.2:443", []string{"203.0.113.7, 10.1.2.3"}, "203.0.113.7"},
		{"untrusted peer sending the header", "198.51.100.20:5000", []string{"203.0.113.7"}, "198.51.100.20"},
		{"multiple header lines", "10.0.0.2:443", []string{"198.51.100.1", "203.0.113.8"}, "203.0.113.8"},
		{"trusted proxy with no header", "10.0.0.2:443", nil, "10.0.0.2"},
		{"malformed right entry falls back to the peer", "10.0.0.2:443", []string{"203.0.113.7, not-an-ip"}, "10.0.0.2"},
		{"ipv6 proxy and client", "[2001:db8::1]:443", []string{"2001:db8:aaaa::9"}, "2001:db8:aaaa::9"},
		{"no trusted proxies configured", "127.0.0.1:1234", []string{"203.0.113.7"}, "127.0.0.1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/v1/auth/login", nil)
			request.RemoteAddr = tc.remoteAddr
			for _, value := range tc.forwarded {
				request.Header.Add("X-Forwarded-For", value)
			}
			if got := server.clientIP(request); got != tc.want {
				t.Fatalf("clientIP = %q, want %q", got, tc.want)
			}
		})
	}
}

// Without a database the in-memory limiter is still the gate, so unit tests do
// not need PostgreSQL for a limit that never reaches the store.
func TestAllowFallsBackToMemoryWithoutAStore(t *testing.T) {
	server := &Server{limiter: newRateLimiter()}
	ctx := context.Background()
	if !server.allow(ctx, "key", 2, time.Minute) {
		t.Fatal("first request was refused")
	}
	if !server.allow(ctx, "key", 2, time.Minute) {
		t.Fatal("second request was refused")
	}
	if server.allow(ctx, "key", 2, time.Minute) {
		t.Fatal("third request was allowed past the limit")
	}
}
