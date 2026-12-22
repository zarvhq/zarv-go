package redis

import (
	"context"
	"crypto/tls"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

type item struct{ N int }

func TestOptionsFromHostAndPort(t *testing.T) {
	o, err := Config{Host: "10.0.0.1", Port: "6378", Password: "pw", DB: 2}.Options()
	if err != nil {
		t.Fatal(err)
	}
	if o.Addr != "10.0.0.1:6378" || o.Password != "pw" || o.DB != 2 || o.TLSConfig != nil {
		t.Fatalf("%+v", o)
	}
	if o.DialTimeout != DefaultDialTimeout || o.PoolSize != DefaultPoolSize || o.MinIdleConns != DefaultMinIdleConns {
		t.Fatalf("defaults not applied: %+v", o)
	}
}

func TestOptionsResilienceDefaults(t *testing.T) {
	o, _ := Config{Host: "h"}.Options()
	if o.MaxRetries != 1 || !o.ContextTimeoutEnabled || o.ConnMaxIdleTime != 5*time.Minute || o.ConnMaxLifetime != time.Hour {
		t.Fatalf("resilience defaults not applied: %+v", o)
	}
	o, _ = Config{Host: "h", MaxRetries: -1, MaxActiveConns: 50}.Options()
	if o.MaxRetries != -1 || o.MaxActiveConns != 50 {
		t.Fatalf("retries must be switchable off: %+v", o)
	}
	o, _ = Config{Host: "h"}.Options()
	if o.Addr != "h:6379" {
		t.Fatalf("default port: %s", o.Addr)
	}
}

func TestOptionsTuningWins(t *testing.T) {
	o, _ := Config{Host: "h", PoolSize: 100, MinIdleConns: 10, PoolTimeout: 4 * time.Second}.Options()
	if o.PoolSize != 100 || o.MinIdleConns != 10 || o.PoolTimeout != 4*time.Second {
		t.Fatalf("%+v", o)
	}
}

func TestOptionsURL(t *testing.T) {
	o, err := Config{URL: "rediss://:secret@cache.example:6378/1"}.Options()
	if err != nil {
		t.Fatal(err)
	}
	if o.Addr != "cache.example:6378" || o.DB != 1 || o.TLSConfig == nil || o.DialTimeout != DefaultDialTimeout {
		t.Fatalf("%+v", o)
	}
}

func TestOptionsErrorsNeverCarrySecrets(t *testing.T) {
	_, err := Config{URL: "redis://:hunter2@host:notaport"}.Options()
	if err == nil {
		t.Fatal("a bad URL must fail")
	}
	if strings.Contains(err.Error(), "hunter2") {
		t.Fatalf("error leaks the password: %v", err)
	}
	if _, err := (Config{}).Options(); err == nil {
		t.Fatal("no host must fail")
	}
}

// A real CA, so the PEM parses.
const testCA = `-----BEGIN CERTIFICATE-----
MIIBhTCCASugAwIBAgIQIRi6zePL6mKjOipn+dNuaTAKBggqhkjOPQQDAjASMRAw
DgYDVQQKEwdBY21lIENvMB4XDTE3MTAyMDE5NDMwNloXDTE4MTAyMDE5NDMwNlow
EjEQMA4GA1UEChMHQWNtZSBDbzBZMBMGByqGSM49AgEGCCqGSM49AwEHA0IABD0d
7VNhbWvZLWPuj/RtHFjvtJBEwOkhbN/BnnE8rnZR8+sbwnc/KhCk3FhnpHZnQz7B
5aETbbIgmuvewdjvSBSjYzBhMA4GA1UdDwEB/wQEAwICpDATBgNVHSUEDDAKBggr
BgEFBQcDATAPBgNVHRMBAf8EBTADAQH/MCkGA1UdEQQiMCCCDmxvY2FsaG9zdDo1
NDUzgg4xMjcuMC4wLjE6NTQ1MzAKBggqhkjOPQQDAgNIADBFAiEA2zpJEPQyz6/l
Wf86aX6PepsntZv2GYlA5UpabfT2EZICICpJ5h/iI+i341gBmLiAFQOyTDT+/wQc
6MF9+Yw1Yy0t
-----END CERTIFICATE-----`

func TestOptionsTLSWithCA(t *testing.T) {
	// The .env form carries the PEM on one line with literal \n.
	envForm := strings.ReplaceAll(testCA, "\n", `\n`)
	for _, ca := range []string{testCA, envForm} {
		o, err := Config{Host: "10.0.0.1", Port: "6378", CA: ca}.Options()
		if err != nil {
			t.Fatal(err)
		}
		if o.TLSConfig == nil || o.TLSConfig.RootCAs == nil || o.TLSConfig.ServerName != "10.0.0.1" ||
			o.TLSConfig.MinVersion != tls.VersionTLS12 || o.TLSConfig.InsecureSkipVerify {
			t.Fatalf("%+v", o.TLSConfig)
		}
	}
}

func TestOptionsRefusesABadCAInsteadOfDowngrading(t *testing.T) {
	if _, err := (Config{Host: "h", CA: "not a pem"}).Options(); err == nil {
		t.Fatal("a bad CA must fail, never fall back to plaintext or system roots")
	}
}

func TestInsecureSkipVerifyIsOptIn(t *testing.T) {
	o, _ := Config{Host: "h", TLS: true}.Options()
	if o.TLSConfig == nil || o.TLSConfig.InsecureSkipVerify {
		t.Fatal("TLS must verify by default")
	}
	o, _ = Config{Host: "h", TLS: true, InsecureSkipVerify: true}.Options()
	if !o.TLSConfig.InsecureSkipVerify {
		t.Fatal("the opt-out must apply")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("REDIS_HOST", "10.1.1.1")
	t.Setenv("REDIS_PORT", "6378")
	t.Setenv("REDIS_PASSWORD", "pw")
	t.Setenv("REDIS_DB", "3")
	t.Setenv("REDIS_TLS", "true")
	t.Setenv("REDIS_TLS_REJECT_UNAUTHORIZED", "false")
	c := FromEnv()
	if !c.Enabled() || c.Host != "10.1.1.1" || c.Port != "6378" || c.Password != "pw" || c.DB != 3 || !c.TLS || !c.InsecureSkipVerify {
		t.Fatalf("%+v", c)
	}
	t.Setenv("REDIS_TLS_REJECT_UNAUTHORIZED", "oops")
	if FromEnv().InsecureSkipVerify {
		t.Fatal("a value that is not false must not disable verification")
	}
	t.Setenv("REDIS_TLS", "yes") // unreadable: fail closed, TLS on
	if !FromEnv().TLS {
		t.Fatal("an unreadable REDIS_TLS must not downgrade to plaintext")
	}
	t.Setenv("REDIS_TLS", "false")
	if FromEnv().TLS {
		t.Fatal("an explicit false stays false")
	}
	t.Setenv("REDIS_HOST", "")
	if FromEnv().Enabled() {
		t.Fatal("no host and no URL means disabled")
	}
}

func TestNewPingsAndCacheRoundTrips(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb, err := New(Config{URL: "redis://" + mr.Addr()})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rdb.Close() }()

	ctx := context.Background()
	c := NewCache(rdb, "svc:")
	var got item
	if ok, err := c.Get(ctx, "k", &got); ok || err != nil {
		t.Fatalf("miss: ok=%v err=%v", ok, err)
	}
	if err := c.Set(ctx, "k", item{7}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if ok, _ := c.Get(ctx, "k", &got); !ok || got.N != 7 {
		t.Fatalf("%v %+v", ok, got)
	}
	if !mr.Exists("svc:k") {
		t.Fatal("the key must carry the prefix")
	}
	if ttl := mr.TTL("svc:k"); ttl != time.Minute {
		t.Fatalf("ttl %v", ttl)
	}
	if ok, _ := c.Add(ctx, "k", item{8}, time.Minute); ok {
		t.Fatal("Add over a live key must not store")
	}
	if ok, _ := c.Add(ctx, "lock", item{1}, time.Minute); !ok {
		t.Fatal("Add on a free key must store")
	}
	_ = c.Set(ctx, "forever", item{1}, 0)
	if mr.TTL("svc:forever") != 0 {
		t.Fatal("ttl 0 stores with no expiry")
	}
	_ = c.Delete(ctx, "k")
	if ok, _ := c.Get(ctx, "k", &got); ok {
		t.Fatal("deleted")
	}
}

func TestNewFailsWhenRedisIsDown(t *testing.T) {
	mr := miniredis.RunT(t)
	addr := mr.Addr()
	mr.Close()
	if _, err := New(Config{URL: "redis://" + addr}); err == nil {
		t.Fatal("a dead endpoint must fail the ping")
	}
}
