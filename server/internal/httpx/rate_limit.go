package httpx

import (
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
