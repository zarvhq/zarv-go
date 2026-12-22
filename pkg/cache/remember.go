package cache

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"golang.org/x/sync/singleflight"
)

// Group is a cache-aside helper over a Cache: Remember reads the cache, and on a miss runs
// the loader once however many callers ask for the same key at the same time.
type Group struct {
	c      Cache
	flight singleflight.Group
	jitter float64
}

// NewGroup wraps c. Wrap c with BestEffort first when a cache outage must not fail callers.
// Every stored TTL is spread by +-10%, so entries written together do not all expire together.
func NewGroup(c Cache) *Group { return &Group{c: c, jitter: 0.1} }

// Remember returns the value at key, running load on a miss. load answers the value and how
// long to keep it: 0 or less keeps nothing, so a loader can keep a hit for a day and a
// "not found" for two minutes, or skip caching an answer it does not trust. An error from
// load is returned and never stored.
//
// A key must always be asked with the same T. Concurrent callers of one key share one load, and
// so its context: the first caller's cancellation reaches the others.
func Remember[T any](ctx context.Context, g *Group, key string, load func(ctx context.Context) (T, time.Duration, error)) (T, error) {
	if v, ok, err := Get[T](ctx, g.c, key); err == nil && ok {
		return v, nil
	}
	r, err, _ := g.flight.Do(key, func() (any, error) {
		// A load that finished while this one waited its turn already filled the cache.
		if v, ok, err := Get[T](ctx, g.c, key); err == nil && ok {
			return v, nil
		}
		v, ttl, err := load(ctx)
		if err != nil {
			return nil, err
		}
		if ttl > 0 {
			_ = g.c.Set(ctx, key, v, spread(ttl, g.jitter))
		}
		return v, nil
	})
	var zero T
	if err != nil {
		return zero, err
	}
	v, ok := r.(T)
	if !ok {
		return zero, fmt.Errorf("cache: key %q was asked with two different types", key)
	}
	return v, nil
}

// spread returns ttl moved by up to +-fraction of itself.
func spread(ttl time.Duration, fraction float64) time.Duration {
	if fraction <= 0 {
		return ttl
	}
	d := time.Duration(float64(ttl) * fraction * (2*rand.Float64() - 1)) //nolint:gosec // jitter, not security
	return max(ttl+d, time.Second)
}
