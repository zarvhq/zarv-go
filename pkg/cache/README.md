# cache

The small key/value contract shared by the Redis and Memcached clients, a key builder, a cache-aside helper and an in-memory implementation.

```go
import "github.com/zarvhq/zarv-go/pkg/cache"
```

## Overview

A cache here is never a source of truth: values are JSON, every entry has a TTL, and a caller must work when the cache is empty or down. The package gives services one `Cache` interface to program against, so the store (Redis, Memcached, memory) is a wiring decision.

Use [`pkg/redis`](../redis/README.md) or [`pkg/memcache`](../memcache/README.md) for the real clients. Use `cache.Memory` in tests and as a single-pod fallback.

## Usage

Cache-aside: read the cache, and on a miss run the loader once, however many callers ask at the same time.

```go
rdb, err := redis.New(redis.FromEnv())
if err != nil { /* fatal, or log and run without a cache: the service decides */ }

keys := cache.NewKeys("orders")                                        // every key starts with "orders:"
store := cache.BestEffort(redis.NewCache(rdb, keys.Prefix()), nil)     // an outage reads as a miss
group := cache.NewGroup(store)

price, err := cache.Remember(ctx, group, keys.Key("price", sku),
    func(ctx context.Context) (Price, time.Duration, error) {
        p, err := loadPrice(ctx, sku)
        return p, 24 * time.Hour, err // the loader chooses how long to keep it
    })
```

A loader keeps a hit for a day and a "not found" for two minutes by returning a different TTL; a TTL of 0 stores nothing.

A personal value (a document number, an e-mail, a phone) must not appear in a key: it shows up in the slow log, in `MONITOR` and in every log line. Hash it with a secret:

```go
keys := cache.NewKeys("orders", cache.WithHashKey(secret))
key, err := keys.Hashed("lookup", cpf) // orders:lookup:<hmac-sha256>
```

## Configuration

None. The stores configure themselves (see `pkg/redis` and `pkg/memcache`).

## API

| Name | What it does |
|---|---|
| `Cache` | The contract: `Get`, `Set`, `Add` (store only if absent: a lock), `Delete`. JSON values. |
| `Get[T]` | `Cache.Get` with a typed result: the zero `T` and `false` on a miss. |
| `NewKeys`, `Keys.Key`, `Keys.Hashed`, `Keys.Prefix` | Builds `<service>:<domain>:<part>...` keys. |
| `NewGroup`, `Remember[T]` | Cache-aside with one load per key in flight, and a TTL chosen by the loader. |
| `BestEffort`, `WithOnError` | Makes a cache fail open and reports each swallowed error. |
| `NewMemory`, `ErrFull` | An in-memory cache for tests and single-pod fallbacks. |

Full reference: [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/cache).

## Behavior

- **Key convention.** `<service>:<domain>[:<part>...]`, for example `orders:price:42`. The service prefix is required (`NewKeys` panics without one): a Redis or Memcached instance is shared, and a prefix is what lets one service list or remove its own keys. A part with `:`, whitespace or a control byte is escaped, injectively, so two different parts never produce one key. Put a version in the domain (`price.v2`) when the stored shape changes: the old keys expire by themselves.
- **Every entry has a TTL.** `Set` with a TTL of 0 or less stores with no expiry; do that only on purpose.
- **`BestEffort` fails open.** An error from the store is logged and answered as a miss (`Get`), a skipped write (`Set`, `Delete`) or "not stored" (`Add`). Pass `WithOnError` to count those failures: an outage that only shows as misses is invisible. Keep the raw cache where an error matters, such as a purchase lock.
- **`Remember` shares one load.** Concurrent callers of a key share one load and its context, so the first caller's cancellation reaches the others. Stored TTLs are spread by ±10% so entries written together do not expire together. A key must always be asked with the same type; two types in flight on one key is an error, not a panic. An error from the loader is returned and never stored.
- **`Hashed` uses an HMAC, never a bare hash.** A document number has so few possible values that a bare hash is reversed by trying all of them. Without a hash key it returns `ErrNoHashKey`.
- **`Memory` never evicts a lock.** An entry made by `Add` is kept while it is live, even for a later `Set` on the same key. When it holds only live locks and is full, `Set` and `Add` return `ErrFull` instead of letting a second holder in.

## Testing

`cache.NewMemory(max)` is a drop-in `Cache`. For Redis code, use [`redistest`](../redis/redistest/README.md).
