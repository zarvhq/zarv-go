package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/zarvhq/zarv-go/pkg/cache"
)

// PingTimeout bounds the PING New runs to confirm the endpoint answers.
const PingTimeout = 2 * time.Second

// New builds the client and confirms it with a PING. On failure it closes the client and
// returns the error; the caller decides whether that is fatal.
func New(cfg Config) (*goredis.Client, error) {
	o, err := cfg.Options()
	if err != nil {
		return nil, err
	}
	rdb := goredis.NewClient(o)
	ctx, cancel := context.WithTimeout(context.Background(), PingTimeout)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("redis: ping %s: %w", o.Addr, err)
	}
	return rdb, nil
}

// NewCache returns a cache.Cache over rdb. Every key is stored under prefix: a Memorystore
// instance is shared by many services, so a prefix per service ("billing:") keeps them apart.
func NewCache(rdb *goredis.Client, prefix string) cache.Cache {
	return &redisCache{rdb: rdb, prefix: prefix}
}

type redisCache struct {
	rdb    *goredis.Client
	prefix string
}

// Get implements cache.Cache.
func (c *redisCache) Get(ctx context.Context, key string, out any) (bool, error) {
	b, err := c.rdb.Get(ctx, c.prefix+key).Bytes()
	if errors.Is(err, goredis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(b, out)
}

// Set implements cache.Cache.
func (c *redisCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, c.prefix+key, b, max(ttl, 0)).Err()
}

// Add implements cache.Cache.
func (c *redisCache) Add(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
	b, err := json.Marshal(value)
	if err != nil {
		return false, err
	}
	return c.rdb.SetNX(ctx, c.prefix+key, b, max(ttl, 0)).Result()
}

// Delete implements cache.Cache.
func (c *redisCache) Delete(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, c.prefix+key).Err()
}
