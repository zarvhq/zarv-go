# metrics

Client that writes custom gauge and cumulative metrics to Google Cloud Monitoring.

```go
import "github.com/zarvhq/zarv-go/pkg/gcp/metrics"
```

## Overview

`metrics` sends one data point per call to Cloud Monitoring as a double-valued time series, for application metrics such as queue depth or job counts. It supports gauges and cumulative counters, on a global or custom monitored resource, with a default timeout so a network problem cannot hang the caller.

It is not a metrics registry: it does not aggregate, batch or create metric descriptors (Cloud Monitoring creates them on first write). See [`pkg/gcp`](../README.md) for the other GCP packages.

## Usage

```go
package main

import (
	"context"

	"github.com/zarvhq/zarv-go/pkg/gcp/metrics"
)

func main() {
	ctx := context.Background()

	client, err := metrics.NewClient(ctx, &metrics.Cfg{ProjectID: "acme-project"})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	err = client.WriteGauge(ctx,
		"custom.googleapis.com/orders/queue_depth",
		map[string]string{"queue": "emails"},
		42,
	)
	if err != nil {
		panic(err)
	}
}
```

Write a cumulative counter; `start` is when the counting began and must be in the past:

```go
err := client.WriteCumulative(ctx,
	"custom.googleapis.com/orders/processed_total",
	map[string]string{"queue": "emails"},
	startedAt, // time.Time
	1200,
)
```

Report on a specific monitored resource:

```go
client, err := metrics.NewClient(ctx, &metrics.Cfg{
	ProjectID:    "acme-project",
	ResourceType: "k8s_container",
	ResourceLabels: map[string]string{
		"location":       "us-central1",
		"cluster_name":   "acme-cluster",
		"namespace_name": "orders",
		"pod_name":       "orders-0",
		"container_name": "orders",
	},
})
```

## Configuration

`metrics.Cfg` fields. The package reads no environment variables.

| Name | Meaning | Default |
|---|---|---|
| `ProjectID` | Project that receives the metrics. | None (required) |
| `CredentialsJSON` | Service account key JSON. When empty, Application Default Credentials (Workload Identity in GKE) are used. | Empty |
| `Endpoint` | Custom Monitoring endpoint, for example an emulator. | Empty (Google's endpoint) |
| `Timeout` | Deadline applied to a write when the caller's context has none. Zero or negative applies the default. | 5 seconds |
| `ResourceType` | Monitored resource type. | `global` |
| `ResourceLabels` | Extra monitored resource labels, merged over `project_id`. | `project_id` only |

## API

Full reference: [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/gcp/metrics).

| Name | What it does |
|---|---|
| `NewClient(ctx, *Cfg) (Client, error)` | Builds the client. Fails when `cfg` is nil or `ProjectID` is empty. |
| `Client.WriteGauge(ctx, metricType, labels, value) error` | Writes one gauge point at the current time. |
| `Client.WriteCumulative(ctx, metricType, labels, start, value) error` | Writes one cumulative point over `[start, now]`. |
| `Client.Close() error` | Closes the Monitoring client; a close failure is logged and returned. |

## Behavior

- **Metric type prefix.** `metricType` must start with `custom.googleapis.com/` or `external.googleapis.com/`; anything else (or an empty value) returns an error before any request.
- **Cumulative start time.** `start` must be non-zero and before the current time, or `WriteCumulative` returns an error.
- **Value type.** Every point is a double.
- **Timeout.** If the context passed to a write has no deadline, `Timeout` (default 5 seconds) is applied; a caller deadline is never overridden.
- **Labels** are copied per call, so changing your map afterward is safe. Resource labels always include `project_id` and any `ResourceLabels` override or extend it.
- **Errors.** A failed write is returned as `failed to write time series: ...` wrapping the SDK error. Cloud Monitoring enforces its own per-series write rate limit; a rejection is returned, not retried.
- **One point per call.** Nothing is batched or buffered.
- **Concurrency.** The client holds no mutable state after creation, so concurrent writes are safe.

## Testing

Use `Cfg.Endpoint` to point at an emulator, or hide the client behind the `Client` interface and stub it. No fake is shipped.
