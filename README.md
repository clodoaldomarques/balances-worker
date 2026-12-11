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

The worker also serves the daily balance read model over HTTP:

```http
GET /v1/balances/daily?account_id=1234&org_id=TN-Test&from=2024-12-01&to=2024-12-05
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

The endpoint is read-only, returns the period in ascending date order, and serializes decimal values as strings. Errors use the same envelope as the Balances API: `ERR0001`/`ERR0002` for `400` and `ERR0003` for `500`.

> **Security note**: this pilot endpoint has no authentication and takes `org_id` explicitly. Keep it on the internal network or behind the gateway until tenant authentication is added (spec 007).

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
| Daily balances query | http://localhost:5000/v1/balances/daily |
| MySQL | localhost:3306 |
| LocalStack | http://localhost:4566 |

The queue and topic are provisioned by `scripts/docker/localstack/init.sh` through the LocalStack `ready.d` hook, and the schema by `scripts/sql/init.sql`, so Docker mode does not need Terraform.

To simulate an event published by the API:

```bash
make send-event
```

The worker consumes the message from `balances-sqs-queue` and writes the daily balance to MySQL. Use `make down` to stop everything and delete the volumes.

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