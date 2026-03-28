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
![Single Job Flow](https://img.plantuml.biz/plantuml/png/TLDDRnGn3BtdLrXxcWNQfHnNAcexfUBZmA9kjSTLPk8TGhDnI9ogAyH_nvDGTKhfBRAVxVUUdRF4EdBUEwKpay_x3gFIFLE4rbdqh8BaRM-3zWop3SLRb1HvZkISFCzNdsQW4snQPJJhJYU4sOeI3n5JoLnUg9yPiuI_wDsjXkO7TUdurRmaI-X_CshJybIgKe6Zzp9c2QklrsjOw60NToUBiHaqV0XucgmV7CxLfXsHbnTBkBBUN9VeP-gkAAx9wCCatqRKZ219QEmEF37WlKsSviz1tug6HlpYd4xx4ZGFk293cENEsVGTgjuzfgG7gM4AjeVk025QYfOFq_OtmJnl7sgZnm4JP67xW8lKonIHM862h5ujuTtR4_W5Oi_McZSWoo1tXsPRkVnMgYvZjBIOl1oNcl8Udv9NVpS-mNsunpuBZ_EUBNbeFgxNA-alPOdd4_m_dbJ6aAk8UWGrjgsn-PHJ-yZdIU6BnXdokDXfwz30wr5kTloIURBgyLOJvTWZw45ETT15JCmE4-WGdEpe3BsHd_47)


### Datasource Job Flow
![Datasource Job Flow](https://img.plantuml.biz/plantuml/png/ZPF9Rjim48RFuLCCVBAwEUvHG88aSeikXpgm2n-2mg34iQs68XakZOCWxvuXQJXUWY8tWVFFFzyikd2UMnywoNZmMeMkHijuuxM5IhQeF3CKRvlMSEMXDzFs5YcabRTQIlgy77_l0NSmgvZWdjVS8VJ6slcbHPSYewjzZn79d0wsmHoUiBk0WR9-yiKjX_vVNRjFxueKJ4-l8UIQwPEnJ0eVpucYXF6loHG6tBI3VyD1D8E-Vp1u9hPr2pQhedfqLK9baNk47xg6Fit21tVMf2UHLIJBzYLyFXt28v3Zl1Nmn7PCVXjnQ89hRscEhLfkgqrA-8g-MO7XIuGX6qsIVMH-X4Xty-S3A4gSDy4wsi0JareRk5-r4lS2k6wTT-paq3XgaZixUOCvAl7_7aoePUjMgOT4ieYrEHMos6WhjW0lSxnEgpoQv4QOraaRohwGzzwXSmdvY6NVR4CJxTvA7hKidrMSHJgNCbwl2nqUbD-SzexkongRGCQNj4QjeFzjEXrJvvJcVB6ZF-Wg8q38LFcSyziylnKxIDKBpbxUSNkROGYjSB3WT142tXED2z8Nhm_ZVeKAk9IvKGUDxen4yhwW-T4l_mm0)

### Status Update Handling Flow
![Status Update Handling](https://img.plantuml.biz/plantuml/png/XLAnJiCm49tnLvmojQBGlL9HrNG2XZAWZjKbkPPG9pO-tr0X_fsBdG939HRBkdlltNjdhpXYYD9PWn9TBrr5mNWjjNNhiOzGx5muKIW06VBLV0W9GV64XnF2vDrLVAygKNWlli58qmHExMjIKBe-1cVjHRKqoi8AMKMtZkCn4AVEPctCoBbxo88Bs4fbMtu31OcDy9dSxDjc1jd4REnycMnGcRjoCGnbwMW4GNPgTkNGtwmNyEomWPUKx1OUNMLGnJDuoLBNn6nkVk6lYJyIHbZZUZ9a-QTmmDPIynzjH57V6ESZw3uXdZt14eQri9DGqr-DqdLUL2G_WuRgC9ol3D4GbxIJmTey3vhxu8OqRN-Sfg4hFVG3V0C0)

### Burst Handling (Many Events) Flow

When a large burst of events arrives, the worker uses a bounded goroutine pool and a buffered channel to apply backpressure. Concurrency is capped by `WORKER_POOL_SIZE`, and short bursts are absorbed by the channel buffer (size 1000).

![Burst Handling](https://img.plantuml.biz/plantuml/png/RL9TJ-Cm47p6lsBLf_G4fVTQwH1GAe7Whb51GkAbsZYRnjInWp_GzNxzhUD20V5cxywCPzPxxWEw43ijC0PhObUH4oY3TL0wMqV9rvT8aM1qYyqMeNYsbP_y68y0FGmbqRE2agf74s3qQDsM71HpQtpi-7HdRP_HwVGcTXcRXXpLC6_H6D9GUFMFVlsSJgSPF6-_rIsjPUmVs5XdOr26V8Qd-cV2uYz9ZkI6ThfybuFJX-ZNiQynK5Qw7qf2lCM7axESSmPbhBJoBNHeTi1ywCXxt90NcgD1RxLMPWFA17AlgCLHIlo1loAiVsTACJvqv-qC5YQxsoiAChL8UI3dzYpA-fpnQ9Z0ddL5drdlpPHt1da411SoA6kWk7vuAFdTL8OJHYLqSkMZ3lm1KKhMEMrGQQh71x4yaKFyF3J8GyjEZULddDgq0MmpMBjfe8hE1pW3kVzYYJrA5NR77mS1bRPoosecA0sU4GJA0xwo2wmqJRvePy-yNJ8wHqRk4hgoqTIyJDKE7fUhsyLgNIwNT-lxcwV5H9opGrxm_m00)
