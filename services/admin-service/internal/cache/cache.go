package cache

import (
	"context"
	"time"
)

// Cache is a generic key-value cache interface used by dashboard service.
// Implementations: RedisCache (prod), NoopCache (fallback when Redis unavailable).
type Cache interface {
	// Get retrieves the cached value into dest (JSON-decoded).
	// Returns (true, nil) on hit, (false, nil) on miss.
	Get(ctx context.Context, key string, dest any) (bool, error)

	// Set stores val (JSON-encoded) under key with the given TTL.
	Set(ctx context.Context, key string, val any, ttl time.Duration) error

	// Delete removes the key.
	Delete(ctx context.Context, key string) error

	// DeleteByPrefix removes all keys matching the given glob pattern using
	// an iterative SCAN+DEL strategy. For NoopCache this is a no-op.
	DeleteByPrefix(ctx context.Context, pattern string) error
}
