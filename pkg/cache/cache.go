// Package cache is the small key/value contract shared by the Redis and Memcached
// clients, plus an in-memory implementation for tests and single-pod fallbacks.
//
// A cache here is never a source of truth: values are JSON, every entry has a TTL, and
// a caller must work when the cache is empty or down. Wrap a real client with
// BestEffort when an outage should read as a miss instead of an error.
package cache

import (
	"context"
	"time"
)

// Cache stores JSON-encodable values under string keys.
type Cache interface {
	// Get decodes the value at key into out and reports whether it was there.
	Get(ctx context.Context, key string, out any) (bool, error)
	// Set stores value for ttl; a ttl of 0 or less stores it with no expiry.
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	// Add stores value only when key is absent and reports whether it did: a lock.
	Add(ctx context.Context, key string, value any, ttl time.Duration) (bool, error)
	// Delete removes key; a missing key is not an error.
	Delete(ctx context.Context, key string) error
}
