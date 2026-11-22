# Tarefas: `balances-worker` — Adoção da Arquitetura Hexagonal

**Repo**: `github.com/clodoaldomarques/balances-worker` | **Ordem**: 4 de 4

**Branch**: `005-hexagonal-adapters`

**Entrada**: [spec.md](spec.md) e [plan.md](plan.md) deste diretório.

**Bloqueio prévio**: o repo não compila hoje. `internal/worker/application/consumer/service.go`/`interfaces.go` importam `infra/mysqldb`, `infra/sqs` e `balances-api/internal/shared/domain/events`; `infra/sqs/service.go` importa `internal/shared/domain/events`, que não existe; `infra/sqs/config.go` importa `balances-api/config`; `mock.go` usa `golang/mock/gomock` fora do `go.mod`; `core-sdk`/AWS SDK têm versões ou `go.sum` inconsistentes. `cmd/` está vazio. Corrigir isso é pré-requisito para a Fase 1.

**Estado**: Fases 0, 1, 2, 3 e 5 concluídas em 2026-11-22; Fase 4 permanece diferida (fora dos critérios de sucesso).

**Convenção**: `[ ]` = a fazer; `[x]` = concluído **no código**. Nenhuma tarefa das Fases 1-5 pode ser marcada antes de `go build ./...` passar.

**IDs**: `T001`-`T031` são os marcos comuns da família, adaptados ao escopo deste repo; `BW-001`-`BW-024` são os passos concretos que os implementam aqui.

## Fase 0: Reparar o baseline e criar a guarda

- [x] T001 Rodar `go test ./...` e `go build ./...` neste repo e registrar os erros atuais antes de qualquer mudança
- [x] T002 [P] Criar `scripts/check-architecture.sh`: falha se `internal/core/**` importar `internal/adapters`, SDK de cloud, Echo ou `config`
- [x] T003 [P] Adicionar alvo `arch-check` ao `Makefile` e documentá-lo neste repo
- [x] T004 Confirmar thread safety do cliente SQS e da conexão MySQL para uso compartilhado
- [x] T008 Corrigir o build deste repo (imports `application → infra`, pacote `internal/shared/domain/events` inexistente e dependências) antes de prosseguir
- [x] BW-001 Rodar `go test ./...` e documentar os erros de compilação atuais
- [x] BW-002 Decidir a origem do contrato de eventos: mover `Event`/`EventType` para `internal/core/daily/domain` ou dependência explícita de outro módulo; registrar a decisão neste diretório
- [x] BW-003 Quebrar `consumer.New(ctx)` para que `application` não importe `infra`: injetar `Queue` e `daily.Service` por parâmetro
- [x] BW-004 Fazer `go build ./...` passar antes de qualquer movimento de pasta
- [x] BW-005 Criar `scripts/check-architecture.sh` e `make arch-check`

**Checkpoint**: `go build ./...` e `go test ./...` verdes com o layout atual; decisão sobre o contrato de eventos registrada.

---

## Fase 1: Movimento físico

- [x] T005 [P] Executar o mapeamento de pastas de [plan.md](plan.md) neste repo, sem alterar regras de negócio
- [x] T006 [P] Ajustar todos os imports e as diretivas `go:generate` (que vão junto com `interfaces.go` para `ports/`)
- [x] T007 Rodar `go generate ./...`, `go test ./...` e `go build ./...` após o movimento
- [x] BW-006 `git mv internal/worker/domain/daily/{balance,events,errors}.go → internal/core/daily/domain/`
- [x] BW-007 `git mv internal/worker/domain/daily/service.go → internal/core/daily/application/service.go`; mover `service_test.go` junto
- [x] BW-008 `git mv internal/worker/domain/daily/interfaces.go → internal/core/daily/ports/outbound.go` (com `go:generate`); criar `inbound.go` com `ProcessBalanceEventUseCase`
- [x] BW-009 `git mv internal/worker/domain/daily/mock.go → internal/core/daily/ports/mock.go` e regenerar
- [x] BW-010 `git mv internal/worker/infra/sqs → internal/adapters/inbound/sqs`
- [x] BW-011 `git mv internal/worker/infra/database/mysqldb → internal/adapters/outbound/mysql`
- [x] BW-012 `git mv internal/worker/infra/rest/server → internal/adapters/inbound/http/server`
- [x] BW-013 Ajustar imports e rodar suíte completa

**Não aplicáveis aqui**: T020-T023 (remoção de `gringotts`/`ProgramAPI`/`ollama`, ausentes neste repo).

**Checkpoint**: build verde com o novo layout; nenhuma regra de negócio alterada.

---

## Fase 2: Portas explícitas

- [x] T009 [P] Renomear portas para nomes intencionais (`BalanceEventQueue`, `DailyBalanceRepository`, `HealthChecker`)
- [x] T010 [P] Declarar a porta de entrada `ProcessBalanceEventUseCase` no core
- [x] T011 [P] Mudar construtores dos adapters para receber cliente/config em vez de chamar `config.New()` internamente
- [x] T012 [P] Regenerar mocks ao lado das portas e ajustar `service_test.go`
- [x] T013 [US1] Criar teste de contrato da porta com fake in-memory executando a mesma suíte do caso de uso
- [x] BW-014 Renomear `Queue` → `BalanceEventQueue` (porta de entrada) e `Repository` → `DailyBalanceRepository`
- [x] BW-015 Declarar `HealthChecker` no core; implementá-lo no adapter SQS e no servidor HTTP
- [x] BW-016 Trocar construtores dos adapters para receber cliente/config; remover `config.New()` de dentro deles
- [x] BW-017 Adicionar teste de contrato das portas com fake in-memory (mantendo `service_test.go` existente)

**Checkpoint**: US1 e US2 verificáveis neste repo.

---

## Fase 3: Composition root

- [x] T014 [P] Criar a construção de adapters em `cmd/main.go` (raiz hoje vazia neste repo)
- [x] T015 [US2][P] Fazer o consumer depender da porta de entrada em vez da implementação concreta
- [x] T016 [US3][P] Injetar `HealthChecker` no servidor HTTP
- [x] T017 [US3] Centralizar o mapeamento de erros no adaptador de entrada (não aplicável: o único endpoint HTTP não retorna erros de domínio)
- [x] T018 [US3] Garantir que `Close()` dos adapters seja chamado no graceful shutdown
- [x] T019 [US2] Adicionar teste do adaptador SQS com fake da porta de entrada
- [x] BW-018 Criar `cmd/main.go`: config, cliente SQS, repositório MySQL, caso de uso, consumer e servidor; injetar dependências
- [x] BW-019 Transformar `consumer.New(ctx)` em construtor que recebe `Queue` e `ProcessBalanceEventUseCase`
- [x] BW-020 Ajustar `server.New` para receber `HealthChecker` injetado
- [x] BW-021 Fechar adapters no graceful shutdown
- [x] BW-022 Adicionar teste do adaptador SQS com fake do caso de uso

**Checkpoint**: SC-003 neste repo.

---

## Fase 4: Opcional / diferido (fora dos critérios de sucesso)

- [ ] T024 [P] Avaliar decorators para mover `tracer`/`logger` do core para as bordas
- [ ] T025 [P] Avaliar divisão de portas grossas por capacidade
- [ ] T026 Corrigir bugs conhecidos da família em specs próprias, com coordenação de contrato

---

## Fase 5: Documentação e verificação

- [x] T027 [P] Registrar a regra de dependência via portas na documentação de arquitetura deste repo e atualizar versão/data
- [x] T028 [P] Atualizar `docs/specs/README.md` e a documentação afetada com os novos caminhos
- [x] T029 [P] Registrar a convenção arquitetural neste repo
- [x] T030 Rodar `go test ./...`, `go build ./...`, `go vet ./...`, `make arch-check`
- [x] T031 Conferir o cálculo de saldo diário e o contrato de eventos; validar SC-001 a SC-007 aplicáveis
- [x] BW-023 Registrar neste diretório a decisão sobre o contrato de eventos e a convenção hexagonal
- [x] BW-024 Rodar `go test ./...`, `go build ./...`, `go vet ./...`, `make arch-check`

## Dependências e Ordem de Execução

- Fase 0 bloqueia todas as demais; `go build ./...` verde é pré-requisito para qualquer `git mv`.
- Fase 1 deve estar verde antes da Fase 2; Fase 2 bloqueia Fase 3.
- `ledger-config`, `ledger-worker` e `balances-api` são executados antes deste repo; o padrão é replicado aqui.
- Fase 4 depende de decisão explícita e não é necessária para fechar a spec.
