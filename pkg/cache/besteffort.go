package cache

import (
	"context"
	"log/slog"
	"time"
)

// BestEffort makes c fail open: an error from c is logged and answered as a miss (Get),
// a skipped write (Set, Delete) or "not stored" (Add), never returned. Use it for a
// cache whose outage must not stop the request; keep the raw Cache where an error
// matters, such as a purchase lock.
func BestEffort(c Cache, log *slog.Logger) Cache {
	if log == nil {
		log = slog.Default()
	}
	return bestEffort{c: c, log: log}
}

type bestEffort struct {
	c   Cache
	log *slog.Logger
}

// Get implements cache.Cache.
func (b bestEffort) Get(ctx context.Context, key string, out any) (bool, error) {
	ok, err := b.c.Get(ctx, key, out)
	if err != nil {
		b.log.Warn("cache.get.failed", "err", err)
		return false, nil
	}
	return ok, nil
}

// Set implements cache.Cache.
func (b bestEffort) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	if err := b.c.Set(ctx, key, value, ttl); err != nil {
		b.log.Warn("cache.set.failed", "err", err)
	}
	return nil
}

// Add implements cache.Cache.
func (b bestEffort) Add(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
	ok, err := b.c.Add(ctx, key, value, ttl)
	if err != nil {
		b.log.Warn("cache.add.failed", "err", err)
		return false, nil
	}
	return ok, nil
}

// Delete implements cache.Cache.
func (b bestEffort) Delete(ctx context.Context, key string) error {
	if err := b.c.Delete(ctx, key); err != nil {
		b.log.Warn("cache.delete.failed", "err", err)
	}
	return nil
}
