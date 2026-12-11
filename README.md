# Balances Worker

> Go worker responsible for processing balance events and generating daily balance reports.

## Overview

Balances Worker is a Go-based background service responsible for processing balance-related events, generating the daily balance report and exposing a read-only query API over the daily balances.

The project complements the Balances API by moving report processing away from the synchronous application flow and into a dedicated worker.

This separation allows the processing workload to evolve independently from the API responsible for balance operations. In CQRS terms, the API is the command side, while the worker builds and serves the read model (`daily_balances`).

## Architecture

```text
                  ┌───────────────────┐
                  │    Balances API   │
                  └─────────┬─────────┘
                            │
                            │ Balance Events
                            ▼
                  ┌───────────────────┐
                  │   Event Source    │
                  └─────────┬─────────┘
                            │
                            │
                            ▼
                  ┌───────────────────┐
                  │  Balances Worker  │
                  │                   │
                  │        Go         │
                  └─────────┬─────────┘
                            │
                            │ Process
                            ▼
                  ┌───────────────────┐
                  │ Daily Balance     │
                  │     Report        │
                  └───────────────────┘
```

The worker is intentionally isolated from the API layer so that balance-report processing can run independently.

## Responsibilities

The main responsibility of the worker is to process balance events and generate the daily balance report.

The service is responsible for:

- Processing balance-related events
- Executing background processing
- Generating the daily balance report
- Exposing daily balance queries over HTTP
- Isolating report processing from the API lifecycle

## Why a Worker?

Generating reports can involve processing multiple events and records and does not necessarily need to happen during an HTTP request.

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
    Daily Balance Report
```

This architecture allows the API and reporting workload to scale independently.

## Project Structure

```text
balances-worker/
│
├── api/
│   └── openapi.yaml              # health + consulta de saldos diários
│
├── cmd/
│   └── main.go                   # composition root
│
├── config/
│   └── Application configuration
│
├── internal/
│   ├── core/daily/
│   │   ├── domain/               # Balance, Event, regras de cálculo
│   │   ├── application/          # projeção + consulta
│   │   └── ports/                # portas e mocks
│   └── adapters/
│       ├── inbound/sqs/          # consumer de eventos
│       ├── inbound/http/         # health + API de consulta
│       └── outbound/mysql/       # repositório de saldos
│
├── scripts/
│   └── docker/                   # imagens e LocalStack
│
├── .gitignore
├── go.mod
└── README.md
```

### `config/`

Contains configuration required by the worker.

### `internal/core/daily/`

Contains the business rules and the driving/driven ports. The core does not import adapters, cloud SDKs or `database/sql`.

### `internal/adapters/`

Contains the inbound adapters (SQS consumer and HTTP API) and the outbound MySQL repository. The composition root is `cmd/main.go`.

### `scripts/docker/`

Contains Docker-related resources used to build or run the worker.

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
      Generate Daily
          Report
```

This model separates event ingestion from report generation and allows processing to happen independently of the API request lifecycle.

## Query API (read model)

The worker also serves the daily balance read model over HTTP. The route is published by the Kong gateway, which validates the JWT and injects the trusted tenant:

```http
GET /balances-worker/v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-05
Authorization: Bearer <jwt>
```

Direct calls to the worker (Docker Compose or local run) must send the tenant explicitly:

```http
GET /v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-05
x-tenant: TN-Test
```

Example response:

```json
{
  "data": [
    {
      "date": "2024-12-01",
      "account_id": 1234,
      "org_id": "TN-Test",
      "balances": {
        "available_balance": "120.75",
        "available_savings": "30",
        "hold_funds": "5"
      },
      "version": 2
    }
  ]
}
```

The endpoint is read-only, returns the period in ascending date order, and serializes decimal values as strings. The series is continuous: days without a stored balance repeat the previous balance and `version`, so a consumer never sees a hole caused only by the absence of an event.

If the account has a balance before `from`, that balance is the seed and the series starts at `from`. This also means a period with no stored rows returns the carried balance for every day instead of `[]`. Without a previous balance, the series starts at the first stored day and earlier days are not synthesized.

For example, with a balance on `2026-11-01` and rows on `2026-12-05` and `2026-12-09`, a query from `2026-12-01` to `2026-12-10` returns `01`–`04` with the balance of `11-01`, `05`–`08` with the balance of `05`, then `09`–`10` with the balance of `09`. Without the `11-01` balance, the same query starts at `05`.

`org_id` comes exclusively from `x-tenant`; the query parameter is ignored, so a caller cannot select another tenant. Errors use the same envelope as the Balances API:

| Status | Code | When |
|---|---|---|
| `400` | `ERR0001` | `account_id` is not numeric |
| `400` | `ERR0002` | missing/invalid parameter or inverted period |
| `401` | `ERR0004` | missing `x-tenant` |
| `403` | `ERR0005` | tenant does not own the resource |
| `404`/`405` | `ERR0006` | unknown route or method |
| `500` | `ERR0003` | unexpected server-side failure |

> **Security note**: `x-tenant` is only trustworthy behind the Kong gateway, which removes client-supplied identity headers and injects the tenant from the validated JWT. Keep the worker Service as `ClusterIP` (or restrict the local port) so direct callers cannot forge the header. The local Kong uses a shared HS256 secret for demo tenants; do not reuse it in production.

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Worker implementation |
| Docker | Containerization |

## Engineering Concepts

This project demonstrates practical backend engineering concepts including:

- Go backend development
- Background processing
- Worker-based architecture
- Asynchronous processing
- Event-driven architecture
- Separation of concerns
- Service isolation
- Containerization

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
                  │ Event Processing   │
                  │       +           │
                  │ Report Generation  │
                  └───────────────────┘
```

The separation allows the API to focus on balance operations while the worker handles background reporting workloads.

## Local Development

### Requirements

- Go
- Docker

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
| Balances Worker | http://localhost:5000 |
| Daily balances query | http://localhost:5000/v1/balances/daily (requires `x-tenant`) |
| MySQL | localhost:3306 |
| LocalStack | http://localhost:4566 |

The queue and topic are provisioned by `scripts/docker/localstack/init.sh` through the LocalStack `ready.d` hook, and the schema by `scripts/sql/init.sql`, so Docker mode does not need Terraform.

To simulate an event published by the API:

```bash
make send-event
```

The worker consumes the message from `balances-sqs-queue` and writes the daily balance to MySQL. Use `make down` to stop everything and delete the volumes.

## Kubernetes (local cluster)

The worker has its own manifests under `scripts/k8s/`:

```bash
make apply     # Deployment + Service + ConfigMap
make destroy
make restart
```

The `infra-local` repository provisions MySQL, LocalStack, the secrets and the Kong gateway. After `make apps` there, the worker runs as `balances-worker:5000` (ClusterIP) and is reachable only through Kong:

```http
GET http://<minikube-ip>:30080/balances-worker/v1/balances/daily?...
Authorization: Bearer <jwt>
```

The Kong route is secured with the `jwt` plugin and the `request-transformer` plugin, which strips client identity headers and injects `x-tenant` from the authenticated consumer.

## Versioning

This repository follows Semantic Versioning. The first public release was `v1.0.0`; the current release is `v1.1.0`, which adds the continuous balance series (gap filling and carry-over from the last balance before the period). Tag pushes build and publish the image `clodoaldomarques/balances-worker:<version>`. The OpenAPI contract in `api/openapi.yaml` uses the same version.

## Design Principles

The project follows several principles commonly used in distributed backend systems:

- **Single responsibility** — report processing is isolated in a dedicated service.
- **Asynchronous execution** — background workloads do not need to block API requests.
- **Service isolation** — reporting concerns are separated from balance operations.
- **CQRS** — the API owns the write model; the worker projects and serves the daily balance read model.
- **Scalability** — worker instances can potentially be scaled independently from the API.
- **Maintainability** — worker-specific logic remains isolated from other services.

## Project Status

This project is part of my Go backend engineering portfolio and demonstrates the implementation of a dedicated worker for asynchronous balance-event processing, daily reporting and read-model queries.

The project is intended primarily as an engineering study and portfolio project.

## Author

**Clodoaldo Marques**

Backend Software Engineer focused on Go, Microservices, Distributed Systems and Cloud-Native architectures.

- GitHub: https://github.com/clodoaldomarques
- LinkedIn: https://www.linkedin.com/in/clodoaldomarques/