# documentai

Client for Google Cloud Document AI: send a document to a processor and get the parsed result.

```go
import "github.com/zarvhq/zarv-go/pkg/gcp/documentai"
```

## Overview

`documentai` wraps the Document AI processor client with one operation, `ProcessDocument`, which sends raw bytes to a processor in a project and location and returns the `documentaipb.Document` the service produces. It authenticates with Workload Identity (Application Default Credentials) unless you pass a service account key.

It does not manage processors, batch jobs or long-running operations; use the Google client directly for those. See [`pkg/gcp`](../README.md) for the other GCP packages and the shared authentication note.

## Usage

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/zarvhq/zarv-go/pkg/gcp/documentai"
)

func main() {
	ctx := context.Background()

	client, err := documentai.NewClient(ctx, &documentai.Cfg{
		ProjectID: "acme-project",
		Location:  "us",
	})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	fileBytes, err := os.ReadFile("invoice.pdf")
	if err != nil {
		panic(err)
	}

	// The last argument is the processor ID, not the full resource name.
	doc, err := client.ProcessDocument(ctx, fileBytes, "application/pdf", "0123456789abcdef")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.GetText())
}
```

## Configuration

`documentai.Cfg` fields. The package reads no environment variables.

| Name | Meaning | Default |
|---|---|---|
| `ProjectID` | Google Cloud project that owns the processor. | None (required) |
| `Location` | Processor location, for example `us` or `eu`. | None (required) |
| `CredentialsJSON` | Service account key JSON. When nil, Application Default Credentials (Workload Identity in GKE) are used. | `nil` |

## API

Full reference: [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/gcp/documentai).

| Name | What it does |
|---|---|
| `NewClient(ctx, *Cfg) (Client, error)` | Builds the client. |
| `Client.ProcessDocument(ctx, file, mimeType, processorID) (*documentaipb.Document, error)` | Sends `file` to the processor and returns the parsed document. |
| `Client.Close() error` | Releases the underlying client. Safe on a client with no connection. |

## Behavior

- **Processor name.** The request name is built as `projects/<ProjectID>/locations/<Location>/processors/<processorID>`. Pass only the processor ID, not a full resource name.
- **Synchronous, raw bytes.** The document is sent inline as a raw document with the given MIME type, so the size and page limits of Document AI online processing apply.
- **No validation.** `Cfg` is not validated and `cfg` must not be nil; an empty project or location produces a request the service rejects.
- **Errors.** Errors from the credentials and from Document AI are returned unwrapped and unchanged (they carry gRPC status codes). Nothing is retried here beyond the SDK's own defaults.
- **Context.** Each call honors the `ctx` you pass to `ProcessDocument` for deadline and cancellation.
- **Nil credentials only.** Credentials are read from `CredentialsJSON` only when it is non-nil.

## Testing

No fake is shipped. Hide the client behind the `Client` interface in your own code and substitute a stub in tests.
