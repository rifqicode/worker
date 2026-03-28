# Worker Monorepo

This repository contains a distributed background worker system with two main services:
- `worker-controller` (Go): API + orchestration, job/queue persistence, Kafka publisher, and status-update consumer.
- `worker` (Go): Kafka consumer + executor, runs job actions and reports results.

The flow below focuses on how the Worker Controller creates jobs/queues and how Worker executes them.

## Architecture Overview

**Core components**
- API: `worker-controller` (Gin)
- DB: Postgres (jobs + job_queues tables)
- Broker: Kafka (topics by priority + status update topic)
- Executor: `worker` worker pool

**Kafka topics**
- Publish topic (job queues): `jobs.high`, `jobs.normal`, `jobs.low`
- Status update topic: `jobs.status_update`

**Job types**
- `single`: one request -> one queue item; reuses same job for the same `runner` field + priority + topic in the same day.
- `datasource`: one request -> many queue items from datasource payload.

## Job Lifecycle (Worker Controller)

**Single job**
- Creates or reuses a daily job bucket.
- Creates a queue record for the request payload.
- Publishes the queue to Kafka by priority topic.
- Marks queue as `published` and job as `processing`.

**Datasource job**
- Creates a job record and returns immediately.
- Asynchronously fetches datasource data (cursor-based pagination).
- Creates queue rows per record and publishes each to Kafka.
- Marks job `published` after enqueueing.

**Status updates**
- Worker publishes execution result to `jobs.status_update`.
- Worker Controller consumes the topic and updates queue status to `done` or `failed`.
- For datasource jobs, when all queues are done/failed, job status is updated to `done`/`failed`.

## Sequence Diagrams

### Single Job Flow

```plantuml
@startuml
autonumber
actor Client
participant "Worker Controller API" as WC
database "Postgres" as DB
queue "Kafka (jobs.*)" as Kafka
participant "Worker" as Worker

Client -> WC: POST /api/v1/jobs (type=single)
WC -> DB: FindSingleJobForToday
WC -> DB: Create Job (if not exists)
WC -> DB: Create Queue (status=created)
WC -> Kafka: Publish queue message (topic by priority)
WC -> DB: Update Queue (status=published)
WC -> DB: Update Job (status=processing)
WC --> Client: 201 { job_id, resolved_topic }

Kafka -> Worker: Consume queue message
Worker -> Worker: Execute Action (HTTP request)
Worker -> Kafka: Publish status update (jobs.status_update)

Kafka -> WC: Consume status update
WC -> DB: Update Queue (done/failed + result)
WC -> DB: Update Job (if datasource aggregation rules apply)
@enduml
```

### Datasource Job Flow

```plantuml
@startuml
autonumber
actor Client
participant "Worker Controller API" as WC
database "Postgres" as DB
participant "Datasource" as DS
queue "Kafka (jobs.*)" as Kafka
participant "Worker" as Worker

Client -> WC: POST /api/v1/jobs (type=datasource)
WC -> DB: Create Job (status=created)
WC --> Client: 201 { job_id }

WC -> DB: Update Job (status=extracting)
WC -> DS: Fetch page 1
DS --> WC: { data[], next_cursor }
loop while next_cursor exists
	WC -> DS: Fetch next page
	DS --> WC: { data[], next_cursor }
end
WC -> DB: Update Job (status=publishing)
loop for each record
	WC -> DB: Create Queue (status=created)
	WC -> Kafka: Publish queue message
	WC -> DB: Update Queue (status=published)
end
WC -> DB: Update Job (status=published)

Kafka -> Worker: Consume queue message
Worker -> Worker: Execute Action (HTTP request)
Worker -> Kafka: Publish status update (jobs.status_update)
Kafka -> WC: Consume status update
WC -> DB: Update Queue (done/failed + result)
WC -> DB: Update Job when all queues complete
@enduml
```

### Status Update Handling

```plantuml
@startuml
autonumber
participant "Worker" as Worker
queue "Kafka (jobs.status_update)" as Kafka
participant "Worker Controller" as WC
database "Postgres" as DB

Worker -> Kafka: Publish result {queue_id, status, result}
Kafka -> WC: Consume status update
WC -> DB: Load Queue + Job
alt status=success
	WC -> DB: Update Queue status=done
else status=failed
	WC -> DB: Update Queue status=failed
end
opt job type = datasource
	WC -> DB: Compute queue summary
	WC -> DB: Update Job status (done/failed/processing)
end
@enduml
```

### Burst Handling (Many Events)

When a large burst of events arrives, the worker uses a bounded goroutine pool and a buffered channel to apply backpressure. Concurrency is capped by `WORKER_POOL_SIZE`, and short bursts are absorbed by the channel buffer (size 1000).

```plantuml
@startuml
autonumber
actor Producer
queue "Kafka (jobs.*)" as Kafka
participant "Worker (Consumer Loop)" as Loop
queue "Buffered Channel (size=1000)" as Ch
participant "Worker Pool (N goroutines)" as Pool
participant "Executor" as Exec
queue "Kafka (jobs.status_update)" as Status

Producer -> Kafka: Publish many job messages
loop polling interval
	Loop -> Kafka: ReadMessage()
	Loop -> Ch: Enqueue message
end

par Workers in pool
	Pool -> Ch: Dequeue message
	Pool -> Exec: Execute Action (HTTP)
	Exec --> Pool: Result (success/failed)
	Pool -> Status: Publish status update
end

note right of Ch: If burst > channel capacity, ReadMessage blocks until space is available.
note right of Pool: Concurrency is bounded by WORKER_POOL_SIZE.
@enduml
```

## Docker (Single Compose)

This monorepo is configured to run with one root compose file using:
- `postgres`
- `kafka` (Confluent, KRaft mode)
- `migrate-worker-controller` (runs SQL migrations)
- `worker-controller`

### Start all services
```bash
docker compose up --build -d
```

### Watch logs
```bash
docker compose logs -f worker-controller
```

### Check running services
```bash
docker compose ps
```

### Stop services
```bash
docker compose down
```

### Stop and remove volumes
```bash
docker compose down -v
```

## Endpoints
- Worker controller health: `http://localhost:8080/health`
- Worker controller DB health: `http://localhost:8080/health/db`
