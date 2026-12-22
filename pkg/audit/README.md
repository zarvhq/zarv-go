# audit

Builds and publishes platform audit events (schema v2) for a service that needs an audit trail.

```go
import "github.com/zarvhq/zarv-go/pkg/audit"
```

## Overview

Generic and self-contained: the service name, the HMAC key and the transport are supplied by the
caller, so nothing environment-specific lives here. The transport is any type with `PublishAsync`;
the `Publisher` of [`pkg/gcp/pubsub`](../gcp/pubsub) satisfies it, and `audit` does not import it.

Audit reads as receipts (categories, counts), never as payloads. Do not use it for application
logs.

## Usage

```go
import (
    "github.com/zarvhq/zarv-go/pkg/audit"
    "github.com/zarvhq/zarv-go/pkg/gcp/pubsub"
)

pub, _ := psClient.NewPublisher("audit_events_orders", pubsub.WithoutTopicExistsCheck())
em, _ := audit.New(audit.Config{
    Service:   "orders",
    Publisher: pub,     // any type with PublishAsync satisfies audit.Publisher
    HMACKey:   hmacKey, // from a secret store; only needed for Subject
})

_ = em.Emit(ctx, audit.Event{
    Action:  "orders.invoice.read",
    Actor:   audit.Actor{Type: audit.ActorUser, ID: userID, WorkspaceID: wsID, IP: ip},
    Target:  &audit.Target{Type: "invoice", ID: id},
    Subject: em.Subject(taxID), // hmac:v1:..., never the raw document
    Data:    map[string]any{"categories": []string{"identity", "address"}, "records": 1},
})
```

## Configuration

| Name | Meaning | Default |
|---|---|---|
| `Config.Service` | Service identity, sent as the `service` attribute. Required | None (`New` fails) |
| `Config.Publisher` | Transport. Required | None (`New` fails) |
| `Config.HMACKey` | Key for `Subject`. Comes from the caller, never from the package | None: `Subject` returns `""` |
| `Config.Logger` | Receives asynchronous publish failures | `slog.Default()` |

No environment variables.

## API

| Name | What it does |
|---|---|
| `New(Config) (*Emitter, error)` | Builds an emitter |
| `(*Emitter).Emit(ctx, Event) error` | Stamps, validates, redacts and publishes asynchronously |
| `(*Emitter).Subject(doc) string` | Keyed HMAC of a CPF/CNPJ: `hmac:v1:<hex>` |
| `MaskEmail(email) string` | Keeps the first character and the domain: `j***@example.com` |
| `Event`, `Actor`, `Target`, `Outcome` | The schema v2 event and its parts |
| `ActorUser`, `ActorAPIClient`, `ActorService`, `ActorSystem`, `ActorAgent`, `ActorExternal`, `ActorOperator` | Actor types |
| `OutcomeSuccess`, `OutcomeDenied`, `OutcomeError` | Outcome statuses |
| `Publisher` | The transport interface (`PublishAsync`) |
| `SchemaVersion` | The schema version stamped on every event (2) |

Full reference on [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/audit).

## Behavior

- `Emit` stamps `id` (a random UUID v4, when empty), `occurred_at` (UTC, RFC 3339, when empty) and
  `schema`; an empty outcome becomes `success`.
- `Emit` returns an error only for a programming mistake: an empty `Actor.Type` or `Action`.
  Transport failures are asynchronous and logged, never returned, so auditing never blocks or
  fails the audited operation.
- `Changes` and `Metadata` are copied with every value whose key matches `pass`, `secret`,
  `token`, `authorization`, `credential`, `api_key` or `private` (case-insensitive) replaced by
  `[redacted]`, recursively through nested `map[string]any`. Values in slices are not inspected.
- Put categories and counts in `Data`, never a response body.
- `Subject` extracts the digits first, so formatting differences hash the same; an empty input or
  no key returns `""`. The `v1` prefix lets the key rotate without losing the match with old
  events.
- Publish attributes carry `action` and `service` for routing and filtering.
