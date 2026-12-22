# memcache

The Memcached client of Zarv services: a `cache.Cache` over gomemcache that prefixes every key and keeps keys and TTLs inside Memcached's rules.

```go
import "github.com/zarvhq/zarv-go/pkg/memcache"
```

## Overview

Use it when a service already caches in Memcached or wants a cache with no persistence and no data structures. For anything beyond "store a JSON value with a TTL" (counters, locks with ownership, sets), use [`pkg/redis`](../redis/README.md).

## Usage

```go
cfg := memcache.FromEnv()
cfg.Prefix = "orders:" // the instance is shared by many services
mc, err := memcache.New(cfg)
if err != nil { /* no address configured */ }

var price Price
ok, err := mc.Get(ctx, "price:42", &price)
_ = mc.Set(ctx, "price:42", price, time.Hour)
```

It is a `cache.Cache`, so it works with `cache.BestEffort` and `cache.Remember` (see [`pkg/cache`](../cache/README.md)).

## Configuration

| Name | Meaning | Default |
|---|---|---|
| `MEMCACHED_ADDRS` | Comma-separated `host:port` list; keys are spread across them | none |
| `Config.Prefix` | Prepended to every key | none |
| `Config.Timeout` | Socket timeout | `200ms` |
| `Config.MaxIdleConns` | Idle connections per address | `5` |

## API

| Name | What it does |
|---|---|
| `Config`, `FromEnv`, `Config.Enabled` | Describes the pool; `Enabled` is false with no address. |
| `New` | Builds the client; connects on first use. |
| `Client.Ping` | Reports whether every server answers. |
| `Client.Get`, `Set`, `Add`, `Delete` | The `cache.Cache` contract. `Add` stores only if absent. |

Full reference: [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/memcache).

## Behavior

- **`New` cannot detect an unreachable server**, because Memcached connects on first use. Call `Ping` to check.
- **Keys are kept legal.** Memcached allows 250 bytes and no whitespace or control characters. A longer or unclean key is replaced by its SHA-256 under a `sha256:` marker, and a caller's key that starts with that marker is hashed too, so a verbatim key never equals another key's hash.
- **TTLs follow Memcached's reading.** `0` never expires; up to 30 days is seconds from now; above that Memcached reads a unix time, so the client converts it (capped at the largest 32-bit time). A TTL under one second becomes one second, not "never".
- **No context support and no retries.** gomemcache takes no context, so the socket `Timeout` is the only bound. An outage costs every call up to that timeout: wrap the client with `cache.BestEffort` and watch the failures with `WithOnError`.
- **A missing key is not an error** on `Get` (it returns `false`) or `Delete`.
