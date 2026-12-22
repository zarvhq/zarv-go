package redis_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/zarvhq/zarv-go/pkg/redis"
	"github.com/zarvhq/zarv-go/pkg/redis/redistest"
)

func TestBucketKeysAreOldestFirstAndEndAtNow(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 7, 30, 0, time.UTC)
	keys := redis.BucketKeys(now, 3, time.Minute, func(b time.Time) string { return b.Format("1504") })
	if fmt.Sprint(keys) != "[1005 1006 1007]" {
		t.Fatal(keys)
	}
}

func TestCountersOverAWindow(t *testing.T) {
	ctx := context.Background()
	rdb, mr := redistest.New(t)
	now := time.Date(2026, 12, 22, 10, 7, 0, 0, time.UTC)
	key := func(b time.Time) string { return "hits:" + b.Format("1504") }
	keys := redis.BucketKeys(now, 3, time.Minute, key)

	cur := keys[2]
	for i := 0; i < 2; i++ {
		if err := redis.IncrBuckets(ctx, rdb, 45*time.Minute, cur); err != nil {
			t.Fatal(err)
		}
	}
	got, err := redis.CountBuckets(ctx, rdb, keys...)
	if err != nil || fmt.Sprint(got) != "[0 0 2]" {
		t.Fatalf("%v %v", got, err)
	}
	if ttl := mr.TTL(cur); ttl != 45*time.Minute {
		t.Fatalf("ttl %v", ttl)
	}
}

func TestUniqueMembers(t *testing.T) {
	ctx := context.Background()
	rdb, mr := redistest.New(t)

	_ = redis.AddUnique(ctx, rdb, "dev-1", time.Hour, "u:a")
	_ = redis.AddUnique(ctx, rdb, "dev-2", time.Hour, "u:a")
	_ = redis.AddUnique(ctx, rdb, "dev-1", time.Hour, "u:a") // the same member counts once
	n, err := redis.CountUnique(ctx, rdb, "u:a")
	if err != nil || n != 2 {
		t.Fatalf("%d %v", n, err)
	}
	if ttl := mr.TTL("u:a"); ttl != time.Hour {
		t.Fatalf("ttl %v", ttl)
	}
	// shortcut: the union over several keys is Redis's PFCOUNT; miniredis sums them, so it is not asserted here.
}

func TestAllowCountsPerWindow(t *testing.T) {
	ctx := context.Background()
	rdb, _ := redistest.New(t)
	now := time.Date(2026, 12, 22, 10, 7, 30, 0, time.UTC)

	for i := 0; i < 2; i++ {
		if ok, wait, err := redis.Allow(ctx, rdb, "limit:ip", 2, time.Hour, now); !ok || wait != 0 || err != nil {
			t.Fatalf("hit %d: %v %v %v", i, ok, wait, err)
		}
	}
	ok, wait, err := redis.Allow(ctx, rdb, "limit:ip", 2, time.Hour, now)
	if ok || err != nil || wait != 52*time.Minute+30*time.Second {
		t.Fatalf("over the limit: %v %v %v", ok, wait, err)
	}
	// The next window starts from zero.
	if ok, _, _ := redis.Allow(ctx, rdb, "limit:ip", 2, time.Hour, now.Add(time.Hour)); !ok {
		t.Fatal("a new window must start from zero")
	}
	// A different window length on the same key is a different counter.
	if ok, _, _ := redis.Allow(ctx, rdb, "limit:ip", 2, 24*time.Hour, now); !ok {
		t.Fatal("an hourly and a daily rule must not share a count")
	}
}

func TestAllowReportsAnErrorInsteadOfDeciding(t *testing.T) {
	rdb, mr := redistest.New(t)
	mr.Close()
	if _, _, err := redis.Allow(context.Background(), rdb, "limit:x", 1, time.Hour, time.Now()); err == nil {
		t.Fatal("a dead Redis must surface as an error: the caller picks open or closed")
	}
}
