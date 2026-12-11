# Especificações do Balances Worker

Specs geradas por **engenharia reversa** do código em `main` (baseline `699bbe8`, "inicializando o worker"). As specs `001`-`004` descrevem o comportamento **atual do baseline**; a `005` é prescritiva e foi **implementada em 2026-11-22** (Fases 0, 1, 2, 3 e 5; Fase 4 diferida); a `006` implementa a consulta de saldo por período, a `007` expõe essa consulta via HTTP e a `008` adiciona autenticação por tenant, publicação no Kong e a release `v1.0.0`, todas em **2026-12-10**. A `007` evoluiu para a release `v1.1.0`, com série contínua e saldo anterior como semente.

> **Commit de referência do baseline**: `699bbe8`. A spec 005 foi executada na branch `005-hexagonal-adapters`, em quatro commits de fase (`d0f4f9b`, `8cbc249`, `7bda8b6`, `ee49622`). O import do logger `core-sdk/pkg/zap/logger`, antes WIP, está versionado no primeiro desses commits.

## Estrutura

| Arquivo | Conteúdo |
|---|---|
| `constitution.md` | Regra de dependência hexagonal adotada, portas, composição e desvios registrados. |
| `platform.md` | Contexto técnico: stack, variáveis de ambiente, contrato de eventos, MySQL, Dockerfile e verificação. |
| `001-processamento-de-eventos/` | Consumo SQS, despacho por `event_type`, cálculo do saldo diário e persistência MySQL. |
| `002-api-de-health/` | Única rota HTTP `GET /` e suas lacunas de prontidão. |
| `003-configuracao-e-infraestrutura/` | Env, singleton de config, Dockerfile, diretórios de infra, dependências e comandos. |
| `004-observabilidade-e-shutdown/` | Logs estruturados, ausência de correlação/spans e ciclo de vida incompleto. |
| `005-hexagonal-adapters/` | Spec prescritiva executada: `spec.md`, `plan.md`, `tasks.md` e `decisions.md`. Layout vigente: `internal/core/**` e `internal/adapters/**`. |
| `006-consulta-saldo-por-periodo/` | Spec prescritiva executada: porta de consulta, normalização do período, SQL no adapter MySQL e testes. |
| `007-api-consulta-saldo-por-periodo/` | Spec prescritiva executada: adaptador HTTP `GET /v1/balances/daily`, DTO, erros e OpenAPI. |
| `008-seguranca-e-exposicao-da-api/` | Spec prescritiva executada: tenant via `x-tenant`, rota no Kong, manifests Kubernetes e release `v1.0.0`. |
| [`api/openapi.yaml`](../../api/openapi.yaml) | Contrato HTTP de health e da consulta de saldos diários. |

As specs `001`-`004` mantêm os caminhos históricos como evidência `AS-IS`. Para o layout vigente, use a tabela abaixo, a spec 005 e a [`constitution.md`](constitution.md).

Cada funcionalidade segue o formato Spec Kit:

- `spec.md` — cenários de usuário, requisitos funcionais (FR), entidades e critérios de sucesso (SC).
- `plan.md` — decisões técnicas, estrutura de arquivos e riscos.
- `tasks.md` — sequência de implementação, com marcos verificáveis.

## Convenção das tarefas

- `[x]` = implementado e verificável no código.
- `[ ]` = trabalho diferido (atualmente apenas a Fase 4 da spec 005).
- `USn` vincula a tarefa a uma história de usuário; `Tnnn` é o marco sequencial; `BW-nnn` é a evidência concreta neste repo.
- `FR-nnn` são requisitos funcionais e `SC-nnn`, critérios de sucesso. A numeração **reinicia em cada spec**; apenas a 005 usa os IDs canônicos da família.
- `AS-IS` identifica comportamento verificado no código em `699bbe8`; desvios e bugs conhecidos são registrados como **comportamento atual congelado**, não corrigidos nestas specs.

## Migração para o layout hexagonal

| Caminho histórico (`699bbe8`) | Caminho atual (spec 005) |
|---|---|
| `internal/worker/domain/daily/{balance,events}.go` | `internal/core/daily/domain/` |
| `internal/worker/domain/daily/service.go` | `internal/core/daily/application/service.go` |
| `internal/worker/domain/daily/interfaces.go` | `internal/core/daily/ports/outbound.go` |
| `internal/worker/domain/daily/mock.go` | `internal/core/daily/ports/mock.go` |
| `internal/worker/application/consumer/interfaces.go` | `internal/core/daily/ports/inbound.go` |
| `internal/worker/application/consumer/service.go` | `internal/adapters/inbound/sqs/consumer.go` |
| `internal/worker/infra/sqs/` | `internal/adapters/inbound/sqs/` |
| `internal/worker/infra/database/mysqldb/` | `internal/adapters/outbound/mysql/` |
| `internal/worker/infra/rest/server/` | `internal/adapters/inbound/http/server/` |
| `cmd/` (vazio) | `cmd/main.go` |

## Rastreabilidade código → spec

| Código-fonte | Spec |
|---|---|
| `internal/adapters/inbound/sqs/{service,config,consumer}.go`, `internal/core/daily/application/service.go` | 001 (consumo e despacho), 004 (logs) |
| `internal/core/daily/domain/{events,balance}.go` | 001 (regra de saldo diário) |
| `internal/adapters/outbound/mysql/` | 001 (persistência), 004 (logs), 003 (conexão), 006 (consulta por período) |
| `internal/adapters/inbound/http/server/server.go` | 002 (health), 007 (rota de consulta), 008 (tenant/erros) |
| `internal/adapters/inbound/http/daily/` | 007 (adaptador HTTP de consulta) |
| `config/config.go` | 003 |
| `internal/core/daily/ports/inbound.go`, `internal/core/daily/application/service.go` (consulta) | 006 |
| `scripts/docker/Dockerfile`, `scripts/{k8s,sql,terraform}/`, `go.mod`, `go.sum`, `Makefile` | 003, 005 |
| `go:generate`, `internal/core/daily/ports/mock.go`, `*_test.go` | 001, 003, 005, 006 |

## Estado verificável

`go build ./...`, `go test ./...`, `go vet ./...` e `make arch-check` passam. A guarda arquitetural falha com arquivo e linha quando um import proibido é introduzido artificialmente (SC-007). Detalhes das verificações em [`005-hexagonal-adapters/spec.md`](005-hexagonal-adapters/spec.md#implementação).

A consulta por período da spec 006 tem testes determinísticos com fake in-memory (core) e `go-sqlmock` (adapter MySQL), sem depender de banco real. A borda HTTP da spec 007 tem testes de handler e de rota, além do contrato em `api/openapi.yaml`. A spec 008 cobre ausência de tenant, precedência do header sobre `org_id`, envelope de erros e regressão do health; a exposição no Kong e os manifests Kubernetes são validados no `infra-local` e por `kubectl --dry-run`. A continuidade da série da spec 007 é testada no caso de uso com fake in-memory e repositório mockado: lacunas internas, lacuna final, registro único, semente anterior ao período, período sem registros internos e série vazia sem semente.

## Uso para estudo

1. Comece pela `001` para entender as regras financeiras e o caminho SQS → saldo diário.
2. Siga para a `002`, `003` e `004` para ver HTTP, infraestrutura e observabilidade do baseline.
3. Leia a `005` para ver a migração hexagonal executada e a regra de dependência via portas.
4. Consulte a [`constitution.md`](constitution.md), o [`platform.md`](platform.md) e [`005-hexagonal-adapters/decisions.md`](005-hexagonal-adapters/decisions.md) para o estado atual do código e as decisões.
5. Leia a [`006-consulta-saldo-por-periodo`](006-consulta-saldo-por-periodo/spec.md) para entender a consulta de saldos diários por período e o contrato da porta de leitura.
6. Leia a [`007-api-consulta-saldo-por-periodo`](007-api-consulta-saldo-por-periodo/spec.md) para ver a exposição HTTP do read model e a decisão de CQRS (opção A).
