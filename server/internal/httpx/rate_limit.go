package httpx

import (
	"context"
	"log"
	"sync"
	"time"
)

type rateLimitEntry struct {
	count int
	reset time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	entries map[string]rateLimitEntry
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{entries: make(map[string]rateLimitEntry)}
}

func (l *rateLimiter) allow(key string, limit int, window time.Duration) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.entries) > 10_000 {
		for existingKey, entry := range l.entries {
			if now.After(entry.reset) {
				delete(l.entries, existingKey)
			}
		}
	}
	entry, ok := l.entries[key]
	if !ok || now.After(entry.reset) {
		l.entries[key] = rateLimitEntry{count: 1, reset: now.Add(window)}
		return true
	}
	if entry.count >= limit {
		return false
	}
	entry.count++
	l.entries[key] = entry
	return true
}

func (l *rateLimiter) reached(key string, limit int, window time.Duration) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.entries[key]
	if !ok || now.After(entry.reset) {
		return false
	}
	return entry.count >= limit
}

// limitReached reports whether a key has used up its window without adding a
// request. It is paired with allow for actions that must only count failures.
func (s *Server) limitReached(ctx context.Context, key string, limit int, window time.Duration) bool {
	if s.store != nil && s.cfg.SharedRateLimits {
		reached, err := s.store.RateLimitReached(ctx, key, limit, window)
		if err == nil {
			return reached
		}
		if ctx.Err() == nil {
			log.Printf("rate limit read: %v; using the in-memory fallback", err)
		}
	}
	return s.limiter.reached(key, limit, window)
}

// allow is the one rate-limit gate every handler uses. With SharedRateLimits on
// it is a database counter, so a limit holds across processes and survives a
// restart. If the database cannot answer, the in-memory limiter still caps this
// process instead of failing open; the log line says the shared counter was
// skipped. Tests that build a Config literal get the in-memory limiter.
func (s *Server) allow(ctx context.Context, key string, limit int, window time.Duration) bool {
	if s.store != nil && s.cfg.SharedRateLimits {
		allowed, err := s.store.AllowRateLimit(ctx, key, limit, window)
		if err == nil {
			return allowed
		}
		if ctx.Err() == nil {
			log.Printf("rate limit store: %v; using the in-memory fallback", err)
		}
	}
	return s.limiter.allow(key, limit, window)
}
