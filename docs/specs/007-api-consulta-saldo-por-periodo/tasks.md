# Tarefas: API de Consulta de Saldo Diário por Período

**Repo**: `github.com/clodoaldomarques/balances-worker` | **Branch**: `007-api-consulta-saldo-por-periodo`

**Entrada**: [spec.md](spec.md) e [plan.md](plan.md).

**Convenção**: `[x]` = concluído e verificável no código; `[ ]` = a fazer.

## Fase 1: Adaptador HTTP

- [x] T001 [US1] Criar `internal/adapters/inbound/http/daily` com DTOs de resposta
- [x] T002 [US1] Implementar parsing e validação de `account_id`, `org_id`, `from` e `to`
- [x] T003 [US1] Chamar `RetrieveBalanceByPeriodUseCase` e mapear `domain.Balance` para o DTO
- [x] T004 [US1] Serializar `balances` como string e preencher as três chaves canônicas
- [x] T005 [US1] Mapear erros para `ERR0001`/`ERR0002`/`ERR0003` com os status `400`/`500`
- [x] T006 [US1] Logar a causa de erros internos sem vazar detalhes na resposta
- [x] T007 [US1] Adicionar `ErrorResponse` e helpers em `internal/adapters/inbound/http/errors.go`

## Fase 2: Rotas e composição

- [x] T008 [US1] Registrar `GET /v1/balances/daily` em `server.New`
- [x] T009 [US1] Injetar o handler de consulta no `cmd/main.go`
- [x] T010 [US1] Atualizar a guarda `arch-check` para reconhecer `daily.New` como composição
- [x] T011 [P] Manter `GET /` e o consumer SQS inalterados

## Fase 3: Testes

- [x] T012 [US1] Testar sucesso, ordem, decimais, lista vazia e argumentos repassados
- [x] T013 [US1] Testar parâmetros ausentes/inválidos, período invertido e erro interno
- [x] T014 [US1] Testar a rota registrada no servidor e a regressão do health

## Fase 4: Documentação e verificação

- [x] T015 [P] Atualizar `api/openapi.yaml` com a rota e os schemas
- [x] T016 [P] Atualizar `docs/specs/README.md`, `platform.md` e `constitution.md`
- [x] T017 [P] Adicionar notas nas specs 002 e 006 apontando para a spec 007
- [x] T018 [P] Atualizar o README com a API de consulta
- [x] T019 Rodar `go build ./...`, `go test ./...`, `go vet ./...` e `make arch-check`

## Fase 5: Continuidade da série

- [x] T020 [US1] Preencher lacunas na leitura, do primeiro registro até `to`, repetindo o último saldo
- [x] T021 [US1] Não sintetizar dias anteriores ao primeiro registro e manter período vazio como `[]`
- [x] T022 [US1] Testar lacunas internas, lacuna final, registro único e série vazia
- [x] T023 [P] Documentar a regra na spec, no plano e no OpenAPI

## Fase 6: Semente anterior ao período

- [x] T024 [US1] Adicionar `RetrieveLastBalanceBefore` à porta `DailyBalanceRepository`
- [x] T025 [US1] Implementar `SELECT_LAST_BALANCE_BEFORE` no adapter MySQL, tratando `sql.ErrNoRows`
- [x] T026 [US1] Usar a semente para começar a série no `from` e preencher períodos sem registros internos
- [x] T027 [US1] Manter `[]` apenas quando não há semente nem registro no período
- [x] T028 [US1] Testar semente com lacunas internas, período sem registros internos, ausência de semente e erro na busca
- [x] T029 [P] Atualizar spec, plano, tarefas, README, `platform.md` e OpenAPI
- [x] T030 Publicar a release `v1.1.0` com OpenAPI `1.1.0` e imagem versionada

## Checkpoint

`GET /v1/balances/daily` responde a série diária do read model, com contrato OpenAPI, erros padronizados e testes determinísticos; projeção, escrita e health permanecem inalterados.
