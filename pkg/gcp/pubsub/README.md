# pubsub

Client for Google Cloud Pub/Sub: publish JSON messages to topics and consume them from subscriptions with a handler.

```go
import "github.com/zarvhq/zarv-go/pkg/gcp/pubsub"
```

## Overview

`pubsub` wraps `cloud.google.com/go/pubsub` behind small interfaces: `Client` creates topics, subscriptions, publishers and subscribers; a `Publisher` marshals any value to JSON and sends it; a `Subscriber` runs your `SubscriberHandler` on every message with configurable concurrency, acknowledging on success and rejecting on error or panic.

A **topic** is where messages are published; one message can reach many subscriptions (like an exchange in RabbitMQ). A **subscription** is a queue of a topic's messages; each subscription gets a copy of every message (like a queue).

```go
client.CreateTopic("orders")
client.CreateSubscription("orders", "email-service-sub")
client.CreateSubscription("orders", "analytics-sub")
client.CreateSubscription("orders", "billing-sub")

publisher.Publish(ctx, order) // reaches all three subscriptions
```

Use it for publish/subscribe with JSON bodies. It is not a general Pub/Sub admin client (no ordering keys, dead-letter setup or schema management). For the other GCP packages and the shared authentication note, see [`pkg/gcp`](../README.md).

## Usage

The smallest complete publisher:

```go
package main

import (
	"context"
	"fmt"

	"github.com/zarvhq/zarv-go/pkg/gcp/pubsub"
)

func main() {
	ctx := context.Background()

	client, err := pubsub.NewClient(ctx, &pubsub.Cfg{ProjectID: "my-project-id"})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	// Create the topic if it does not exist.
	if err := client.CreateTopic("orders"); err != nil {
		panic(err)
	}

	publisher, err := client.NewPublisher("orders")
	if err != nil {
		panic(err)
	}
	defer publisher.Stop()

	messageID, err := publisher.Publish(ctx, map[string]interface{}{
		"order_id": 12345,
		"status":   "pending",
		"amount":   99.99,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Published message: %s\n", messageID)
}
```

Publish with attributes:

```go
messageID, err := publisher.PublishWithAttributes(ctx,
	map[string]string{"data": "value"},
	map[string]string{
		"priority": "high",
		"region":   "us-east1",
	},
)
```

Publish without blocking the request. `PublishAsync` enqueues the message and returns at once; the result (ID or error) arrives in the callback, which may be `nil` for fire-and-forget. It suits latency-sensitive paths such as audit events. Call `Stop()` at shutdown to drain pending messages:

```go
publisher.PublishAsync(ctx,
	map[string]string{"data": "value"},
	nil, // attributes
	func(id string, err error) {
		if err != nil {
			log.Printf("publish failed: %v", err)
			return
		}
		log.Printf("published: %s", id)
	},
)
```

Publish with a publish-only service account. `NewPublisher` checks that the topic exists, which needs the `pubsub.topics.get` permission; an account with only `roles/pubsub.publisher` does not have it, so skip the check when the topic is known to exist:

```go
publisher, err := client.NewPublisher("orders", pubsub.WithoutTopicExistsCheck())
```

Tune batching. Every `Publish` and `PublishAsync` joins the current batch, which is sent when `DelayThreshold` (10ms), `CountThreshold` (100 messages) or `ByteThreshold` (1MB) is reached. Keep one long-lived publisher (not one per message) so many messages become few requests; `Stop()` does the final flush. For high volume, raise the limits with `WithBatchSettings`, which starts from the defaults and changes only what you set. `PublishSettings` is the SDK's type, so import `cloud.google.com/go/pubsub` too (under another name, since the package names collide):

```go
import sdk "cloud.google.com/go/pubsub"

publisher, err := client.NewPublisher("orders",
	pubsub.WithBatchSettings(func(s *sdk.PublishSettings) {
		s.DelayThreshold = 100 * time.Millisecond // wait up to 100ms to form larger batches
		s.CountThreshold = 500                    // or 500 messages
	}),
)
```

Consume messages. Implement `SubscriberHandler` and call `Receive`:

```go
type OrderHandler struct{}

func (h *OrderHandler) HandleMessage(data []byte, attributes map[string]string) error {
	var order map[string]interface{}
	if err := json.Unmarshal(data, &order); err != nil {
		return err
	}

	log.Printf("Processing order: %v", order)
	log.Printf("Attributes: %v", attributes)

	return nil // nil = Ack, error = Nack
}

func main() {
	ctx := context.Background()

	client, err := pubsub.NewClient(ctx, &pubsub.Cfg{ProjectID: "my-project-id"})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	// Create the subscription if it does not exist.
	if err := client.CreateSubscription("orders", "orders-subscription"); err != nil {
		panic(err)
	}

	subscriber, err := client.NewSubscriber("orders-subscription", &OrderHandler{})
	if err != nil {
		panic(err)
	}

	// Blocks; 10 concurrent workers.
	if err := subscriber.Receive(10); err != nil {
		panic(err)
	}
}
```

Receive with a receive-only service account (`roles/pubsub.subscriber` lacks `pubsub.subscriptions.get`), for a subscription provisioned elsewhere:

```go
subscriber, err := client.NewSubscriber("orders-subscription", handler,
	pubsub.WithoutSubscriptionExistsCheck())
```

Shut down gracefully by canceling the context given to `NewClient`:

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

client, _ := pubsub.NewClient(ctx, cfg)
defer client.Close()

subscriber, _ := client.NewSubscriber("subscription-id", handler)

errChan := make(chan error, 1)
go func() {
	errChan <- subscriber.Receive(10)
}()

select {
case <-sigChan:
	log.Println("Shutting down gracefully...")
	cancel() // stop accepting, wait for in-flight messages, return nil

	if err := <-errChan; err != nil {
		log.Printf("Error: %v", err)
	}
	log.Println("Shutdown complete")

case err := <-errChan:
	log.Printf("Subscriber stopped: %v", err)
}
```

## Configuration

`pubsub.Cfg` fields. The package reads no environment variables.

| Name | Meaning | Default |
|---|---|---|
| `ProjectID` | Google Cloud project of the topics and subscriptions. | None (required) |
| `CredentialsJSON` | Service account key JSON. When empty, Application Default Credentials (Workload Identity in GKE) are used. | Empty |
| `ImpersonateServiceAccount` | Service account email to act as, using short-lived tokens minted from the ambient credentials. The ambient identity needs `roles/iam.serviceAccountTokenCreator` on the target, and the target needs `roles/serviceusage.serviceUsageConsumer` on `ProjectID`; the quota project is pinned to `ProjectID`. | Empty |

Options:

| Option | Meaning | Default |
|---|---|---|
| `WithoutTopicExistsCheck()` | `NewPublisher` skips the topic lookup. | Lookup runs |
| `WithBatchSettings(func(*sdk.PublishSettings))` | Mutates a copy of the SDK's default publish settings. | SDK defaults |
| `WithoutSubscriptionExistsCheck()` | `NewSubscriber` skips the subscription lookup. | Lookup runs |

```go
cfg := &pubsub.Cfg{
	ProjectID:       "my-project",
	CredentialsJSON: []byte(`{"type": "service_account", ...}`),
}
```

## API

Full reference: [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/gcp/pubsub).

| Name | What it does |
|---|---|
| `NewClient(ctx, *Cfg) (Client, error)` | Builds the client. The `ctx` is kept; canceling it stops subscribers. |
| `Client.CreateTopic(id)` | Creates the topic if it does not exist. |
| `Client.CreateSubscription(topicID, subID)` | Creates the subscription (60 second ack deadline) if it does not exist. |
| `Client.NewPublisher(topicID, ...PublisherOption)` | Returns a `Publisher` for a topic. |
| `Client.NewSubscriber(subID, handler, ...SubscriberOption)` | Returns a `Subscriber` for a subscription. |
| `Client.Close()` | Closes the client. |
| `Publisher.Publish(ctx, body)` | Marshals `body` to JSON, publishes and waits; returns the message ID. |
| `Publisher.PublishWithAttributes(ctx, body, attrs)` | Same, with message attributes. |
| `Publisher.PublishAsync(ctx, body, attrs, callback)` | Enqueues and returns at once; reports through `callback`. |
| `Publisher.Stop()` | Flushes pending messages and stops the publisher. |
| `Subscriber.Receive(concurrency)` | Blocks, calling the handler on each message. |
| `SubscriberHandler.HandleMessage(data, attrs) error` | Your code; `nil` acks, an error nacks. |
| `WithoutTopicExistsCheck`, `WithBatchSettings`, `WithoutSubscriptionExistsCheck` | Options described above. |

## Behavior

- **Ack and nack.** A handler that returns `nil` acknowledges the message; one that returns an error nacks it and Pub/Sub redelivers it. A panic in the handler is recovered, logged and the message is nacked. Delivery is at least once, so handlers should be idempotent.
- **Handler concurrency.** `HandleMessage` can run concurrently, up to `concurrency` times, so a handler must be safe for concurrent use. `Receive(1)` is sequential, `Receive(10)` runs ten workers, `Receive(100)` high concurrency. `Receive` sets both the maximum outstanding messages and the number of goroutines to `concurrency`; a value of 0 or less returns an error.
- **`Receive` blocks** until the context given to `NewClient` is canceled or a receive error occurs. On cancellation it stops taking new messages, waits for in-flight ones and returns `nil`. On failure it returns `subscription receive error: ...`. Call it only once per subscriber.
- **Publishing** marshals the body with `encoding/json`; a `nil` body, a marshal error or a stopped publisher is an error (`publisher has been stopped`). `Publish` and `PublishWithAttributes` block until the server confirms or `ctx` ends.
- **`PublishAsync` never returns an error.** Validation and marshal errors, like the server result, go to the callback; with a `nil` callback the outcome is dropped. Pending messages are flushed by `Stop()`.
- **Existence checks.** `NewPublisher` and `NewSubscriber` fail with `topic <id> does not exist` / `subscription <id> does not exist` unless the matching `Without...ExistsCheck` option is used. Empty IDs and a nil handler are errors. `CreateTopic` and `CreateSubscription` check first and do nothing when the resource exists; neither creates the topic for a subscription.
- **Thread safety.** `Client` can create many publishers and subscribers; `Publish`, `PublishWithAttributes`, `PublishAsync` and `Stop` are safe for concurrent use.
- **Logging.** The subscriber logs start, stop, handler errors and recovered panics with `slog` (subscription name and message ID, never the body or attributes).
- **Client contexts.** Topic and subscription checks and creation use the context given to `NewClient`, not a per-call one.

## Testing

The package's own tests use the in-memory fake `cloud.google.com/go/pubsub/pstest` through a gRPC connection, with no network or credentials. Do the same, or hide the `Client`, `Publisher` and `Subscriber` interfaces behind your own stubs.
