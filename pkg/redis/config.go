// Package redis builds the go-redis client every Zarv service uses, so the dial
// settings (TLS with the Memorystore CA, AUTH, short timeouts, a sized pool) live in one
// place, and gives it a cache.Cache face for the common "cache a JSON answer" case.
//
// New returns the go-redis *Client itself: a service keeps using scripts, pub/sub and
// pipelines on it directly. Whether Redis being down is fatal is the caller's call: New
// returns an error, and a service that must run without it logs and carries on.
package redis

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Defaults for a request-path cache: fail fast rather than queue behind a slow Redis.
const (
	DefaultDialTimeout  = time.Second
	DefaultReadTimeout  = 500 * time.Millisecond
	DefaultWriteTimeout = 500 * time.Millisecond
	DefaultPoolSize     = 20
	DefaultMinIdleConns = 2
	// One retry covers the usual failure, an idle connection the network dropped;
	// go-redis's own default of three would stall a request path for seconds when Redis is down.
	DefaultMaxRetries = 1
	// Idle connections are closed after 5 minutes and recycled after an hour, as every
	// Zarv Postgres pool does: a firewall or conntrack entry that expired first would
	// otherwise fail the next command on that connection.
	DefaultConnMaxIdleTime = 5 * time.Minute
	DefaultConnMaxLifetime = time.Hour
)

// Config describes one Redis endpoint. The zero value of every tuning field means the
// default above.
type Config struct {
	// URL is a redis:// or rediss:// address (the scheme picks TLS). When set it wins
	// over Host, Port, Password, DB and TLS.
	URL string
	// Host and Port are the endpoint, as the services' REDIS_HOST/REDIS_PORT: Memorystore
	// with TLS is port 6378, plain is 6379 (the default when Port is empty).
	Host string
	Port string
	// Password is the AUTH string; empty skips AUTH (local Redis only).
	Password string
	// DB is the logical database (0 on Memorystore).
	DB int
	// TLS dials over TLS. A non-empty CA turns it on by itself.
	TLS bool
	// CA is a PEM bundle the server certificate is verified against; a literal "\n"
	// (the .env form of a multi-line secret) is read as a newline.
	CA string
	// InsecureSkipVerify turns certificate verification off. Only an explicit opt-in
	// (REDIS_TLS_REJECT_UNAUTHORIZED=false): a missing or misspelled setting stays secure.
	InsecureSkipVerify bool

	// PoolSize is the connection ceiling per pod (default 20). A service with many concurrent
	// commands raises it: a service handling thousands of messages in flight needs about 100, because a pool
	// that is too small queues every command behind PoolTimeout. MaxActiveConns caps the total
	// including bursts (0 = no cap).
	PoolSize       int
	MinIdleConns   int
	MaxActiveConns int
	// MaxRetries is the retries per command: 0 means the default (1), -1 turns them off.
	MaxRetries      int
	DialTimeout     time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	PoolTimeout     time.Duration
	ConnMaxIdleTime time.Duration
	ConnMaxLifetime time.Duration
}

// Enabled reports whether the config names an endpoint: a service with no REDIS_HOST
// and no REDIS_URL runs without Redis.
func (c Config) Enabled() bool { return c.URL != "" || c.Host != "" }

// FromEnv reads REDIS_URL, REDIS_HOST, REDIS_PORT, REDIS_PASSWORD, REDIS_DB, REDIS_TLS
// (true/false), REDIS_TLS_CA and REDIS_TLS_REJECT_UNAUTHORIZED (false opts out of
// verification). Tuning fields stay at their defaults for the caller to set.
func FromEnv() Config {
	c := Config{
		URL:      os.Getenv("REDIS_URL"),
		Host:     os.Getenv("REDIS_HOST"),
		Port:     os.Getenv("REDIS_PORT"),
		Password: os.Getenv("REDIS_PASSWORD"),
		CA:       os.Getenv("REDIS_TLS_CA"),
	}
	c.DB, _ = strconv.Atoi(os.Getenv("REDIS_DB"))
	// Fail closed: a REDIS_TLS that is set but unreadable ("yes", a typo) means TLS, never plaintext.
	if v := strings.TrimSpace(os.Getenv("REDIS_TLS")); v != "" {
		b, err := strconv.ParseBool(v)
		c.TLS = err != nil || b
	}
	if v, err := strconv.ParseBool(os.Getenv("REDIS_TLS_REJECT_UNAUTHORIZED")); err == nil && !v {
		c.InsecureSkipVerify = true
	}
	return c
}

// Options turns the config into go-redis options. The error never carries the URL or the
// password: a dial error that did would put both into the log.
func (c Config) Options() (*goredis.Options, error) {
	var o *goredis.Options
	if c.URL != "" {
		parsed, err := goredis.ParseURL(c.URL)
		if err != nil {
			return nil, errors.New("redis: invalid REDIS_URL")
		}
		o = parsed
	} else {
		if c.Host == "" {
			return nil, errors.New("redis: no host")
		}
		port := c.Port
		if port == "" {
			port = "6379"
		}
		o = &goredis.Options{Addr: net.JoinHostPort(c.Host, port), Password: c.Password, DB: c.DB}
	}

	o.DialTimeout = orDuration(c.DialTimeout, DefaultDialTimeout)
	o.ReadTimeout = orDuration(c.ReadTimeout, DefaultReadTimeout)
	o.WriteTimeout = orDuration(c.WriteTimeout, DefaultWriteTimeout)
	o.PoolSize = orInt(c.PoolSize, DefaultPoolSize)
	o.MinIdleConns = orInt(c.MinIdleConns, DefaultMinIdleConns)
	o.MaxActiveConns = c.MaxActiveConns
	o.MaxRetries = orInt(c.MaxRetries, DefaultMaxRetries) // go-redis reads -1 as "off"
	if c.MaxRetries < 0 {
		o.MaxRetries = -1
	}
	o.ConnMaxIdleTime = orDuration(c.ConnMaxIdleTime, DefaultConnMaxIdleTime)
	o.ConnMaxLifetime = orDuration(c.ConnMaxLifetime, DefaultConnMaxLifetime)
	// The caller's context deadline bounds the socket too: go-redis ignores it otherwise.
	o.ContextTimeoutEnabled = true
	if c.PoolTimeout > 0 {
		o.PoolTimeout = c.PoolTimeout
	}

	if c.TLS || c.CA != "" || o.TLSConfig != nil {
		host, _, err := net.SplitHostPort(o.Addr)
		if err != nil {
			return nil, errors.New("redis: invalid address")
		}
		cfg := o.TLSConfig
		if cfg == nil {
			cfg = &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
		}
		if c.CA != "" {
			pool := x509.NewCertPool()
			if !pool.AppendCertsFromPEM([]byte(strings.ReplaceAll(c.CA, `\n`, "\n"))) {
				// Never fall back to the system roots or to plaintext on a bad PEM.
				return nil, errors.New("redis: REDIS_TLS_CA is not a valid PEM")
			}
			cfg.RootCAs = pool
		}
		if c.InsecureSkipVerify {
			cfg.InsecureSkipVerify = true //nolint:gosec // explicit REDIS_TLS_REJECT_UNAUTHORIZED=false opt-out
		}
		o.TLSConfig = cfg
	}
	return o, nil
}

func orDuration(v, def time.Duration) time.Duration {
	if v > 0 {
		return v
	}
	return def
}

func orInt(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}
