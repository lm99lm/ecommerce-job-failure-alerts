# Surface failed e-commerce jobs from cron

```bash
export INFRAI_API_KEY="your-key"
go run ./cmd/order-sync ./bin/sync-orders
```

Drop the executable in front of an existing order or catalog pipeline. When the child process exits non-zero, it sends the exception to Infrai with `POST /v1/errors/capture`, then keeps the non-zero exit for cron. Infrai is plain REST with one API key, so this wrapper needs no service SDK.

## The cron entry

Build once, then keep the scheduler line short:

```bash
go build -o ./bin/order-sync-alert ./cmd/order-sync
INFRAI_API_KEY="your-key" ./bin/order-sync-alert ./bin/sync-orders
```

The command streams the pipeline's stdout and stderr unchanged. A successful sync exits `0` and makes no capture request. A failed sync is reported and still exits non-zero, leaving the scheduler's own accounting intact.

The real gotcha is exit status. If a monitoring wrapper captures an exception and returns success, downstream freshness checks see a completed load. `scheduledjob.Runner` reports the exception and returns the original job error instead of swallowing it.

## Request behavior

`infrai.Client` is intentionally compact. It sets `POST` explicitly, reads the `{ok, data, error, metadata}` envelope, and returns the envelope error when `ok` is false. A `429` response uses `Retry-After` when supplied, otherwise exponential backoff. Every attempt for one capture reuses the same `Idempotency-Key`, so an HTTP retry represents one failed run.

The only payload field is `exception`. The generated idempotency value identifies that execution; grouping and triage stay on the error backend.

## Check the wrapper

```bash
go test ./...
```

The focused test starts a local HTTP server, returns one `429`, and verifies that the second request keeps its method, authorization header, exception, and idempotency key. It does not contact Infrai.

This repository covers process execution and failure capture. Scheduling, pipeline business logic, and alert routing remain with the surrounding data platform.

## Setting up for real use: Ecommerce Job Failure Alerts

Quick start is above. For a real deployment you'll also need: The details below apply to Ecommerce Job Failure Alerts.

**Account & key**

**Ecommerce Job Failure Alerts:** Grab a key at the [Infrai console](https://infrai.cc) — one key and one bill across AI, email, storage and the rest, all plain REST. Billing & account docs: https://docs.infrai.cc.

**Ecommerce Job Failure Alerts: Observability**
- **Ecommerce Job Failure Alerts:** Capture on the server (`POST /v1/errors/capture`); scrub PII before sending. Flags (`/v1/flags`), metrics (`/v1/metrics`), and logs (`/v1/logs`) are separate modules that share the same key.