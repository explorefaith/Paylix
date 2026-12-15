package store

import (
	"context"
	"time"
)

// AllowRateLimit counts one request against a fixed window for key and reports
// whether it is within limit. The increment is a single upsert, so two processes
// handling the same key at the same instant still see one shared counter.
func (s *Store) AllowRateLimit(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	if limit <= 0 || window <= 0 {
		return false, nil
	}
	windowStart := time.Now().UTC().Truncate(window)
	var count int
	err := s.pool.QueryRow(ctx,
		`INSERT INTO rate_limits (bucket_key, window_start, count)
		 VALUES ($1, $2, 1)
		 ON CONFLICT (bucket_key, window_start) DO UPDATE SET count = rate_limits.count + 1
		 RETURNING count`,
		key, windowStart).Scan(&count)
	if err != nil {
		return false, err
	}
	return count <= limit, nil
}
