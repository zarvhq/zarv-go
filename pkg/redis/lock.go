package redis

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// releaseTimeout bounds the release, which runs on its own context: the lock must go even when
// the work's context was canceled or timed out.
const releaseTimeout = 2 * time.Second

// unlockScript deletes the key only while it still holds this holder's token: a lock that
// expired and was taken by another holder is never released by the first one.
var unlockScript = goredis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0`)

// Lock takes key for ttl. ok is false when another holder has it; err is a Redis failure, in
// which case the caller decides whether to go on without the lock. release frees the lock and
// is safe to call more than once; it is never nil.
//
// ttl is required: a lock with no expiry outlives a crashed holder for good.
func Lock(ctx context.Context, rdb *goredis.Client, key string, ttl time.Duration) (release func(), ok bool, err error) {
	noop := func() {}
	if ttl <= 0 {
		return noop, false, errors.New("redis: a lock needs a ttl")
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return noop, false, err
	}
	token := hex.EncodeToString(raw[:])
	got, err := rdb.SetNX(ctx, key, token, ttl).Result()
	if err != nil || !got {
		return noop, false, err
	}
	return func() {
		rctx, cancel := context.WithTimeout(context.Background(), releaseTimeout)
		defer cancel()
		_ = unlockScript.Run(rctx, rdb, []string{key}, token).Err()
	}, true, nil
}
