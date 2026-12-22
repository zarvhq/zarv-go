# gcs

Client for Google Cloud Storage: read and write objects and create short-lived signed URLs, for services that store files in a bucket.

```go
import "github.com/zarvhq/zarv-go/pkg/gcp/gcs"
```

## Overview

`gcs` wraps `cloud.google.com/go/storage` behind a small `Client` interface. It works with two buckets: a main bucket (`BucketName`) for reads, writes and download URLs, and a datalake bucket (`DatalakeBucket`) used only for upload signed URLs. In GKE it authenticates with Workload Identity (Application Default Credentials); for local development it can talk to a `fake-gcs-server` emulator.

Do not use it to stream large objects: `GetObject` and `PutObject` hold the whole object in memory. Use a signed URL and let the client talk to Cloud Storage directly instead.

See [`pkg/gcp`](../README.md) for the other GCP packages and the shared authentication note.

## Usage

The smallest complete example: write an object and read it back.

```go
package main

import (
	"context"
	"fmt"

	"github.com/zarvhq/zarv-go/pkg/gcp/gcs"
)

func main() {
	ctx := context.Background()

	client, err := gcs.NewClient(ctx, &gcs.Cfg{BucketName: "acme-files"})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	err = client.PutObject(&gcs.Object{
		Key:         "reports/2026/summary.txt",
		Data:        []byte("hello"),
		ContentType: "text/plain",
	})
	if err != nil {
		panic(err)
	}

	obj, err := client.GetObject("reports/2026/summary.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(obj.Data), obj.ContentType)
}
```

Create a signed URL so a browser downloads an object directly:

```go
signed, err := client.GetObjectSignedURL("reports/2026/summary.txt", "GET")
// signed.URL, signed.Method, signed.ExpiresAt (RFC 3339)
```

Create a signed URL so a client uploads to the datalake bucket:

```go
signed, err := client.PutObjectSignedURL("uploads/invoice.pdf", "PUT")
```

Run against a local emulator:

```go
client, err := gcs.NewClient(ctx, &gcs.Cfg{
	BucketName: "local-bucket",
	Endpoint:   "http://localhost:4443",
	Local:      true,
})
```

## Configuration

`gcs.Cfg` fields. The package reads no environment variables.

| Name | Meaning | Default |
|---|---|---|
| `BucketName` | Main bucket for `GetObject`, `PutObject` and `GetObjectSignedURL`. | None (required in practice) |
| `DatalakeBucket` | Bucket used by `PutObjectSignedURL`. | Empty |
| `CredentialsJSON` | Service account key JSON. When empty, Application Default Credentials (Workload Identity in GKE) are used. | Empty |
| `Endpoint` | Custom endpoint, for example a `fake-gcs-server`. Applied only when `Local` is also true. | Empty |
| `Local` | Enables the custom `Endpoint` and turns authentication off. | `false` |

## API

Full reference: [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/gcp/gcs).

| Name | What it does |
|---|---|
| `NewClient(ctx, *Cfg) (Client, error)` | Builds the client. The `ctx` is kept and used for every later call. |
| `Client.GetObject(key) (*Object, error)` | Reads the whole object and its content type and encoding. |
| `Client.PutObject(*Object) error` | Writes `Data` under `Key` with `ContentType` and `Encoding`. |
| `Client.GetObjectSignedURL(key, method) (*SignedURL, error)` | V4 signed URL on the main bucket. |
| `Client.PutObjectSignedURL(key, method) (*SignedURL, error)` | V4 signed URL on the datalake bucket. |
| `Client.Close() error` | Closes the storage client. |
| `Object` | `Key`, `Data`, `ContentType`, `Encoding`. |
| `SignedURL` | `URL`, `Method`, `ExpiresAt` (RFC 3339 string). |
| `ErrObjectNotFound` | A string constant (`"object not found"`), the prefix of the not-found error message. |

## Behavior

- **Not found.** `GetObject` returns an error whose message is `object not found: <key>`. `ErrObjectNotFound` is a string, not an error value, so `errors.Is` does not match it; check with `strings.HasPrefix(err.Error(), gcs.ErrObjectNotFound)`.
- **Validation.** An empty key is an error in `GetObject`, `PutObject` and both signed URL methods; `PutObject(nil)` is an error.
- **Signed URL lifetime is fixed at 120 seconds.** There is no per-call expiry. The `method` is passed through as the signed HTTP method (`GET`, `PUT`, ...); it is not validated here.
- **Signed URLs need a signing identity.** Signing uses the client's credentials; with ambient credentials that cannot sign, creating the URL returns an error.
- **Two buckets.** Download URLs sign for `BucketName`; upload URLs sign for `DatalakeBucket`. Leave `DatalakeBucket` empty only if you never call `PutObjectSignedURL`.
- **Memory.** `GetObject` reads the full object into memory.
- **Local mode** needs both `Local: true` and a non-empty `Endpoint`; otherwise the default endpoint and credentials apply.
- **Logging.** A failure to close a reader or writer after the data was handled is logged with `slog` (key only), never returned. Credentials are never logged.
- **Errors** from the storage SDK are wrapped with `%w`.

## Testing

Point `Cfg.Endpoint` at a `fake-gcs-server` with `Local: true`. No fake is shipped by this package.
