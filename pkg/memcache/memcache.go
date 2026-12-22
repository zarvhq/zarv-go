// Package memcache is the Memcached client of Zarv services: a cache.Cache over
// gomemcache that prefixes every key (the instance is shared), keeps keys inside
// Memcached's rules and converts TTLs the way Memcached reads them.
package memcache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"os"
	"strings"
	"time"

	gomemcache "github.com/bradfitz/gomemcache/memcache"

	"github.com/zarvhq/zarv-go/pkg/cache"
)

const (
	// Memcached reads an expiry above 30 days as a unix timestamp, not a duration.
	maxRelativeTTL = 30 * 24 * time.Hour
	// A key is at most 250 bytes with no whitespace or control characters.
	maxKeyLen = 250
	// hashedMarker starts the name of every key that was hashed.
	hashedMarker = "sha256:"
)

// Config describes a Memcached pool.
type Config struct {
	// Addrs are host:port entries; the client spreads keys across them.
	Addrs []string
	// Prefix namespaces every key ("payments:"): the instance is shared across services.
	Prefix string
	// Timeout is the socket timeout (default 200ms: a cache that is slow is a miss).
	Timeout time.Duration
	// MaxIdleConns per address (default 5).
	MaxIdleConns int
}

// Enabled reports whether the config names a server.
func (c Config) Enabled() bool { return len(c.Addrs) > 0 }

// FromEnv reads MEMCACHED_ADDRS (comma-separated host:port); the caller sets Prefix.
func FromEnv() Config {
	var addrs []string
	for _, a := range strings.Split(os.Getenv("MEMCACHED_ADDRS"), ",") {
		if a = strings.TrimSpace(a); a != "" {
			addrs = append(addrs, a)
		}
	}
	return Config{Addrs: addrs}
}

// Client is a cache.Cache over Memcached.
type Client struct {
	mc     *gomemcache.Client
	prefix string
}

var _ cache.Cache = (*Client)(nil)

// New builds the client. Memcached connects on first use, so New cannot fail on an
// unreachable server: use Ping to check.
func New(cfg Config) (*Client, error) {
	if !cfg.Enabled() {
		return nil, errors.New("memcache: no addresses")
	}
	mc := gomemcache.New(cfg.Addrs...)
	mc.Timeout = cfg.Timeout
	if mc.Timeout <= 0 {
		mc.Timeout = 200 * time.Millisecond
	}
	mc.MaxIdleConns = cfg.MaxIdleConns
	if mc.MaxIdleConns <= 0 {
		mc.MaxIdleConns = 5
	}
	return &Client{mc: mc, prefix: cfg.Prefix}, nil
}

// Ping reports whether every server answers.
func (c *Client) Ping(_ context.Context) error { return c.mc.Ping() }

// key keeps the name inside Memcached's rules: a name with whitespace or control bytes, or
// one that would pass 250 bytes, is replaced by its SHA-256, so two long keys never collide.
//
// A hashed key carries the hashedMarker, and a caller's key that starts with the marker is
// hashed too, so a verbatim key can never equal another key's hash.
func (c *Client) key(k string) string {
	full := c.prefix + k
	if !strings.HasPrefix(k, hashedMarker) && len(full) <= maxKeyLen &&
		!strings.ContainsFunc(full, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return full
	}
	sum := sha256.Sum256([]byte(full))
	return c.prefix + hashedMarker + hex.EncodeToString(sum[:])
}

// expiry converts a TTL to Memcached's expiry: 0 never expires; up to 30 days it is
// seconds from now; past that it is an absolute unix time.
func expiry(ttl time.Duration, now time.Time) int32 {
	switch {
	case ttl <= 0:
		return 0
	case ttl <= maxRelativeTTL:
		return int32(max(ttl/time.Second, 1))
	default:
		// gomemcache carries the expiry as an int32: a unix time past 2038 is capped.
		return int32(min(now.Add(ttl).Unix(), math.MaxInt32)) //nolint:gosec // capped on the line above
	}
}

// Get implements cache.Cache.
func (c *Client) Get(_ context.Context, key string, out any) (bool, error) {
	item, err := c.mc.Get(c.key(key))
	if errors.Is(err, gomemcache.ErrCacheMiss) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(item.Value, out)
}

// Set implements cache.Cache.
func (c *Client) Set(_ context.Context, key string, value any, ttl time.Duration) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.mc.Set(&gomemcache.Item{Key: c.key(key), Value: b, Expiration: expiry(ttl, time.Now())})
}

// Add implements cache.Cache.
func (c *Client) Add(_ context.Context, key string, value any, ttl time.Duration) (bool, error) {
	b, err := json.Marshal(value)
	if err != nil {
		return false, err
	}
	err = c.mc.Add(&gomemcache.Item{Key: c.key(key), Value: b, Expiration: expiry(ttl, time.Now())})
	if errors.Is(err, gomemcache.ErrNotStored) {
		return false, nil
	}
	return err == nil, err
}

// Delete implements cache.Cache.
func (c *Client) Delete(_ context.Context, key string) error {
	if err := c.mc.Delete(c.key(key)); err != nil && !errors.Is(err, gomemcache.ErrCacheMiss) {
		return err
	}
	return nil
}
