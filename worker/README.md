# Worker

Thin Kafka consumer that executes internal actions and reports terminal results back to Worker Controller.

## Run locally

1. Copy env file:

```bash
cp .env.example .env
```

2. Start worker:

```bash
go run ./cmd
```

## Environment Variables

Worker uses values from `internal/config/config.go`.

### Kafka

- `KAFKA_BOOTSTRAP_SERVERS` (default: `localhost:9092`)
- `KAFKA_SUBSCRIBE_TOPICS` (default: `jobs.high,jobs.normal,jobs.low`)
- `KAFKA_USERNAME` (default: empty)
- `KAFKA_PASSWORD` (default: empty)
- `KAFKA_CONSUMER_GROUP_ID` (default: `worker-group`)
- `KAFKA_READ_POOL_INTERVAL_MS` (default: `100`)
- `KAFKA_UPDATE_STATUS_TOPIC` (default: `jobs.status_update`)

### Worker

- `ENVIRONMENT` (default: `development`)
- `WORKER_POOL_SIZE` (default: `50`)

## Notes

- Worker expects action endpoints to return JSON.
- Worker sets request header `Accept: application/json` for action execution requests.
