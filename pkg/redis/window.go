package redis

import (
	"context"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// The helpers below are the time-window primitives behind counters and charts: a counter or a
// set of unique members per minute or per hour, read back over a trailing window. The caller
// names the keys (see cache.Keys) and decides what an error means: a pageview counter swallows
// it, a limiter picks open or closed.

// BucketKeys names the n buckets of size step that end at now, oldest first, with key(t) naming
// the bucket that starts at t (UTC).
func BucketKeys(now time.Time, n int, step time.Duration, key func(bucket time.Time) string) []string {
	base := now.UTC().Truncate(step)
	keys := make([]string, n)
	for i := range keys {
		keys[i] = key(base.Add(-time.Duration(n-1-i) * step))
	}
	return keys
}

// IncrBuckets adds one to each key and (re)arms its expiry in one round trip.
func IncrBuckets(ctx context.Context, rdb *goredis.Client, ttl time.Duration, keys ...string) error {
	pipe := rdb.Pipeline()
	for _, k := range keys {
		pipe.Incr(ctx, k)
		pipe.Expire(ctx, k, ttl)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// CountBuckets reads the counters in one round trip; a bucket that does not exist counts 0.
func CountBuckets(ctx context.Context, rdb *goredis.Client, keys ...string) ([]int64, error) {
	vals, err := rdb.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	out := make([]int64, len(vals))
	for i, v := range vals {
		if s, ok := v.(string); ok {
			out[i], _ = strconv.ParseInt(s, 10, 64)
		}
	}
	return out, nil
}

// AddUnique records member in the HyperLogLog at each key and (re)arms its expiry.
func AddUnique(ctx context.Context, rdb *goredis.Client, member string, ttl time.Duration, keys ...string) error {
	pipe := rdb.Pipeline()
	for _, k := range keys {
		pipe.PFAdd(ctx, k, member)
		pipe.Expire(ctx, k, ttl)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// CountUnique is the approximate number of distinct members across the HyperLogLogs at keys.
func CountUnique(ctx context.Context, rdb *goredis.Client, keys ...string) (int64, error) {
	return rdb.PFCount(ctx, keys...).Result()
}

// Allow counts one hit against a fixed window and reports whether it is within max; wait is the
// time until the window ends (0 when allowed). The window length is part of the counter's key, so
// an hourly and a daily rule on one key never share a count. On an error it returns
// (false, 0, err): the caller decides whether a limiter that cannot count lets the hit through.
func Allow(ctx context.Context, rdb *goredis.Client, key string, max int, window time.Duration, now time.Time) (allowed bool, wait time.Duration, err error) {
	start := now.Truncate(window)
	k := key + ":" + strconv.FormatInt(int64(window/time.Second), 10) + ":" + strconv.FormatInt(start.Unix(), 10)
	pipe := rdb.Pipeline()
	incr := pipe.Incr(ctx, k)
	pipe.Expire(ctx, k, window+time.Minute)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, 0, err
	}
	if incr.Val() > int64(max) {
		return false, start.Add(window).Sub(now), nil
	}
	return true, 0, nil
}
