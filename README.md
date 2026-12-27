# Balances Worker

> Go worker responsible for processing balance events and projecting the `daily_balances` read model.

## Overview

Balances Worker is a Go-based background service responsible for consuming balance-related events and maintaining the `daily_balances` read model in MySQL.

The project complements the Balances API by moving report/read-model processing away from the synchronous application flow and into a dedicated worker. In CQRS terms, the API owns the write model and serves daily balance queries, while the worker builds the `daily_balances` read model consumed by those queries.

This separation allows the processing workload to evolve independently from the API responsible for balance operations.

## Architecture

```text
                  ┌───────────────────┐
                  │    Balances API   │
                  └─────────┬─────────┘
                            │ events
                            ▼
                  ┌───────────────────┐
                  │ balances-sns-topic│
                  └─────────┬─────────┘
                            │ subscription
                            ▼
                  ┌───────────────────┐
                  │ balances-sqs-queue│
                  │  (+ DLQ, redrive) │
                  └─────────┬─────────┘
                            │ SNS Notification envelope
                            ▼
                  ┌───────────────────┐
                  │  Balances Worker  │
                  │                   │
                  │        Go         │
                  └─────────┬─────────┘
                            │ project read model
                            ▼
                  ┌───────────────────┐
                  │ MySQL             │
                  │ daily_balances    │
                  └─────────┬─────────┘
                            │ read by
                            ▼
                  ┌───────────────────┐
                  │  Balances API     │
                  │ GET /v1/balances/ │
                  │      daily        │
                  └───────────────────┘
```

The worker is intentionally isolated from the API layer so that balance-event processing and read-model projection can run independently.

## Responsibilities

The main responsibility of the worker is to process balance events and maintain the daily balance read model.

The service is responsible for:

- Consuming balance events from `balances-sqs-queue`
- Processing the SNS notification envelope and supported event types
- Projecting daily balance records into the `daily_balances` table
- Isolating read-model processing from the API lifecycle
- Exposing only a local health probe (`GET /`)

## Why a Worker?

Generating read models can involve processing multiple events and records and does not necessarily need to happen during an HTTP request.

Moving this workload to a background worker provides a clear separation between:

```text
Synchronous API Operations
            │
            ▼
       Balances API
            │
            │
            ▼
   Asynchronous Processing
            │
            ▼
     Balances Worker
            │
            ▼
  daily_balances read model
```

This architecture allows the API and reporting workload to scale independently.

## Project Structure

```text
balances-worker/
│
├── api/
│   └── openapi.yaml              # HTTP contract for the health probe
│
├── cmd/
│   └── main.go                   # composition root
│
├── config/
│   └── config.go                 # environment-backed configuration
│
├── docs/
│   └── specs/                    # reverse-engineered SDD specs 001-008
│
├── internal/
│   ├── core/daily/
│   │   ├── domain/               # Balance, Event, daily rules
│   │   ├── application/          # projection use case
│   │   └── ports/                # ports and generated mocks
│   └── adapters/
│       ├── inbound/sqs/          # SNS-envelope SQS consumer
│       ├── inbound/http/         # local health endpoint
│       └── outbound/mysql/       # daily balance repository
│
├── scripts/
│   ├── check-architecture.sh     # make arch-check
│   ├── docker/                   # Dockerfile and LocalStack init/event
│   ├── k8s/                      # Deployment, Service, ConfigMap
│   ├── sql/                      # schema and migrations
│   └── terraform/                # reference for real AWS
│
├── .github/workflows/ci.yml      # tests and image publishing
├── docker-compose.yaml
├── Makefile
├── go.mod
└── README.md
```

### `api/`

Contains the OpenAPI contract for the worker's only HTTP route, the local health probe `GET /`.

### `config/`

Contains configuration required by the worker.

### `internal/core/daily/`

Contains the business rules and the driving/driven ports. The core does not import adapters, cloud SDKs or `database/sql`.

### `internal/adapters/`

Contains the inbound adapters (SQS consumer and HTTP health) and the outbound MySQL repository. The composition root is `cmd/main.go`.

### `scripts/`

Contains infrastructure and deployment resources used to build, test and run the worker, including Docker Compose, LocalStack initialization, Kubernetes manifests, SQL schema and the reference Terraform configuration.

### `docs/`

Contains the reverse-engineered SDD specs (`docs/specs/`) with the current layout and historical baseline notes.

## Processing Model

The worker follows a background-processing model:

```text
            Event
              │
              ▼
      ┌───────────────┐
      │    Worker     │
      └───────┬───────┘
              │
              ▼
      Process Balance
          Events
              │
              ▼
       Aggregate Data
              │
              ▼
      Project daily_balances
         Read Model
```

This model separates event ingestion from read-model projection and allows processing to happen independently of the API request lifecycle.

## UUID contract

Events published by `balances-api` carry `event_data.account_id` as a canonical UUID string (`8-4-4-4-12`, case-insensitive on input and normalized to lowercase). The worker validates and normalizes `account_id` before projecting `daily_balances.account_id VARCHAR(36)`; events with missing, malformed, numeric, or nil UUID `account_id` are treated as invalid and do not generate a projection. The local seed uses account `00000000-0000-4000-8000-000000000001` / `org-1`; see `scripts/sql/init.sql`. The service version remains `v2.1.0`.

## Query API

The daily balance query endpoint moved to the Balances API so the worker only owns background processing. The read model query is now served at `/balances-api/v1/balances/daily` through Kong; see the Balances API OpenAPI contract for parameters, response shape, gap-filling behavior and error codes.

The worker keeps only its local health probe (`GET /`). It does not expose a business HTTP API and is not routed by Kong.

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Worker implementation |
| Echo | Local health HTTP server |
| Amazon SQS | Asynchronous message consumption (with DLQ/redrive) |
| Amazon SNS | Event topic and notification envelope |
| MySQL | `daily_balances` read-model persistence |
| shopspring/decimal | Decimal-safe balance arithmetic |
| core-sdk | Shared AWS config, SQS consumer and logging/tracing components |
| OpenTelemetry | Traces, metrics and structured logs |
| Prometheus / Zipkin | Local metrics and trace visualization |
| Docker / Docker Compose | Containerization and standalone local stack |
| LocalStack | Local AWS environment |
| Kubernetes / Minikube | Cluster deployment |
| Terraform | Infrastructure as Code reference |
| Testify / GoMock | Unit tests and fakes |
| GitHub Actions | CI tests and Docker Hub image publishing |

## Engineering Concepts

This project demonstrates practical backend engineering concepts including:

- Go backend development
- Background processing and worker-based architecture
- Event-driven architecture with SNS fan-out and SQS consumption
- CQRS read-model projection
- Hexagonal architecture (ports and adapters) enforced by `make arch-check`
- Asynchronous processing
- Separation of concerns and service isolation
- Decimal-safe financial calculations
- Observability: traces, metrics and structured logs
- Health checks, graceful shutdown and containerization
- CI/CD image publishing and semantic versioning

## Relationship with Balances API

Balances Worker is designed as a companion service to the Balances API.

```text
                  ┌───────────────────┐
                  │    Balances API   │
                  │                   │
                  │ Balance Operations│
                  └─────────┬─────────┘
                            │
                         Events
                            │
                            ▼
                  ┌───────────────────┐
                  │  Balances Worker  │
                  │                   │
                  │ Event Processing  │
                  │       +           │
                  │ daily_balances    │
                  │ Read Model        │
                  └───────────────────┘
```

The separation allows the API to focus on balance operations while the worker projects the `daily_balances` read model queried by the API.

## Local Development

### Requirements

- Go
- Docker
- Make

### Clone

```bash
git clone https://github.com/clodoaldomarques/balances-worker.git
cd balances-worker
```

### Install dependencies

```bash
go mod download
```

### Run tests

```bash
go test ./...
```

### Build

```bash
go build ./...
```

### Run

```bash
cp .env.example .env
make run
```

## Docker Compose

The worker and its local dependencies can be started with Docker Compose:

```bash
cp .env.example .env
make up
```

This starts MySQL, LocalStack (SQS queue + DLQ, SNS topic and subscription) and the worker:

| Service | URL |
|---|---|
| Balances Worker (health) | http://localhost:5000 |
| MySQL | localhost:3306 |
| LocalStack | http://localhost:4566 |

The queue and topic are provisioned by `scripts/docker/localstack/init.sh` through the LocalStack `ready.d` hook, and the schema by `scripts/sql/init.sql`, so Docker mode does not need Terraform. The worker is built as `clodoaldomarques/balances-worker:local`.

To simulate an event published by the API:

```bash
make send-event
```

The worker consumes the SNS-wrapped message from `balances-sqs-queue`, projects the daily balance into MySQL and exposes its health check on `GET /`. Use `make down` to stop everything and delete the volumes.

## Kubernetes (local cluster)

The worker has its own manifests under `scripts/k8s/`:

```bash
make apply     # Deployment + Service + ConfigMap
make destroy
make restart
```

The `infra-local` repository provisions MySQL, LocalStack, the secrets and the Kong gateway. After `make apps` there, the worker runs as `balances-worker:5000` (ClusterIP) for background processing; its health probe stays local and it has no Kong route. Daily balance queries are served by the Balances API through Kong at `/balances-api/v1/balances/daily`.

## Versioning

This repository follows Semantic Versioning. The first public release was `v1.0.0`; `v1.1.0` added the continuous balance series. The current release is `v2.1.0`, which aligns the worker with the SNS-wrapped account and entry events (`program_id` on account events, `correlation_id` and `processing_code` on entries). Tag pushes build and publish the image `clodoaldomarques/balances-worker:<version>`. The OpenAPI contract in `api/openapi.yaml` uses the same version.

## Design Principles

The project follows several principles commonly used in distributed backend systems:

- **Single responsibility** — read-model projection is isolated in a dedicated service.
- **Asynchronous execution** — background workloads do not need to block API requests.
- **Service isolation** — projection concerns are separated from balance operations.
- **CQRS** — the API owns the write model and serves queries; the worker projects the daily balance read model.
- **Scalability** — worker instances can potentially be scaled independently from the API.
- **Maintainability** — worker-specific logic remains isolated from other services.

## Project Status

This project is part of my Go backend engineering portfolio and demonstrates the implementation of a dedicated worker for asynchronous balance-event processing and daily balance read-model projection.

The project is intended primarily as an engineering study and portfolio project.

## Author

**Clodoaldo Marques**

Backend Software Engineer focused on Go, Microservices, Distributed Systems and Cloud-Native architectures.

- GitHub: https://github.com/clodoaldomarques
- LinkedIn: https://www.linkedin.com/in/clodoaldomarques/