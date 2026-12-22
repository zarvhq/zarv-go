// Package redistest gives a test an in-memory Redis (miniredis) and a client already
// pointed at it, closed when the test ends.
package redistest

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"

	"github.com/zarvhq/zarv-go/pkg/redis"
)

// New starts a miniredis and returns it with a client built the way production builds it.
func New(t testing.TB) (*goredis.Client, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb, err := redis.New(redis.Config{URL: "redis://" + mr.Addr()})
	if err != nil {
		t.Fatalf("redistest: %v", err)
	}
	t.Cleanup(func() { _ = rdb.Close() })
	return rdb, mr
}
