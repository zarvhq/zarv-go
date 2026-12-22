# redis

The go-redis client every service uses: TLS and AUTH set up from the environment, short timeouts and a sized pool, plus a cache, a lock and time-window helpers.

```go
import "github.com/zarvhq/zarv-go/pkg/redis"
```

## Overview

One place for the dial settings that are easy to get wrong: TLS with a private CA, AUTH, a request-path timeout, a pool that does not starve. `New` returns the go-redis `*redis.Client` itself, so scripts, pub/sub and pipelines keep working.

Whether a Redis outage is fatal is the service's call: `New` returns an error, and a service that must run without Redis logs it and goes on. For caching, wrap the result with [`cache.BestEffort`](../cache/README.md).

## Usage

```go
rdb, err := redis.New(redis.FromEnv()) // pings; closes the client and returns the error on failure
if err != nil { /* decide: fatal, or run without Redis */ }
defer rdb.Close()

c := cache.BestEffort(redis.NewCache(rdb, "orders:"), nil) // a cache.Cache; the prefix keeps services apart
```

A lock that only its holder can release:

```go
release, ok, err := redis.Lock(ctx, rdb, "orders:lock:42", 30*time.Second)
if err != nil { /* Redis failed: decide whether to go on without the lock */ }
if !ok { return errBusy }
defer release()
```

Counters, unique counts and a fixed-window limit over time buckets:

```go
keys := redis.BucketKeys(now, 5, time.Minute, func(t time.Time) string { return "orders:hits:" + t.Format("200601021504") })
_ = redis.IncrBuckets(ctx, rdb, 45*time.Minute, keys[4])
counts, _ := redis.CountBuckets(ctx, rdb, keys...)           // oldest first

ok, wait, err := redis.Allow(ctx, rdb, "orders:limit:"+ip, 100, time.Hour, now)
```

## Configuration

`FromEnv` reads the environment; every field can also be set on `Config`.

| Name | Meaning | Default |
|---|---|---|
| `REDIS_URL` | `redis://` or `rediss://` address; wins over host, port, password, DB and TLS | none |
| `REDIS_HOST`, `REDIS_PORT` | The endpoint | port `6379` |
| `REDIS_PASSWORD` | AUTH string; empty skips AUTH | none |
| `REDIS_DB` | Logical database | `0` |
| `REDIS_TLS` | `true`/`false`. Set but unreadable counts as `true` | `false` |
| `REDIS_TLS_CA` | PEM bundle the server certificate is verified against; a literal `\n` is read as a newline. Turns TLS on | system roots |
| `REDIS_TLS_REJECT_UNAUTHORIZED` | `false` turns certificate verification off. Opt-in only | verify |
| `Config.PoolSize`, `MinIdleConns`, `MaxActiveConns` | Connections per pod | `20`, `2`, no cap |
| `Config.MaxRetries` | Retries per command; `-1` turns them off | `1` |
| `Config.DialTimeout`, `ReadTimeout`, `WriteTimeout`, `PoolTimeout` | Timeouts | `1s`, `500ms`, `500ms`, read + 1s |
| `Config.ConnMaxIdleTime`, `ConnMaxLifetime` | Connection recycling | `5m`, `1h` |

## API

| Name | What it does |
|---|---|
| `Config`, `FromEnv`, `Config.Options`, `Config.Enabled` | Describes an endpoint; `Enabled` is false with no host and no URL. |
| `New` | Builds the client and confirms it with a PING (2 s). |
| `NewCache` | A `cache.Cache` over the client, with a key prefix. |
| `Lock` | Takes a key for a TTL; releases only while the holder still owns it. |
| `BucketKeys`, `IncrBuckets`, `CountBuckets` | Per-minute or per-hour counters read back over a trailing window. |
| `AddUnique`, `CountUnique` | Unique members (HyperLogLog) over the same buckets. |
| `Allow` | A fixed-window rate limit; the caller decides what an error means. |

Full reference: [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/redis).

## Behavior

- **Fail fast.** One retry covers the usual failure, an idle connection the network dropped. go-redis's default of three retries would hold a request for seconds when Redis is down. The context deadline also bounds the socket.
- **TLS is verified.** The certificate is checked against the CA (and the host name against the dialed address). A CA that is not valid PEM is refused: the client never falls back to plaintext or to the system roots. Skipping verification needs `REDIS_TLS_REJECT_UNAUTHORIZED=false`, and a value that is not `false` leaves verification on.
- **Errors never carry the URL or the password.** A dial or parse error that did would put both in a log.
- **Idle connections are recycled** after 5 minutes (and at 1 hour) because a firewall entry that expired first would fail the next command on that connection.
- **Pool size.** The default of 20 serves a request-path cache. A service with thousands of messages in flight needs about 100: a pool that is too small queues every command behind `PoolTimeout`. Raise `PoolSize` and set `MaxActiveConns` to bound the total.
- **A lock needs a TTL** and is released on its own context, so it goes even when the work's context was canceled. A late release never frees a lock another holder took after expiry.
- **The helpers return errors and never decide.** A pageview counter swallows them; a limiter picks fail-open or fail-closed.

## Testing

Use [`redistest`](redistest/README.md) for an in-memory Redis already wired the way production is.
