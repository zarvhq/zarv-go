package redis_test

import (
	"context"
	"testing"
	"time"

	"github.com/zarvhq/zarv-go/pkg/redis"
	"github.com/zarvhq/zarv-go/pkg/redis/redistest"
)

func TestLock(t *testing.T) {
	ctx := context.Background()
	rdb, mr := redistest.New(t)

	release, ok, err := redis.Lock(ctx, rdb, "lock:a", time.Minute)
	if !ok || err != nil {
		t.Fatalf("first holder: %v %v", ok, err)
	}
	if _, ok, _ := redis.Lock(ctx, rdb, "lock:a", time.Minute); ok {
		t.Fatal("a held lock must refuse a second holder")
	}
	release()
	release() // safe twice
	if mr.Exists("lock:a") {
		t.Fatal("release must free the lock")
	}
	if _, ok, _ := redis.Lock(ctx, rdb, "lock:a", time.Minute); !ok {
		t.Fatal("a released lock must be takeable")
	}
}

func TestReleaseNeverFreesAnotherHoldersLock(t *testing.T) {
	ctx := context.Background()
	rdb, mr := redistest.New(t)

	first, _, _ := redis.Lock(ctx, rdb, "lock:b", time.Minute)
	mr.FastForward(2 * time.Minute) // the first holder's lock expires
	_, ok, _ := redis.Lock(ctx, rdb, "lock:b", time.Minute)
	if !ok {
		t.Fatal("the second holder must get the lock after expiry")
	}
	first() // late release by the first holder
	if !mr.Exists("lock:b") {
		t.Fatal("a late release must not free the second holder's lock")
	}
}

func TestReleaseWorksAfterTheWorkContextIsCanceled(t *testing.T) {
	rdb, mr := redistest.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	release, ok, _ := redis.Lock(ctx, rdb, "lock:c", time.Minute)
	if !ok {
		t.Fatal("lock")
	}
	cancel()
	release()
	if mr.Exists("lock:c") {
		t.Fatal("the lock must go even when the work's context is done")
	}
}

func TestLockNeedsATTL(t *testing.T) {
	rdb, _ := redistest.New(t)
	if _, ok, err := redis.Lock(context.Background(), rdb, "lock:d", 0); ok || err == nil {
		t.Fatal("a lock with no ttl must be refused")
	}
}
