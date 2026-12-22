# GCP packages

Clients for Google Cloud Platform services. Each package has its own README with usage, configuration and behavior; the cross-cutting guide is [docs/gcp.md](../../docs/gcp.md).

| Package | Import path | Purpose | README |
|---|---|---|---|
| `gcs` | `github.com/zarvhq/zarv-go/pkg/gcp/gcs` | Cloud Storage objects and signed URLs. | [gcs](gcs/README.md) |
| `documentai` | `github.com/zarvhq/zarv-go/pkg/gcp/documentai` | Document AI processing of a document. | [documentai](documentai/README.md) |
| `pubsub` | `github.com/zarvhq/zarv-go/pkg/gcp/pubsub` | Pub/Sub topics, publishers and subscribers. | [pubsub](pubsub/README.md) |
| `metrics` | `github.com/zarvhq/zarv-go/pkg/gcp/metrics` | Custom metrics in Cloud Monitoring. | [metrics](metrics/README.md) |

## Authentication

By default every client uses Application Default Credentials, which is **Workload Identity** on GKE: no key file is needed. To use a service account key instead, set `CredentialsJSON` in the package's `Cfg`. `pubsub` can also impersonate a service account with `ImpersonateServiceAccount`.
