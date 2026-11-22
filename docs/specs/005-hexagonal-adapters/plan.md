# Plano de Implementação: Adoção da Arquitetura Hexagonal — `balances-worker`

**Branch**: `005-hexagonal-adapters` | **Data**: 2026-11-22 | **Repo**: `github.com/clodoaldomarques/balances-worker`

**Entrada**: [spec.md](spec.md) deste diretório e a estrutura atual deste repo.

**Nota**: plano executado em 2026-11-22. Fases 0, 1, 2, 3 e 5 concluídas; Fase 4 permanece diferida. Os marcos estão em `tasks.md`, as decisões em `decisions.md` e a convenção adotada em [`../constitution.md`](../constitution.md).

## Resumo

Primeiro reparar o build hoje quebrado; depois alinhar o worker à topologia hexagonal: `internal/core/daily` (domínio + aplicação + portas), `internal/adapters` (consumer SQS e health como entrada, MySQL como saída) e `cmd/main.go` como composition root. `Queue` vira `BalanceEventQueue`, `Repository` vira `DailyBalanceRepository`, e `ProcessBalanceEventUseCase` e `HealthChecker` entram no core. Regras de saldo diário e contrato de eventos ficam congelados.

## Contexto Técnico

**Linguagem/Versão**: Go (ver `go.mod` deste repo)

**Dependências principais**: AWS SDK v2 (SQS), MySQL driver, `core-sdk` (tracer/logger/métricas), Echo v4 (health), `go.uber.org/mock` (mockgen), OpenTelemetry

**Estado atual do build**: `go build ./...` falha por (1) `application/consumer` importar `infra/mysqldb`/`infra/sqs` e `balances-api/internal/shared/domain/events`, (2) `infra/sqs/service.go` importar `internal/shared/domain/events` inexistente, (3) `infra/sqs/config.go` importar `balances-api/config`, (4) `mock.go` usar `github.com/golang/mock/gomock` fora do `go.mod`, (5) `core-sdk` incompatível e entradas `go.sum` ausentes para AWS SDK. **Reparar tudo isso é pré-requisito da Fase 1.**

**Armazenamento**: MySQL; nenhuma alteração de schema

**Testes**: `go test ./...`, `go build ./...`, `go vet ./...`; `service_test.go` de `daily` sobrevive ao movimento

**Mocks**: dois `go:generate` (em `domain/daily/interfaces.go` e `application/consumer/interfaces.go`) precisam ser ajustados para as portas finais

**Plataforma alvo**: worker em container, com servidor HTTP de health

**Restrições**: sem CI, `config.New()` é singleton `sync.Once`, `cmd/` hoje está vazio, tracing dentro do core permanece nesta fase.

**Escopo neste repo**: 1 reparo de build, 1 criação de composition root, 4 portas, 2 adaptadores de entrada, 1 adaptador de saída, 1 guarda de arquitetura.

## Verificação da Constituição

*GATE: aplicado antes da Fase 0 e reavaliado ao fim da Fase 5.*

| Princípio | Situação planejada | Evidência alvo neste repo |
|---|---|---|
| I. Separação em camadas | **Reescrito** para "regra de dependência via portas" | Fim da inversão `application → infra`; `internal/core/daily/**` sem imports de adapters/AWS/MySQL/config |
| II. O domínio valida, a interface transporta | Passa | DTOs em `adapters/inbound/sqs`; regras de saldo em `domain` |
| III. Configuração por ambiente, com singleton explícito | Passa (inalterado) | `config.New()` continua `sync.Once`; fim do import de `balances-api/config` |
| IV. Observabilidade é parte do request | Passa (com desvio documentado) | Spans permanecem no caso de uso; decorators ficam para spec futura |
| V. Consultas são desenhadas no modelo de dados | Passa | Consultas e tabelas MySQL intactas |
| VI. Testes unitários determinísticos | Passa | Mocks regenerados ao lado das portas; fake de `ProcessBalanceEventUseCase` no teste do consumer |
| VII. Infraestrutura como código | Passa | Compose/Terraform/k8s sem mudança; `make arch-check` adicionado |

**Ação obrigatória na Fase 5**: registrar a regra de dependência via portas e a decisão sobre o contrato de eventos neste diretório.

## Estrutura do Projeto

### Documentação (esta funcionalidade, neste repo)

```text
docs/specs/005-hexagonal-adapters/
├── spec.md      # US1-US5, FR-001..FR-014, SC-001..SC-007 aplicados a balances-worker
├── plan.md      # este documento: layout, mapeamento, riscos, verificação
└── tasks.md     # fases 0-5 com IDs T001-T031 e BW-001-BW-024
```

### Código-fonte alvo

```text
cmd/main.go                              # composition root (a criar)
config/config.go                         # mantido; sem import de balances-api/config
internal/
├── core/daily/
│   ├── domain/                          # balance.go, events.go, errors.go
│   ├── application/                     # service.go, service_test.go
│   └── ports/
│       ├── inbound.go                   # ProcessBalanceEventUseCase
│       ├── outbound.go                  # DailyBalanceRepository, HealthChecker (+ go:generate)
│       └── mock.go                      # gerado
└── adapters/
    ├── inbound/
    │   ├── sqs/                         # consumer, contrato de eventos, testes
    │   └── http/server/                 # Echo, health, graceful shutdown
    └── outbound/mysql/                  # DailyBalanceRepository + HealthChecker
scripts/check-architecture.sh            # guarda de imports
```

**Decisão de estrutura**: `BalanceEventQueue` é porta de **entrada** implementada pelo adapter SQS (o consumer dirige o caso de uso), embora tecnicamente leia mensagens. `DailyBalanceRepository` é porta de **saída**.

## Mapeamento de Pastas

| Origem | Destino | Observações |
|---|---|---|
| `internal/worker/domain/daily/{balance,events,errors}.go` | `internal/core/daily/domain/` | `events.go` depende da decisão da Fase 0 sobre o contrato de eventos |
| `internal/worker/domain/daily/service.go` | `internal/core/daily/application/service.go` | `service_test.go` acompanha |
| `internal/worker/domain/daily/interfaces.go` | `internal/core/daily/ports/outbound.go` | Ajustar `go:generate`; criar `inbound.go` com `ProcessBalanceEventUseCase` |
| `internal/worker/domain/daily/mock.go` | `internal/core/daily/ports/mock.go` | Regenerar com `go.uber.org/mock` |
| `internal/worker/application/consumer/interfaces.go` | `internal/core/daily/ports/inbound.go` | `Queue` virou `BalanceEventQueue`; sem import de módulo externo |
| `internal/worker/infra/sqs` | `internal/adapters/inbound/sqs` | Fim do import de `internal/shared/domain/events` |
| `internal/worker/infra/database/mysqldb` | `internal/adapters/outbound/mysql` | Conexão injetada pela raiz |
| `internal/worker/infra/rest/server` | `internal/adapters/inbound/http/server` | `server.New()` passa a receber `HealthChecker` |
| `cmd/` (vazio) | `cmd/main.go` | Criado na Fase 3 |

## Riscos e Decisões

| Risco / desvio | Por que existe | Decisão |
|---|---|---|
| Build quebrado por múltiplas causas | Repo incompleto | Fase 0 exclusiva: documentar erros, decidir contrato de eventos, quebrar `consumer.New(ctx)`, alinhar dependências; `go build` verde antes de `git mv` |
| Origem de `Event`/`EventType` | Hoje aponta para pacote inexistente em dois módulos | Mover para `internal/core/daily/domain` ou declarar dependência explícita; registrar a escolha neste diretório |
| Inversão `application → infra` | `consumer.New(ctx)` constrói adapters | Injetar `Queue` e `daily.Service` por parâmetro na Fase 0 |
| `balances-api/config` em `infra/sqs/config.go` | Acoplamento entre módulos | Usar `config/config.go` deste repo |
| `gomock` antigo e `core-sdk` incompatível | `go.mod`/`go.sum` desatualizados | `go mod tidy` e alinhamento de versões na Fase 0 |
| `cmd/` vazio | Nunca houve composition root | Criar `cmd/main.go` na Fase 3, sem duplicar construção em outro lugar |
| `tracer`/`logger` dentro do core | Já presentes | Manter e registrar como desvio |
| Mover diretórios quebra imports de uma vez | Mudança física | Fase 1 exclusivamente `git mv` + imports, com build verde antes de seguir |

## Estratégia de Migração

1. **Fase 0 — Reparar o baseline**: documentar erros, decidir o contrato de eventos, quebrar `consumer.New(ctx)`, fazer `go build ./...` passar e criar `make arch-check`.
2. **Fase 1 — Movimento físico**: `git mv` + imports + ajuste dos `go:generate`; nenhuma regra de negócio alterada.
3. **Fase 2 — Portas**: renomear `Queue`/`Repository`, declarar `ProcessBalanceEventUseCase` e `HealthChecker`, adapters recebem cliente/config.
4. **Fase 3 — Composition root**: criar `cmd/main.go`; consumer recebe porta e caso de uso; health injetado; `Close()` no shutdown.
5. **Fase 4 — Opcional (fora do SC)**: decorators de tracing, divisão de portas, correções de bugs conhecidos.
6. **Fase 5 — Fechamento**: registrar decisões e verificações finais.

Cada fase DEVE terminar com build e testes verdes. Rollback por commit de fase; nunca misturar reparo e migração no mesmo commit.

## Verificação

```bash
# executar na raiz do repo

# Fase 0: o build precisa passar antes de qualquer git mv
go build ./...

# Fases 1-5
go test ./...
go vet ./...
make arch-check
go generate ./internal/core/daily/...
go mod tidy

# rastreabilidade dos imports quebrados
grep -R -E 'shared/domain/events|balances-api/config|golang/mock/gomock|gringotts|ProgramAPI|ollama' --include='*.go' --include='go.mod' . || true

# confirmar fim da inversão
grep -R 'internal/adapters' --include='*.go' internal/core || true
```

## Dependências e Ordem de Execução

- A spec deve ser aprovada antes da Fase 0.
- `ledger-config`, `ledger-worker` e `balances-api` são migrados antes deste repo; o padrão é replicado aqui.
- Fase 0 bloqueia todas as demais: sem `go build ./...` verde, nenhuma tarefa de Fase 1+ pode ser marcada como concluída.
- Fase 1 deve estar verde antes da Fase 2; Fase 2 bloqueia Fase 3.
- Fase 4 depende de decisão explícita e não é necessária para fechar a spec.
