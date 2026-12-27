# Contexto Técnico — Balances Worker

Documento de apoio às specs, derivado de `go.mod`, `go.sum`, `config/config.go`, `README.md`, `scripts/docker/Dockerfile`, `cmd/`, `scripts/` e do módulo `core-sdk v0.5.12` em cache.

> **Escopo**: retrata o **baseline** `699bbe8`. O estado após as specs 005–008 está resumido em [Estado atual](#estado-atual-specs-005008), na [convenção arquitetural](constitution.md) e na [spec 005](005-hexagonal-adapters/spec.md#implementação).

## Stack

| Item | Versão/configuração |
|---|---|
| Linguagem | Go `1.26.1` (`go.mod`); imagem de build `golang:1.21` (Dockerfile) — **divergência** |
| Módulo | `github.com/clodoaldomarques/balances-worker` |
| core-sdk | `v0.5.12` — no HEAD o import é `pkg/logger`; o WIP usa `pkg/zap/logger`, que **não existe** nessa versão |
| MySQL | `go-sql-driver/mysql v1.10.0` (driver); schema não versionado neste repo |
| HTTP | Echo `v4.15.2` (marcado `// indirect` em `go.mod`, mas importado diretamente) |
| Decimais | `shopspring/decimal v1.4.0`; `commons.DecimalMap` do core-sdk na camada SQL |
| Fila | AWS SDK v2 (`service/sqs`) via `core-sdk/pkg/aws`; `go.sum` incompleto |
| Testes | `stretchr/testify` e `github.com/golang/mock/gomock` usados em `service_test.go`/`mock.go`, ausentes do `go.mod` |
| Mocks | `go:generate mockgen -source=interfaces.go -destination=mock.go` (dois pontos de geração) |
| Observabilidade | logger do core-sdk (`pkg/logger` no HEAD); sem OTel explícito neste repo |
| CI/qualidade | sem Makefile, CI, lint, formatter ou pre-commit |

## Configuração

Fonte: `config/config.go`. `config.New(options ...Option)` é singleton `sync.Once`; as opções são aplicadas a **cada chamada**, mutando a instância compartilhada.

| Variável | Default no código | Valor no Dockerfile | Uso |
|---|---|---|---|
| `APP_PORT` | `5000` | — (`EXPOSE 5001`) | Porta prevista para o servidor Echo; nenhum código chama `Start` |
| `MYSQL_USER` | `""` | `admin` | String de conexão |
| `MYSQL_PASSWORD` | `""` | — (o Dockerfile define `MYSQL_PASS`) | String de conexão — **divergência de nome** |
| `MYSQL_HOST` | `192.168.49.2` | `192.168.49.2` | String de conexão |
| `MYSQL_PORT` | `30001` | — | String de conexão |
| `MYSQL_DATABASE` | `balances` | `balances` | String de conexão |
| `AWS_ADDRESS` | `""` | `http://192.168.49.2:4566` | Endpoint customizado do AWS SDK |
| `AWS_REGION` | `""` | `us-east-1` | Região do cliente AWS |
| `AWS_ACCESS_KEY_ID` | `""` | — (o Dockerfile define `AWS_ID`) | Credencial — **divergência de nome** |
| `AWS_SECRET_ACCESS_KEY` | `""` | — (o Dockerfile define `AWS_PASS`) | Credencial — **divergência de nome** |
| `BALANCES_SNS_TOPIC` | `""` | — | Lido no config, não usado neste repo |
| `BALANCES_SQS_QUEUE` | `""` | `http://192.168.49.2:30566/000000000000/balances-sqs-queue` | URL da fila consumida |

Helpers: `GetString(env, def)`, `GetInt(env, def)`. Opções existentes: `WithAppPort`, `WithMySqlDBUser`, `WithMySqlDBPass`, `WithMySqlDBHost`, `WithMySqlDBPort`, `WithMysqlDBName`, `WithAwsAddress`, `WithAwsRegion`, `WithSnsAccountTopic`. Não há opções para `AccessKeyID`, `SecretAccessKey` nem `BalancesSQSQueue`.

String de conexão: `user:pass@tcp(host:port)/db?charset=utf8&parseTime=True&loc=Local`.

## Contrato de eventos

O produtor é `balances-api` (`internal/domain/accounts/events.go`, `internal/infra/message/service.go`). O envelope publicado no SNS e entregue via SQS é:

```json
{
  "event_id": "<uuid>",
  "event_type": "create_account | update_account | process_entry",
  "event_data": { "...": "payload da conta/entrada" },
  "event_date": "<timestamp RFC3339>"
}
```

`internal/worker/infra/sqs/service.go` espera o corpo da mensagem SQS como um envelope com a chave `Message` (string) contendo esse JSON; o mapeamento é feito em duas etapas (`json.Unmarshal` para `map[string]string`, depois para `events.Event`). No baseline, os tipos `events.Event` e `events.Type` **não existem** neste repo nem no módulo `balances-api` fixado — ver spec 001 (OBS-01). Na spec 005 eles foram definidos no domínio do core (`internal/core/daily/domain/events.go`).

Payloads em `internal/worker/domain/daily/events.go`:

| `event_type` | Estrutura | Campo de data | Ação |
|---|---|---|---|
| `create_account` | `CreateAccountEvent` | `created_at` | `Service.CreateNewBalance` |
| `update_account` | `UpdateAccountEvent` | `updated_at` | `Service.UpdateExistingBalance` |
| `process_entry` | `ProcessEntryEvent` | `created_at` | `Service.UpdateExistingBalance` |

Campos comuns: `account_id` (`string`, UUID canônico `VARCHAR(36)`), `org_id` (`string`), `program_id` (`int64`), `limits` e `balances` (`map[string]decimal.Decimal`), `version` (`int64`). `ProcessEntryEvent` acrescenta `correlation_id`, `processing_code` e `impacts[]` (`balance`, `operation`, `amount`, `rules`), que **não são usados** no cálculo atual (INFERIDO: o payload já traz o snapshot de saldos).

## Modelo de dados

Tabela lógica `daily_balances`, inferida das consultas — não há DDL versionado (`scripts/sql/` está vazio):

| Coluna | Tipo efetivo | Origem |
|---|---|---|
| `date` | `time.Time`/`DATE` | data do evento, normalizada para `2006-01-02` em UTC |
| `account_id` | `varchar(36)` | `Balance.AccountID` (UUID string) |
| `org_id` | `varchar` | `Balance.OrgID` |
| `balances` | JSON via `commons.DecimalMap` | mapa calculado (`available_balance`, `available_savings`, `hold_funds`) |
| `version` | `bigint` | `Balance.Version`; `UPDATE` só aplica se `version < ?` |

Consultas literais em `internal/worker/infra/database/mysqldb/service.go`:

| Constante | SQL (resumo) |
|---|---|
| `INSERT_BALANCE` | `insert into daily_balances (date, account_id, org_id, balances, version) values (?, ?, ?, ?, ?)` |
| `UPDATE_BALANCE` | `update ... where date = ? and account_id = ? and org_id = ? and version < ?` |
| `SELECT_LAST_BALANCE` | `... where account_id = ? and org_id = ? order by date desc limit 1` |
| `SELECT_BALANCES_BY_PERIOD` | `... where account_id = ? and org_id = ? and date between ? and ? order by date` — método ainda retorna `nil, nil` |

## Ambiente local e deploy

- `scripts/docker/Dockerfile`: build multi-stage (`golang:1.21` → `ubuntu`), `COPY cmd/worker/main.go .` (**arquivo inexistente** no repo), binário `/balances-worker`, `EXPOSE 5001`, `ENTRYPOINT ["/balances-worker"]`. Environment vars com os valores da tabela acima.
- `scripts/k8s/`, `scripts/sql/`, `scripts/terraform/`: diretórios vazios — sem Deployment, schema ou provisionamento de fila.
- `cmd/`: diretório vazio — não há composition root nem `main`.
- `.env` é gitignored; não há `.env.example`. O README sugere `go run ./...`, que não funciona sem `main`.

## Verificação

```bash
go build ./...   # falha no baseline
go test ./...    # falha no baseline
go vet ./...     # herda os erros de compilação
go generate ./...  # requer mockgen (github.com/golang/mock) disponível
```

Erros observados no baseline (antes da spec 005):

- `no required module provides package .../balances-api/internal/shared/domain/events`
- `no required module provides package .../balances-worker/internal/shared/domain/events`
- `no required module provides package github.com/golang/mock/gomock`
- `no required module provides package github.com/clodoaldomarques/core-sdk/pkg/zap/logger`
- `no required module provides package github.com/clodoaldomarques/balances-api/config`
- `missing go.sum entry` para `aws-sdk-go-v2/aws`, `service/sqs`, `service/sqs/types` e `aws-sdk-go-v2/config`

Não há Docker Compose, LocalStack ou MySQL exigidos pelos testes unitários — a suíte pretendida é determinística por mock, mas ainda não executa.

## Estado atual (specs 005–008)

- `core-sdk v0.9.0`, com `pkg/zap/logger`; `go.mod` inclui AWS SDK v2, `google/uuid`, `testify` e `go.uber.org/mock`.
- `Event`/`Type` vivem em `internal/core/daily/domain/events.go`; o envelope e os payloads são equivalentes aos do baseline.
- Layout hexagonal: `internal/core/daily/{domain,application,ports}` e `internal/adapters/{inbound,outbound}`; `cmd/main.go` compõe e fecha as dependências.
- Mocks regenerados ao lado das portas; suíte com fakes in-memory, consumer SQS e health HTTP sem AWS/MySQL.
- `Makefile` com `arch-check` e `verify`; `go build ./...`, `go test ./...`, `go vet ./...` e `make arch-check` passam.
- A spec 006 implementou a consulta por período (`RetrieveBalanceByPeriodUseCase`, `Service.RetrieveBalanceByPeriod` e `Repository.RetrieveBalanceByPeriod`) e a spec 007 expôs `GET /v1/balances/daily` no worker; a spec 008 adicionou autenticação via `x-tenant` e a rota no Kong (release `v1.0.0`, contrato ampliado em `v1.1.0`).
- **Migração posterior**: a consulta de saldos diários foi movida para o `balances-api` (`internal/core/daily`, handler HTTP, repositório MySQL de leitura, testes com fake e `go-sqlmock`, OpenAPI). O `balances-worker` mantém apenas a projeção de `daily_balances`, o consumer SQS e o health local (`GET /`), sem rota no Kong. O contrato do worker em `api/openapi.yaml` é `2.1.0`.
- A release `v2.1.0` alinhou o consumer ao envelope SNS e ao payload de `process_entry` (conta com `program_id`; entrada com `correlation_id`, `processing_code` e `impacts`) publicado pelo `balances-api`.
- Divergências do baseline permanecem apenas como evidência histórica nas specs `001`-`004`; o Dockerfile atual usa build multi-stage com Go 1.27.1, compila `./cmd` e expõe a porta 5000. Ver [decisions.md](005-hexagonal-adapters/decisions.md) e [constitution.md](constitution.md).
