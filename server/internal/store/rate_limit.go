package store

import (
	"context"
	"time"
)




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




func (s *Store) RateLimitReached(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	if limit <= 0 || window <= 0 {
		return true, nil
	}
	windowStart := time.Now().UTC().Truncate(window)
	var count int
	err := s.pool.QueryRow(ctx,
		`SELECT count FROM rate_limits WHERE bucket_key = $1 AND window_start = $2`,
		key, windowStart).Scan(&count)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return false, nil
		}
		return false, err
	}
	return count >= limit, nil
}
