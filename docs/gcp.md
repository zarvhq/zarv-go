# Google Cloud Platform (GCP)

Clients for Google Cloud Platform services. Each package has its own README with the full reference; this guide shows how they fit together.

## Packages

- [Google Cloud Storage (GCS)](#google-cloud-storage-gcs)
- [Document AI](#document-ai)
- [Pub/Sub](#pubsub)
- [Metrics](#metrics)
- [Authentication](#authentication)

---

## Google Cloud Storage (GCS)

Client for Google Cloud Storage operations. Package README: [pkg/gcp/gcs](../pkg/gcp/gcs/README.md).

### Installation

```bash
go get github.com/zarvhq/zarv-go/pkg/gcp/gcs
```

```go
import "github.com/zarvhq/zarv-go/pkg/gcp/gcs"
```

### Usage

```go
package main

import (
    "context"

    "github.com/zarvhq/zarv-go/pkg/gcp/gcs"
)

func main() {
    ctx := context.Background()

    // Create the client (uses Workload Identity by default)
    client, err := gcs.NewClient(ctx, &gcs.Cfg{
        BucketName:     "my-bucket",
        DatalakeBucket: "my-datalake-bucket", // only needed for PutObjectSignedURL
        // CredentialsJSON: []byte(`{...}`), // Optional
    })
    if err != nil {
        panic(err)
    }
    defer client.Close()

    // Upload an object
    err = client.PutObject(&gcs.Object{
        Key:         "path/to/file.txt",
        Data:        []byte("Hello, GCS!"),
        ContentType: "text/plain",
    })

    // Download an object
    obj, err := client.GetObject("path/to/file.txt")

    // Signed URL for a download (main bucket)
    download, err := client.GetObjectSignedURL("path/to/file.txt", "GET")

    // Signed URL for an upload (datalake bucket)
    upload, err := client.PutObjectSignedURL("uploads/file.pdf", "PUT")
}
```

Signed URLs are valid for a fixed 120 seconds.

### Interface

```go
type Client interface {
    GetObject(key string) (*Object, error)
    PutObject(obj *Object) error
    GetObjectSignedURL(objectKey, method string) (*SignedURL, error)
    PutObjectSignedURL(objectKey, method string) (*SignedURL, error)
    Close() error
}
```

### Local development

Use `fake-gcs-server` with `Local: true`:

```go
cfg := &gcs.Cfg{
    BucketName: "local-bucket",
    Endpoint:   "http://localhost:4443",
    Local:      true,
}
```

### References

- [GoDoc](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/gcp/gcs)
- [GCS official docs](https://cloud.google.com/storage/docs)

---

## Document AI

Client for document processing with Google Cloud Document AI. Package README: [pkg/gcp/documentai](../pkg/gcp/documentai/README.md).

### Installation

```bash
go get github.com/zarvhq/zarv-go/pkg/gcp/documentai
```

```go
import "github.com/zarvhq/zarv-go/pkg/gcp/documentai"
```

### Usage

```go
package main

import (
    "context"

    "github.com/zarvhq/zarv-go/pkg/gcp/documentai"
)

func main() {
    ctx := context.Background()

    // Create the client
    client, err := documentai.NewClient(ctx, &documentai.Cfg{
        ProjectID: "my-project",
        Location:  "us", // or "eu"
        // CredentialsJSON: []byte(`{...}`), // Optional
    })
    if err != nil {
        panic(err)
    }
    defer client.Close()

    // Process a document; the last argument is the processor ID
    // (the client builds projects/<project>/locations/<location>/processors/<id>)
    document, err := client.ProcessDocument(
        ctx,
        fileBytes,
        "application/pdf",
        "abc",
    )

    // Extract the text
    text := document.GetText()
}
```

### References

- [GoDoc](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/gcp/documentai)
- [Document AI official docs](https://cloud.google.com/document-ai/docs)

---

## Pub/Sub

Client for Google Cloud Pub/Sub (topics and subscriptions). Package README: [pkg/gcp/pubsub](../pkg/gcp/pubsub/README.md), which also covers `PublishAsync`, batching and the existence-check options.

### Installation

```bash
go get github.com/zarvhq/zarv-go/pkg/gcp/pubsub
```

```go
import "github.com/zarvhq/zarv-go/pkg/gcp/pubsub"
```

### Basic usage

#### Publisher

```go
package main

import (
    "context"

    "github.com/zarvhq/zarv-go/pkg/gcp/pubsub"
)

func main() {
    ctx := context.Background()

    // Connect to Pub/Sub
    cfg := &pubsub.Cfg{
        ProjectID: "my-project-id",
        // CredentialsJSON: []byte(`{...}`), // Optional - uses Workload Identity
    }

    client, err := pubsub.NewClient(ctx, cfg)
    if err != nil {
        panic(err)
    }
    defer client.Close()

    // Create the topic (if it does not exist)
    err = client.CreateTopic("orders")
    if err != nil {
        panic(err)
    }

    // Create a publisher
    publisher, err := client.NewPublisher("orders")
    if err != nil {
        panic(err)
    }
    defer publisher.Stop()

    // Publish a message
    messageID, err := publisher.Publish(ctx, map[string]interface{}{
        "order_id": 12345,
        "status":   "pending",
        "amount":   99.99,
    })

    // Publish with attributes
    messageID, err = publisher.PublishWithAttributes(ctx,
        map[string]string{"data": "value"},
        map[string]string{
            "priority": "high",
            "region":   "us-east1",
        },
    )
}
```

#### Subscriber

```go
package main

import (
    "context"
    "encoding/json"
    "log"

    "github.com/zarvhq/zarv-go/pkg/gcp/pubsub"
)

// Implement a custom handler
type OrderHandler struct{}

func (h *OrderHandler) HandleMessage(data []byte, attributes map[string]string) error {
    var order map[string]interface{}
    if err := json.Unmarshal(data, &order); err != nil {
        return err
    }

    log.Printf("Processing order: %v", order)
    log.Printf("Attributes: %v", attributes)

    // Process the order here

    return nil // nil = Ack, error = Nack
}

func main() {
    ctx := context.Background()

    cfg := &pubsub.Cfg{
        ProjectID: "my-project-id",
    }

    client, err := pubsub.NewClient(ctx, cfg)
    if err != nil {
        panic(err)
    }
    defer client.Close()

    // Create the subscription (if it does not exist)
    err = client.CreateSubscription("orders", "orders-subscription")
    if err != nil {
        panic(err)
    }

    // Create a subscriber with the handler
    handler := &OrderHandler{}
    subscriber, err := client.NewSubscriber("orders-subscription", handler)
    if err != nil {
        panic(err)
    }

    // Start receiving with 10 concurrent workers
    err = subscriber.Receive(10)
    if err != nil {
        panic(err)
    }
}
```

### SubscriberHandler interface

```go
type SubscriberHandler interface {
    HandleMessage(data []byte, attributes map[string]string) error
}
```

**Behavior:**
- Returning `nil` acknowledges the message (Ack).
- Returning an `error` rejects the message (Nack) and it is redelivered.

### Graceful shutdown

The subscriber stops when the context passed to `NewClient` is canceled:

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

// Capture OS signals
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

client, _ := pubsub.NewClient(ctx, cfg)
defer client.Close()

subscriber, _ := client.NewSubscriber("subscription-id", handler)

// Run the subscriber in a goroutine
errChan := make(chan error, 1)
go func() {
    errChan <- subscriber.Receive(10)
}()

// Wait for a shutdown signal
select {
case <-sigChan:
    log.Println("Shutting down gracefully...")
    cancel() // Cancels the context

    // The subscriber will:
    // 1. Stop accepting new messages
    // 2. Wait for in-flight messages
    // 3. Return nil

    if err := <-errChan; err != nil {
        log.Printf("Error: %v", err)
    }
    log.Println("Shutdown complete")

case err := <-errChan:
    log.Printf("Subscriber stopped: %v", err)
}
```

### Features

- Publish messages to topics
- Consume messages from subscriptions
- Automatic JSON serialization
- Custom message attributes
- Configurable concurrent processing
- Custom handlers
- Automatic panic recovery (the message is nacked)
- Safe for concurrent use by publishers
- Graceful shutdown via context
- Workload Identity support, plus service account impersonation

### Topics vs subscriptions

#### Topics
- The endpoint messages are published to.
- A message on a topic can be received by multiple subscriptions.
- Similar to "exchanges" in RabbitMQ.

#### Subscriptions
- A queue of messages from a topic.
- Each subscription receives a copy of every message on the topic.
- Similar to "queues" in RabbitMQ.

```go
// One topic can have multiple subscriptions
client.CreateTopic("orders")
client.CreateSubscription("orders", "email-service-sub")
client.CreateSubscription("orders", "analytics-sub")
client.CreateSubscription("orders", "billing-sub")

// Each subscription receives every message on the topic
publisher.Publish(ctx, order) // Goes to all 3 subscriptions
```

### Concurrency

```go
// 1 worker (sequential)
subscriber.Receive(1)

// 10 workers (concurrent)
subscriber.Receive(10)

// 100 workers (high concurrency)
subscriber.Receive(100)
```

`Receive` sets both the maximum outstanding messages and the number of goroutines to this value, so a handler can run up to `concurrency` times at once and must be safe for concurrent use. A value of 0 or less returns an error.

### References

- [Package README](../pkg/gcp/pubsub/README.md)
- [GoDoc](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/gcp/pubsub)
- [Pub/Sub official docs](https://cloud.google.com/pubsub/docs)

---

## Metrics

Simple client for sending custom metrics to Cloud Monitoring. Package README: [pkg/gcp/metrics](../pkg/gcp/metrics/README.md).

### Installation

```bash
go get github.com/zarvhq/zarv-go/pkg/gcp/metrics
```

```go
import "github.com/zarvhq/zarv-go/pkg/gcp/metrics"
```

### Usage

```go
ctx := context.Background()

client, err := metrics.NewClient(ctx, &metrics.Cfg{
    ProjectID: "my-project",
    // CredentialsJSON: []byte(`{...}`), // optional, uses Workload Identity if empty
    // Timeout: 10 * time.Second,        // optional, defaults to 5s when omitted
})
if err != nil { panic(err) }
defer client.Close()

// Send a custom gauge
err = client.WriteGauge(ctx,
    "custom.googleapis.com/myapp/queue_depth",
    map[string]string{"queue": "emails"},
    42,
)

// Send a cumulative counter (start must be in the past)
err = client.WriteCumulative(ctx,
    "custom.googleapis.com/myapp/processed_total",
    map[string]string{"queue": "emails"},
    startedAt,
    1200,
)
```

### Interface

```go
type Client interface {
    WriteGauge(ctx context.Context, metricType string, labels map[string]string, value float64) error
    WriteCumulative(ctx context.Context, metricType string, labels map[string]string, start time.Time, value float64) error
    Close() error
}
```

### References

- [Cloud Monitoring: custom metrics](https://cloud.google.com/monitoring/custom-metrics)

---

## Authentication

By default every client uses Application Default Credentials, which is **Workload Identity** on GKE. To use a service account key instead, set `CredentialsJSON` in the package's `Cfg`:

```go
cfg := &gcs.Cfg{
    BucketName:      "my-bucket",
    CredentialsJSON: []byte(`{"type": "service_account", ...}`),
}
```

`pubsub.Cfg` also accepts `ImpersonateServiceAccount` (a service account email) to act as another account using short-lived tokens minted from the ambient credentials.
