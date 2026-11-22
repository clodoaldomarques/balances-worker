# Plano de Implementação: Processamento de Eventos e Saldo Diário

**Branch**: `001-processamento-de-eventos` | **Data**: 2026-11-22 | **Spec**: [spec.md](spec.md)

**Entrada**: especificação derivada de `internal/worker/infra/sqs`, `internal/worker/application/consumer`, `internal/worker/domain/daily`, `internal/worker/infra/database/mysqldb` e do produtor `balances-api`.

**Nota**: este plano descreve decisões **já presentes** no código; não é um plano a executar do zero. Lacunas aparecem como tarefas `[ ]`.

## Resumo

O worker roda um loop infinito que recebe um lote de mensagens SQS, converte o envelope em `events.Event`, despacha por `event_type` para `daily.Service` e grava o saldo calculado em `daily_balances`. Quando o evento é posterior ao último saldo, `FillMissingBalances` insere uma linha por dia. Não há transação, retry, DLQ nem cancelamento do loop no baseline.

## Contexto Técnico

**Linguagem/Versão**: Go `1.26.1` (`go.mod`)

**Dependências principais**: AWS SDK v2 via `core-sdk/pkg/aws`, `go-sql-driver/mysql`, `shopspring/decimal`, `core-sdk/pkg/commons`, logger do core-sdk

**Armazenamento**: MySQL, tabela lógica `daily_balances`; DDL fora do repo

**Testes**: `service_test.go` com gomock/testify (4 casos); não executa no baseline por dependências ausentes

**Mocks**: `go:generate mockgen` em `domain/daily/interfaces.go` e `application/consumer/interfaces.go`

**Plataforma alvo**: worker em container, sem `cmd/main.go` versionado

**Restrições**: `Start()` usa `context.Background()`; `config.New()` é singleton; tipos de evento ausentes impedem o build

**Escopo**: 1 loop de consumo, 3 despachos de evento, 1 regra de cálculo, 4 consultas SQL

## Verificação da Constituição

| Princípio | Situação | Evidência |
|---|---|---|
| I. Separação em camadas | Atenção | Pacotes separados, mas `application/consumer` importa `infra` (desvio reescrito pela spec 005) |
| II. O domínio valida, a interface transporta | Passa | `calculate` e `ToDailyBalance` em `domain`; SQS só desserializa |
| III. Configuração singleton | Passa | `sqs.New` e `mysqldb.Connect` leem `config.New()` |
| IV. Observabilidade no request | Atenção | Apenas logs; ver spec 004 |
| V. Consultas no modelo de dados | Passa | Consultas literais alinhadas a `daily_balances` |
| VI. Testes determinísticos | Atenção | Intenção presente, suíte não executa no baseline |
| VII. Infraestrutura como código | Atenção | Dockerfile presente; sem schema/Compose/Terraform |

## Estrutura do Projeto

### Documentação (esta funcionalidade)

```text
docs/specs/001-processamento-de-eventos/
├── spec.md
├── plan.md
└── tasks.md
```

### Código-fonte (baseline)

```text
internal/worker/infra/sqs/config.go              # NewSQSClient (config + aws.NewCustomConfig)
internal/worker/infra/sqs/service.go             # Handler: ReceiveMessage, DeleteMessageBatch, messageToEvent
internal/worker/application/consumer/service.go  # Consumer.Start, eventFunc, process*
internal/worker/application/consumer/interfaces.go # Queue + go:generate
internal/worker/domain/daily/events.go           # eventos, calculate, parseBalanceDate
internal/worker/domain/daily/balance.go          # entidade Balance
internal/worker/domain/daily/service.go          # CreateNewBalance, UpdateExistingBalance, FillMissingBalances
internal/worker/domain/daily/interfaces.go       # Repository + go:generate
internal/worker/domain/daily/mock.go             # gerado
internal/worker/domain/daily/service_test.go     # 4 casos de update
internal/worker/infra/database/mysqldb/{connection,service,tables}.go
```

## Detalhamento do fluxo

```text
Consumer.Start()                         // loop sem fim, context.Background()
 ├── sqs.Retrieve(ctx)
 │    ├── ReceiveMessage(QueueUrl, MaxNumberOfMessages=0, WaitTimeSeconds=0)  // OBS-02
 │    └── messageToEvent: Body → {"Message": "<json>"} → events.Event
 ├── para cada (receiptHandle, event):
 │    ├── log Info "event processed"
 │    ├── eventFunc[event.EventType] → processCreateAccount | processUpdateAccount | processProcessEntry
 │    │    ├── json.Marshal(event.Data) → json.Unmarshal(struct)
 │    │    ├── XxxEvent.ToDailyBalance() → calculate(...)
 │    │    └── Service.CreateNewBalance | UpdateExistingBalance
 │    └── log Error se falhar
 └── sqs.DeleteMessages(todos os handles)          // OBS-03
```

## Regras de cálculo e persistência

| Entrada do evento | Resultado em `Balance` |
|---|---|
| `limits[total_limit]`, `balances[available]` | `Balances["available_balance"]` |
| `balances[savings]` | `Balances["available_savings"]` |
| `balances[blocked]` | `Balances["hold_funds"]` |
| `created_at` / `updated_at` | `Date` truncada para o dia em UTC |
| `version` | `Version` |

| Situação | Ação do `Service` |
|---|---|
| Primeiro saldo (`create_account`) | `SaveNewBalance` |
| Última data igual/posterior à nova | `UpdateExistingBalance` (com `version < ?`) |
| Última data anterior à nova | `FillMissingBalances`: N = `round(horas/24)` inserts |

## Consultas SQL

| Constante | Uso | Observação |
|---|---|---|
| `INSERT_BALANCE` | `SaveNewBalance` | Prepared statement por chamada |
| `UPDATE_BALANCE` | `UpdateExistingBalance` | `version < ?` evita regressão |
| `SELECT_LAST_BALANCE` | `RetrieveLastBalance` | `ORDER BY date DESC LIMIT 1` |
| `SELECT_BALANCES_BY_PERIOD` | — | Declarada, mas o método retorna `nil, nil` |

## Complexidade Conhecida

| Desvio | Por que existe | Alternativa mais simples considerada |
|---|---|---|
| OBS-01: tipos de evento inexistentes | Pacote compartilhado não versionado neste repo | Mover `Event`/`Type` para o domínio do worker (decisão da Fase 0 da spec 005) |
| OBS-02: parâmetros de lote descartados | `sqs.New` não atribui `maxMessages`/`waitTime` | Atribuir os campos no construtor |
| OBS-03: delete em lote irrestrito | Código original não distingue sucesso/falha | Deletar somente handles processados com sucesso |
| OBS-04: tipo desconhecido | `eventFunc` indexado sem checagem | Validar e descartar/logar evento desconhecido |
| OBS-05: arredondamento para zero | `math.Round(diff)` | Usar comparação de datas (`Before`) em vez de horas |
| OBS-06: preenchimento não transacional | Um `Prepare`/`Exec` por dia | Transação única ou batch |
| OBS-07: `db == nil` | Construtor devolve repositório mesmo após falha | Retornar erro e falhar no startup |
| OBS-08: erro de parse ignorado | `dt, _ := time.Parse(...)` | Propag erro ou validar formato |
| OBS-09: credenciais no log | `logger.Fatal` com `connection_string` | Logar apenas host/porta/banco |
| OBS-10: consultas por período stub | Nunca implementadas | Implementar na spec de consulta/relatório |

## Verificação

```bash
# estado atual (falha: ver platform.md)
go test ./internal/worker/domain/daily
go build ./...

# após o reparo da spec 005, manter como verificação desta spec
go test ./internal/worker/domain/daily -run TestService_UpdateExistingBalance
grep -R 'INSERT_BALANCE\|UPDATE_BALANCE\|SELECT_LAST_BALANCE' --include='*.go' internal/worker/infra/database/mysqldb
```

## Dependências e Ordem de Execução

- A leitura do contrato de eventos depende do produtor `balances-api` descrito em `platform.md`.
- O cálculo de saldo (US3) é pré-requisito da persistência (US4/US5).
- O reparo do build é pré-requisito para executar qualquer teste desta spec e pertence à Fase 0 da spec 005.
- A decisão sobre a origem de `events.Event`/`events.Type` é pré-requisito para compilar o consumer; registrada na spec 005.
