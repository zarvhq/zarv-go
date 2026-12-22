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
//
// An outage that only shows as misses is invisible: pass WithOnError to count the failures
// in the service's own metric and alert on it.
func BestEffort(c Cache, log *slog.Logger, opts ...BestEffortOption) Cache {
	if log == nil {
		log = slog.Default()
	}
	b := bestEffort{c: c, log: log}
	for _, o := range opts {
		o(&b)
	}
	return b
}

// BestEffortOption configures BestEffort.
type BestEffortOption func(*bestEffort)

// WithOnError calls fn for every error BestEffort swallows; op is "get", "set", "add" or "delete".
func WithOnError(fn func(op string, err error)) BestEffortOption {
	return func(b *bestEffort) { b.onError = fn }
}

type bestEffort struct {
	c       Cache
	log     *slog.Logger
	onError func(op string, err error)
}

func (b bestEffort) failed(op string, err error) {
	b.log.Warn("cache."+op+".failed", "err", err)
	if b.onError != nil {
		b.onError(op, err)
	}
}

// Get implements cache.Cache.
func (b bestEffort) Get(ctx context.Context, key string, out any) (bool, error) {
	ok, err := b.c.Get(ctx, key, out)
	if err != nil {
		b.failed("get", err)
		return false, nil
	}
	return ok, nil
}

// Set implements cache.Cache.
func (b bestEffort) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	if err := b.c.Set(ctx, key, value, ttl); err != nil {
		b.failed("set", err)
	}
	return nil
}

// Add implements cache.Cache.
func (b bestEffort) Add(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
	ok, err := b.c.Add(ctx, key, value, ttl)
	if err != nil {
		b.failed("add", err)
		return false, nil
	}
	return ok, nil
}

// Delete implements cache.Cache.
func (b bestEffort) Delete(ctx context.Context, key string) error {
	if err := b.c.Delete(ctx, key); err != nil {
		b.failed("delete", err)
	}
	return nil
}
