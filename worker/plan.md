# Worker — Implementation Plan

## Goals
- Consume jobs from Kafka topics and execute them by hitting internal service endpoints.
- Keep worker thin: consume, execute, report result.

## Scope
- Kafka consumer (multi-topic via env)
- Goroutine pool with semaphore pipeline
- Action registry (map `runner` field -> endpoint)
- Hit internal service endpoint per job
- Report result back to Worker Controller (success/fail)
- Graceful shutdown (drain in-flight goroutines on SIGTERM)

## Out Of Scope
- Retry logic (handled by Worker Controller)
- Saga orchestration (handled inside each action service)
- DLQ ownership (handled by Worker Controller)
- Auth service and user service implementation

---

## Assumptions And Decisions

### Topic subscription
- Topics are configured entirely via env (comma-separated list), no hardcoding.

### Message contract
- Worker consumes JSON payload from Kafka with minimum fields:

```json
{
  "job_id": "uuid",
  "runner": "string",
  "data": {}
}
```

- Unknown or empty `runner` is treated as execution failure and reported to Worker Controller.

### Execution model
- At-least-once processing from Kafka consumer group.
- Bounded parallel execution controlled by worker semaphore.
- No in-worker retries.

### Reporting model
- Worker reports one terminal result per consumed message to Worker Controller:
  - `success` with optional result metadata
  - `failed` with reason/error message

### Shutdown policy
- On SIGTERM/SIGINT: stop polling new messages, wait for in-flight jobs with timeout, then exit.

---

## High-Level Architecture

1. Bootstrap config from env.
2. Build action registry from env mapping (`runner_name=URL_PATH_OR_FULL_URL`).
3. Start Kafka consumer subscribed to configured topics.
4. For each message:
   - Validate payload.
   - Acquire semaphore slot.
   - Execute in goroutine with context timeout.
   - Call mapped internal endpoint.
   - Report result to Worker Controller.
   - Commit/ack message after terminal report attempt.
5. Handle OS signals and drain workers gracefully.

---

## Configuration Contract (Env)

```dotenv
# Service
WORKER_SERVICE_NAME=worker-main
WORKER_PORT=8090
WORKER_LOG_LEVEL=info

# Kafka
KAFKA_BROKERS=localhost:9092
KAFKA_GROUP_ID=worker-group-v1
KAFKA_TOPICS=jobs.high,jobs.normal,jobs.low
KAFKA_MIN_BYTES=1
KAFKA_MAX_BYTES=10485760
KAFKA_MAX_WAIT_MS=500
KAFKA_READ_BATCH_TIMEOUT_MS=1000

# Concurrency
WORKER_MAX_WORKERS=20
WORKER_JOB_TIMEOUT_MS=30000
WORKER_SHUTDOWN_TIMEOUT_MS=30000

# Internal action mapping
# Format: <runner>=<url>; separated by comma
WORKER_ACTION_MAP=send_email=http://internal-svc/api/v1/actions/send-email,create_invoice=http://internal-svc/api/v1/actions/create-invoice

# Worker Controller callback
WORKER_CONTROLLER_BASE_URL=http://worker-controller:8080
WORKER_CONTROLLER_REPORT_PATH=/api/v1/internal/jobs/result
WORKER_CONTROLLER_API_KEY=<internal-shared-secret>
WORKER_CONTROLLER_HTTP_TIMEOUT_MS=10000
```

Validation rules:
- `KAFKA_TOPICS`, `KAFKA_BROKERS`, `KAFKA_GROUP_ID`, `WORKER_ACTION_MAP`, and `WORKER_CONTROLLER_BASE_URL` are required.
- `WORKER_MAX_WORKERS` must be `> 0`.
- `WORKER_JOB_TIMEOUT_MS` must be `> 0`.

---

## Internal Data Contracts

### Consumed Kafka message
```json
{
  "job_id": "0195f8f0-...",
  "runner": "send_email",
  "data": {
    "to": "user@example.com",
    "template": "welcome"
  }
}
```

### Action execution request (worker -> internal service)
- `POST <mapped endpoint>`
- Body: raw `data` object from Kafka payload
- Headers:
  - `Content-Type: application/json`
  - `X-Job-ID: <job_id>`
  - `X-Runner-Name: <runner>`

### Result callback request (worker -> Worker Controller)
```json
{
  "job_id": "0195f8f0-...",
  "runner": "send_email",
  "status": "success",
  "error": "",
  "meta": {
    "http_status": 200,
    "duration_ms": 153,
    "topic": "jobs.normal",
    "partition": 0,
    "offset": 3456
  }
}
```

### Required backend addition (Worker Controller)
- Add internal endpoint to receive worker execution result, for example:
  - `POST /api/v1/internal/jobs/result`
- Responsibilities:
  - Validate internal auth (`X-API-Key` or equivalent)
  - Update job and queue status to terminal state
  - Persist error message and execution metadata

---

## Worker Package Design

Suggested structure:

```text
worker/
  cmd/
    main.go
  internal/
    config/
      config.go
    logger/
      logger.go
    model/
      message.go
      result.go
    kafka/
      consumer.go
    action/
      registry.go
      executor.go
    report/
      client.go
    worker/
      pool.go
    app/
      app.go
```

Core responsibilities:
- `config`: parse + validate env.
- `kafka/consumer`: subscribe and read messages.
- `action/registry`: resolve `runner` to endpoint.
- `action/executor`: call endpoint with timeout and capture result.
- `report/client`: send result callback to Worker Controller.
- `worker/pool`: semaphore + waitgroup orchestration.
- `app`: lifecycle wiring + graceful shutdown.

---

## Processing Flow (Detailed)

1. `ReadMessage()` from Kafka.
2. Decode JSON payload.
3. Validate `job_id`, `runner`, and `data`.
4. Resolve runner endpoint in registry.
5. Acquire semaphore slot.
6. Spawn worker goroutine:
   - Execute action HTTP call with timeout.
   - Build terminal result (`success`/`failed`).
   - Send result to Worker Controller callback endpoint.
   - Log structured event with correlation fields.
7. Release semaphore + `WaitGroup.Done()`.
8. On shutdown signal:
   - Stop consumer loop.
   - Wait for workers until timeout.
   - Close Kafka consumer and exit.

Error handling policy:
- Action HTTP non-2xx = `failed`.
- Action timeout/network error = `failed`.
- Unknown runner mapping = `failed`.
- Callback failure:
  - Log as critical and expose metric.
  - Do not add local retry logic in worker (per scope).

---

## Observability

Structured logs per message with:
- `job_id`, `runner`, `topic`, `partition`, `offset`, `duration_ms`, `result_status`

Basic metrics (Prometheus-compatible names recommended):
- `worker_jobs_consumed_total`
- `worker_jobs_success_total`
- `worker_jobs_failed_total`
- `worker_jobs_inflight`
- `worker_action_duration_ms`
- `worker_report_fail_total`

Health endpoints (optional but recommended):
- `GET /health` -> process alive
- `GET /ready` -> kafka connected + config valid

---

## Security

- Internal callback to Worker Controller protected by shared API key or mTLS.
- Never log sensitive payload fields directly; redact known secrets.
- HTTP clients use fixed timeout and restricted redirects.

---

## Delivery Phases

### Phase 1 - Skeleton
- Bootstrap Go worker app with config and logger.
- Add Kafka consumer wiring and topic subscription.

### Phase 2 - Core Execution
- Implement message model + parser.
- Implement action registry and HTTP executor.
- Implement semaphore worker pool.

### Phase 3 - Reporting
- Implement Worker Controller report client.
- Define callback payload and status mapping.

### Phase 4 - Reliability Basics
- Add graceful shutdown and in-flight drain.
- Add structured logs + minimal metrics.

### Phase 5 - Hardening
- Add unit tests for config validation, registry resolution, and executor/report behavior.
- Add integration smoke test against local Kafka + mock HTTP endpoints.

---

## Test Plan

Unit tests:
- Config parse/validate (required vars, invalid numbers, map parser)
- Registry resolve (`found`, `missing`, malformed mapping)
- Executor behavior (2xx, non-2xx, timeout, network error)
- Report client behavior (2xx success, non-2xx fail, timeout)

Integration tests:
- Consume one message and call mapped endpoint.
- Ensure callback is sent exactly once per consumed message path.
- SIGTERM while jobs in-flight waits until done or timeout.

Manual checks:
- Start with 3 topics and verify all are consumed.
- Publish mixed valid/invalid runner messages and verify reporting behavior.

---

## Definition Of Done

- Worker consumes configured Kafka topics from env.
- Worker processes messages in bounded parallel workers.
- Worker resolves action endpoint from `runner` field mapping.
- Worker executes internal endpoint call per message.
- Worker sends terminal result callback to Worker Controller.
- Worker handles SIGTERM gracefully and drains in-flight work.
- Core unit tests pass and basic integration smoke test passes.

---

## Open Items (To Confirm Before Build)

- Final Worker Controller internal callback path and auth mechanism.
- Exact status mapping for job and queue updates on callback.
- Whether Kafka offset commit should happen before or after callback success in your desired consistency model.