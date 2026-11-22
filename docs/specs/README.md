# Especificações do Balances Worker

Specs geradas por **engenharia reversa** do código em `main` (baseline `699bbe8`, "inicializando o worker"). Elas descrevem o comportamento **atual**, não um estado desejado — com exceção da spec 005, que é prescritiva.

> **Commit de referência**: `699bbe8` (`inicializando o worker`). Histórico: `00cc7f6` (README), `c755cc6` (go.mod), `c143f56` (configuração inicial — todo o código-fonte), `614744c` (README), `699bbe8` (go.mod/go.sum e ajustes de imports).
>
> **Working tree**: `git diff` mostra cinco arquivos com o import do logger trocado de `core-sdk/pkg/logger` para `core-sdk/pkg/zap/logger`. Essa alteração é **WIP da spec 005** e está registrada nas specs como divergência, não como comportamento estável do baseline.

## Estrutura

| Arquivo | Conteúdo |
|---|---|
| `constitution.md` | Princípios extraídos da forma como o projeto é implementado; é o mesmo conjunto de IDs usado no gate da spec 005 |
| `platform.md` | Contexto técnico: stack, variáveis de ambiente, contrato de eventos, MySQL, Dockerfile e verificação |
| `001-processamento-de-eventos/` | Consumo SQS, despacho por `event_type`, cálculo do saldo diário e persistência MySQL |
| `002-api-de-health/` | Única rota HTTP `GET /` e suas lacunas de prontidão |
| `003-configuracao-e-infraestrutura/` | Env, singleton de config, Dockerfile, diretórios de infra, dependências e comandos |
| `004-observabilidade-e-shutdown/` | Logs estruturados, ausência de correlação/spans e ciclo de vida incompleto |
| `005-hexagonal-adapters/` | **Prescritiva**: migração para `core`/`adapters`, com os IDs canônicos da família ledger/balances |

As specs `001`-`004` são espelhos do código; a `005` descreve um estado desejado e ainda não implementado. Ela usa os mesmos identificadores `US1`-`US5`, `FR-001`..`FR-014` e `SC-001`..`SC-007` dos demais repos da família para permitir rastreabilidade cruzada.

Cada funcionalidade segue o formato Spec Kit:

- `spec.md` — cenários de usuário, requisitos funcionais (FR), entidades e critérios de sucesso (SC).
- `plan.md` — decisões técnicas já presentes no código, estrutura de arquivos e complexidade conhecida.
- `tasks.md` — sequência de implementação/reconstrução, com marcos verificáveis.

## Convenção das tarefas

- `[x]` = comportamento **já implementado** e localizado no commit de referência.
- `[ ]` = lacuna identificada na engenharia reversa (bug, stub, teste ausente ou comportamento divergente).

Os identificadores `US`, `FR`, `SC` e `T` seguem a nomenclatura do Spec Kit. Os IDs locais da engenharia reversa (`BR-xx`, `OBS-xx`, `IR-xx`, `NFR-xx`) foram preservados entre parênteses em cada requisito e continuam válidos para rastreabilidade. `AS-IS` identifica comportamento verificado no código; `INFERIDO`, intenção deduzida dele.

## Rastreabilidade código → spec

| Código-fonte | Spec |
|---|---|
| `internal/worker/infra/sqs/{service,config}.go`, `internal/worker/application/consumer/` | 001 (consumo e despacho), 004 (logs) |
| `internal/worker/domain/daily/{events,balance,service,interfaces}.go` | 001 (regra de saldo diário) |
| `internal/worker/infra/database/mysqldb/` | 001 (persistência), 004 (logs), 003 (conexão) |
| `internal/worker/infra/rest/server/server.go` | 002 |
| `config/config.go` | 003 |
| `scripts/docker/Dockerfile`, `scripts/{k8s,sql,terraform}/`, `go.mod`, `go.sum` | 003 |
| `go:generate`, `mock.go`, `service_test.go` | 001, 003 |

## Estado verificável do baseline

`go build ./...` e `go test ./...` **falham** no estado atual. As causas estão inventariadas em `003-configuracao-e-infraestrutura/spec.md` e `005-hexagonal-adapters/spec.md` (Fase 0): imports de pacotes de eventos inexistentes, `balances-api/config`, `golang/mock/gomock` e `core-sdk/pkg/zap/logger` fora do módulo fixado, além de entradas `go.sum` ausentes para a AWS SDK. As specs 001-004 documentam o código **como escrito**; o reparo pertence à spec 005.
