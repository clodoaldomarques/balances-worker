# Tarefas: Consulta de Saldo Diário por Período

**Repo**: `github.com/clodoaldomarques/balances-worker` | **Branch**: `006-consulta-saldo-por-periodo`

**Entrada**: [spec.md](spec.md) e [plan.md](plan.md).

**Convenção**: `[x]` = concluído e verificável no código; `[ ]` = a fazer.

## Fase 1: Core

- [x] T001 [US1] Adicionar `domain.ErrInvalidPeriod`
- [x] T002 [US1] Adicionar `domain.Day` para normalizar o período à granularidade diária
- [x] T003 [US1] Declarar `RetrieveBalanceByPeriodUseCase` em `ports/inbound.go`
- [x] T004 [US1] Implementar `Service.RetrieveBalanceByPeriod` com normalização e validação
- [x] T005 [US1] Atualizar o `go:generate` e regenerar `ports/mock.go`
- [x] T006 [US1] Atualizar o fake in-memory do teste de contrato para filtrar por período
- [x] T007 [US1] Testar normalização, período invertido, delegação e propagação de erro

## Fase 2: Adapter MySQL

- [x] T008 [US1] Implementar `Repository.RetrieveBalanceByPeriod` com `QueryContext`, scan e `rows.Err()`
- [x] T009 [US1] Logar falhas com conta, organização, período, erro e SQL
- [x] T010 [US1] Adicionar testes com `go-sqlmock`: sucesso, vazio, erro de query, erro de scan e erro de linha

## Fase 3: Documentação e verificação

- [x] T011 [P] Registrar a spec 006 em `docs/specs/README.md`
- [x] T012 [P] Marcar T040 da spec 001 como concluída, apontando para esta spec
- [x] T013 [P] Atualizar o estado atual em `docs/specs/platform.md`
- [x] T014 Rodar `go build ./...`, `go test ./...`, `go vet ./...` e `make arch-check`

## Checkpoint

Consulta por período disponível pela porta de entrada, executada no MySQL e coberta por testes determinísticos; nenhuma alteração no caminho de escrita.
