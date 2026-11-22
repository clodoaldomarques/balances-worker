# Decisões da Spec 005 — `balances-worker`

**Data**: 2026-11-22 | **Fase 0** | **Origem**: [spec.md](spec.md) e [plan.md](plan.md)

## Baseline (T001 / BW-001)

`go build ./...` e `go test ./...` falhavam no commit `e1dc1e6` antes de qualquer mudança:

1. `internal/worker/application/consumer/interfaces.go` importava `balances-api/internal/shared/domain/events` (pacote inexistente).
2. `internal/worker/infra/sqs/service.go` importava `balances-worker/internal/shared/domain/events` (pacote inexistente).
3. `internal/worker/infra/sqs/config.go` importava `balances-api/config` e chamava `aws.NewCustomConfig` com quatro argumentos, assinatura inexistente no `core-sdk` fixado.
4. `internal/worker/domain/daily/mock.go` e `service_test.go` usavam `github.com/golang/mock/gomock` fora do `go.mod`.
5. `core-sdk v0.5.12` não contém `pkg/zap/logger` (introduzido em `v0.6.0`), e faltavam entradas em `go.sum` para a AWS SDK v2.
6. `cmd/` estava vazio: não havia composition root.

## Contrato de eventos (BW-002)

**Decisão**: `Event` e `Type` são definidos localmente em `internal/core/daily/domain/events.go` (antes da migração, `internal/worker/domain/daily/events.go`). Não há dependência de `balances-api` nem de pacote `internal/shared/domain/events`.

O envelope permanece equivalente ao contrato publicado por `balances-api` e transportado por SNS → SQS:

```go
type Type string

type Event struct {
    EventID   uuid.UUID `json:"event_id"`
    EventType string    `json:"event_type"`
    Data      any       `json:"event_data"`
    EventDate time.Time `json:"event_date"`
}
```

O adapter SQS continua lendo o corpo `{"Message": "<json do envelope>"}` em duas etapas, exatamente como no baseline. Os payloads `CreateAccountEvent`, `UpdateAccountEvent` e `ProcessEntryEvent` e as constantes `CREATE_ACCOUNT`, `UPDATE_ACCOUNT` e `PROCESS_ENTRY` não sofrem alteração de campos, tipos ou regras.

## Inversão `application → infra` (BW-003)

`consumer.New(ctx)`, que construía `sqs.New(...)` e `mysqldb.NewRepository(...)` internamente, passa a receber a fila e o caso de uso por parâmetro. A criação de adapters fica reservada à raiz de composição (`cmd/main.go`, Fase 3).

## Reutilização concorrente (T004)

- `database/sql.DB` é um pool seguro para uso concorrente; a conexão será criada na raiz e compartilhada pelo repositório.
- Clientes da AWS SDK v2 (`sqs.Client`) são seguros para reutilização concorrente; um único cliente será criado na raiz e injetado no adapter.

## Comportamento congelado

Nenhum bug documentado nas specs `001`-`004` é corrigido aqui, em especial: parâmetros `maxMessages`/`waitTime` não aplicados no `ReceiveMessage`, uso de `context.Background()` no loop, exclusão de mensagens com falha de processamento e `event_type` desconhecido sem validação. O mesmo vale para o Dockerfile (copia `cmd/worker/main.go`, inexistente) e para os stubs de `RetrieveBalanceByPeriod`/`RetrieveBalanceByDate`.

## Convenção adotada (BW-023)

A regra de dependência via portas, a composição centralizada e os desvios desta spec estão registrados em [`../constitution.md`](../constitution.md). Resumo:

- `internal/core/daily/domain`: `Balance`, `Event`, `Type` e payloads;
- `internal/core/daily/application`: caso de uso (`Service.Process`) e regras de saldo;
- `internal/core/daily/ports`: `ProcessBalanceEventUseCase`, `BalanceEventQueue`, `DailyBalanceRepository`, `HealthChecker` e mocks gerados;
- `internal/adapters/inbound/sqs`: consumer e handler da fila;
- `internal/adapters/inbound/http/server`: endpoint de health;
- `internal/adapters/outbound/mysql`: repositório e health do MySQL;
- `cmd/main.go`: raiz de composição única.

`T017` é declarado concluído como **não aplicável**: o único endpoint HTTP não retorna erros de domínio, então não há mapeamento a centralizar.
