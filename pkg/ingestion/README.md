# ingestion

Sends events to the Zarv ingestion gateway, which writes each one to its own `bronze` table.

```go
import "github.com/zarvhq/zarv-go/pkg/ingestion"
```

## Overview

The package is only the bridge: it takes the gateway's current body, sends it, and returns the
gateway's answer as a typed error. It does not validate or transform the content of the event.

The gateway is internal to the cluster. A producer outside it needs network access agreed
beforehand. The package carries no address: each service declares `ZARV_INGESTION_URL` in its own
manifest.

## Usage

```go
client, err := ingestion.New(ingestion.Config{}) // reads ZARV_INGESTION_URL and ZARV_INGESTION_KEY
if err != nil {
    log.Fatal(err) // names the variable with the invalid value
}

err = client.Send(ctx, ingestion.Event{
    TableName: "billing_plan",
    Operation: "UPDATE",
    Data:      map[string]any{"id": "p1", "name": "Pro"},
})
switch {
case errors.Is(err, ingestion.ErrRefused):
    // the gateway refused the event: sending it again gets the same answer
case errors.Is(err, ingestion.ErrUnavailable):
    // the gateway did not accept it within the attempts: it can be sent again later
}
```

A producer that still builds the old envelope of zarv-data-api's `/v1/ingestion` keeps its fields
and sends them through a `LegacyEvent`; the table and the operation come out as the data-api made
them:

```go
ev, err := ingestion.LegacyEvent{
    Domain: "id", Service: "verification", Operation: "create",
    Data: record, Metadata: meta,
}.Event()
if err != nil {
    // ErrInvalidEvent: no table can be named
}
err = client.Send(ctx, ev)
```

## Configuration

| Name | Meaning | Default |
|---|---|---|
| `ZARV_INGESTION_URL` / `Config.URL` | Base URL of the gateway, `http` or `https`. Required. With no path (or `/`), `/v1/ingestion` is used; a given path is used as it is | None (`New` fails) |
| `ZARV_INGESTION_KEY` / `Config.Key` | Bearer key, only for a gateway that asks for one | Empty: no `Authorization` header is sent |
| `Config.HTTPClient` | Client that sends the requests | A client with a 30s timeout |
| `Config.Logger` | Receives failed sends | `slog.Default()` |
| `Config.MaxAttempts` | Tries per send, the first included. Negative is invalid | 4 |

A `Config` field, when set, wins over its variable. `New` fails at startup when the URL is missing
or is not an absolute `http(s)` URL with a host; the message names the variable and never shows
the value (a URL can carry credentials).

## API

| Name | What it does |
|---|---|
| `New(Config) (*Client, error)` | Builds a client from the config and the environment |
| `(*Client).Send(ctx, Event) error` | Sends one event; returns once it is accepted or refused |
| `Event` | The gateway's body, field by field (table below) |
| `LegacyEvent` and `Event()` | The old data-api envelope, converted to an `Event` |
| `ErrInvalidConfig`, `ErrInvalidEvent` | Wrapped by `New` and `Send` for a bad config or event |
| `ErrRefused`, `*RefusedError` | The gateway refused the event; carries `Table`, `Status`, `Reason` |
| `ErrUnavailable`, `*UnavailableError` | Attempts spent; carries `Table`, `Attempts`, `Status`, `Err` |

`Event` fields:

| Field | JSON | Meaning |
|---|---|---|
| `TableName` | `table_name` | Destination `bronze` table. Required |
| `Data` | `data` | The record. Required (a nil map is invalid) |
| `Operation` | `operation` | `INSERT`, `UPDATE` or `DELETE`. Empty means `INSERT` (the gateway's default) |
| `Description` | `description` | Free text, stored with the row |
| `UniqueKey` | `unique_key` | Field of `Data` that identifies the record. Empty uses the gateway's default |

Full reference on [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/ingestion).

## Behavior

Errors `Send` returns:

| Error | When | Send again? |
|---|---|---|
| `ErrInvalidEvent` | No `TableName` or no `Data`, or `Data` does not encode as JSON; nothing was sent | No, fix the event |
| `*RefusedError` (`ErrRefused`) | Any answer that is not 2xx, 429 or 5xx (for example 400, 401, 413), or a 202/200 whose body lists rejected events. Carries `Status` and `Reason`, the gateway's own words | No |
| `*UnavailableError` (`ErrUnavailable`) | 5xx, 429 or a network error on every attempt. Carries `Attempts`, the last `Status` and the last network error (`Unwrap`) | Yes, later |
| error of `ctx` | The context was canceled or expired | The caller decides |

- Only `TableName` and `Data` are checked before sending. The gateway judges the table name and
  the operation: a name outside the stream's pattern comes back as a refusal with the reason. The
  caller's `Data` is never modified.
- **A 202 is not always a success.** The gateway accepts the request and may refuse the event
  inside it; `Send` reads the body and returns the refusal as an error. An `archived` event counts
  as a success, and so does a 2xx body that does not parse.
- **Retries.** A 5xx, a 429, a timeout or a connection error is retried, up to `MaxAttempts` and
  within `ctx`. The wait follows the gateway's `Retry-After` (seconds), capped at 30s; without it,
  the wait doubles from 200ms up to 5s.
- **Sending again does not duplicate.** The JSON is built once and every attempt sends the same
  bytes, and the gateway identifies the row by the content of the record: the same entry is the
  same row.
- **Logs.** A failed send writes one line to `Config.Logger`, level `ERROR` (`WARN` when the
  context was canceled), with `table`, `status`, `attempts` and `reason`. Never the record, never
  the key. Retries are logged at `DEBUG`; a successful send logs nothing.
- `LegacyEvent.Event()` names the table `<domain>_<service>`, lower-cased and normalized to
  `[a-z0-9_]`; `id/providers` becomes `id_providers_<metadata.provider>_<metadata.path>`.
  `CREATE`, `REPLACE` and `UPSERT` become `INSERT`, `UPDATE` and `UPDATE`; any other operation goes
  as sent. `Metadata`, when not nil, is stored in `Data` under `event_metadata`.
- A `*Client` is safe for concurrent use.
