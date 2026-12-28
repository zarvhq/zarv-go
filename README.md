<h1 align="center">zarv-go</h1>

<p align="center">
  The Go packages Zarv services share: cache clients, GCP clients, audit events, data ingestion and document validation.
</p>

<p align="center">
  <a href="https://github.com/zarvhq/zarv-go/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/zarvhq/zarv-go/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/zarvhq/zarv-go"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/zarvhq/zarv-go.svg"></a>
  <a href="https://github.com/zarvhq/zarv-go/releases"><img alt="Release" src="https://img.shields.io/github/v/release/zarvhq/zarv-go?sort=semver"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/zarvhq/zarv-go"></a>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/github/license/zarvhq/zarv-go"></a>
</p>

---

## Install

```bash
go get github.com/zarvhq/zarv-go@latest
```

Import only the packages you need; each one is independent and brings only its own dependencies.

## Packages

| Package | What it is for |
|---|---|
| [`pkg/redis`](pkg/redis/README.md) | The go-redis client with TLS, AUTH, short timeouts and a sized pool set up from the environment; a cache, a lock and time-window counters on top |
| [`pkg/redis/redistest`](pkg/redis/redistest/README.md) | An in-memory Redis for tests |
| [`pkg/memcache`](pkg/memcache/README.md) | The Memcached client, with the same cache contract as Redis |
| [`pkg/cache`](pkg/cache/README.md) | The shared `Cache` contract, a key convention, cache-aside with one load per key, and an in-memory cache |
| [`pkg/gcp/pubsub`](pkg/gcp/pubsub/README.md) | Publish to and consume from Pub/Sub with graceful shutdown and panic recovery |
| [`pkg/gcp/gcs`](pkg/gcp/gcs/README.md) | Cloud Storage objects and signed URLs |
| [`pkg/gcp/documentai`](pkg/gcp/documentai/README.md) | Document AI processing |
| [`pkg/gcp/metrics`](pkg/gcp/metrics/README.md) | Cloud Monitoring custom metrics |
| [`pkg/audit`](pkg/audit/README.md) | Schema-v2 audit events published to Pub/Sub, with PII masking |
| [`pkg/ingestion`](pkg/ingestion/README.md) | Event delivery to the ingestion gateway, with safe retries |
| [`pkg/nationalid`](pkg/nationalid/README.md) | CPF and CNPJ validation, alphanumeric CNPJ included |
| [`pkg/vehicleid`](pkg/vehicleid/README.md) | License plate, VIN and Renavam validation |
| [`pkg/contact`](pkg/contact/README.md) | Phone (any country, E.164) and e-mail validation and canonicalization |
| [`pkg/pixkey`](pkg/pixkey/README.md) | Pix key classification and validation |
| [`pkg/place`](pkg/place/README.md) | Brazilian postal code and coordinate validation |
| [`pkg/shortid`](pkg/shortid/README.md) | Short random ids (a UUID in 22 characters) for what a client names |

The GCP packages share their authentication and configuration notes in [docs/gcp.md](docs/gcp.md).

## A taste

A cache that fails open, one load per key, and keys no other service can collide with:

```go
rdb, err := redis.New(redis.FromEnv()) // TLS and AUTH from REDIS_* variables
if err != nil {
    log.Fatal(err) // or log it and run without a cache: the service decides
}

keys := cache.NewKeys("orders") // every key starts with "orders:"
store := cache.BestEffort(redis.NewCache(rdb, keys.Prefix()), nil, cache.WithOnError(countCacheError))
group := cache.NewGroup(store)

price, err := cache.Remember(ctx, group, keys.Key("price", sku),
    func(ctx context.Context) (Price, time.Duration, error) {
        p, err := loadPrice(ctx, sku)
        return p, 24 * time.Hour, err // the loader chooses how long to keep it
    })
```

## Principles

- **Small contracts, explicit decisions.** A package returns an error and lets the service choose to stop, degrade or retry. Nothing here exits the process or swallows a failure the caller needs.
- **Safe by default.** TLS is verified, a bad CA is refused instead of downgraded, timeouts are short, and an error never carries a password or a URL.
- **No surprises in shared infrastructure.** Keys carry a service prefix, every entry has a TTL, and personal data never appears in a key.
- **Documented behavior.** Every package has a README with the same sections, checked in CI: see [the template](docs/package-readme-template.md).

## Versioning

[Semantic Versioning](https://semver.org/). Releases are signed tags of the form `vMAJOR.MINOR.PATCH` cut from `main`; the [release workflow](.github/workflows/release.yml) validates the tag, runs the tests and publishes the release. See the [tags](https://github.com/zarvhq/zarv-go/tags) for what is available.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) first: branch and commit conventions, the checks a pull request must pass (`make ci`) and how to document a package.

## License

MIT. See [LICENSE](LICENSE).
