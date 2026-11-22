# Tarefas: API de Health Check

**Branch**: `002-api-de-health` | **Repo**: `github.com/clodoaldomarques/balances-worker`

**Entrada**: [spec.md](spec.md) e [plan.md](plan.md) deste diretório.

**Convenção**: `[x]` = comportamento **já implementado** em `699bbe8`; `[ ]` = lacuna identificada.

**Formato**: `[ID] [P?] [US] Descrição com caminho exato do arquivo`.

## Fase 1: Rota existente (US1, US2)

**Objetivo**: documentar e preservar o contrato atual de `GET /`.

- [x] T001 [US1] Declarar `Server` com o campo `http *echo.Echo` em `internal/worker/infra/rest/server/server.go`
- [x] T002 [US1] Implementar `New()` criando o Echo, chamando `routes()` e devolvendo o motor
- [x] T003 [US1][US3] Registrar somente `e.GET("/", HealthCheck)` em `routes()`
- [x] T004 [US1][US2] Implementar `HealthCheck` com `c.JSON(http.StatusOK, {"data": "Server is up and running"})`
- [ ] T005 [US1] Adicionar teste com `httptest` validando status, corpo e `Content-Type`
- [ ] T006 [US2] Congelar o corpo da resposta em teste de regressão antes de qualquer mudança de contrato

**Checkpoint**: SC-001 a SC-004 verificáveis sem MySQL, LocalStack ou `main`.

---

## Fase 2: Lacunas de prontidão (US3)

**Objetivo**: tornar explícito o que não existe hoje.

- [ ] T007 [US3] Definir uma porta `HealthChecker` no core antes de criar sondas (spec 005)
- [ ] T008 [US3] Implementar `/health/live` sem consultar dependências
- [ ] T009 [US3] Implementar `/health/ready` com verificador injetado e timeout explícito
- [ ] T010 [US3] Decidir se `GET /` permanece como alias de liveness ou é removido — mudança de contrato exige nova spec
- [ ] T011 [US3] Atualizar `spec.md`, `plan.md`, `platform.md` e Dockerfile na mesma mudança

**Checkpoint**: nenhuma sonda é adicionada sem atualização desta spec.

---

## Fase 3: Execução e ciclo de vida (US4)

**Objetivo**: ligar o servidor a uma raiz de composição.

- [ ] T012 [US4] Criar `cmd/main.go` que chama `server.New()` e inicia a porta `config.New().AppPort`
- [ ] T013 [US4] Corrigir `EXPOSE` do Dockerfile ou o default de `APP_PORT` para uma única fonte
- [ ] T014 [US4] Corrigir o `COPY cmd/worker/main.go .` do Dockerfile para o caminho real (spec 003)
- [ ] T015 [US4] Registrar sinais e chamar `Shutdown` no graceful shutdown (spec 004/005)
- [ ] T016 [US4] Adicionar probes em `scripts/k8s/` quando o diretório deixar de estar vazio

**Checkpoint**: binário sobe, responde `GET /` na porta configurada e encerra sem conexões pendentes.

---

## Fase N: Consolidação

- [ ] T017 [P] Revisar `spec.md`, `plan.md` e `platform.md` após qualquer mudança na rota
- [ ] T018 Rodar `go build ./...`, `go vet ./...` e `go test ./...` após a Fase 0 da spec 005

## Dependências e Ordem de Execução

- T001-T004 documentam comportamento já existente e independem do reparo do build.
- T005 depende de dependências de teste disponíveis (spec 003/005).
- T007-T011 dependem da decisão sobre portas da spec 005 e não alteram a rota atual sem spec própria.
- T012-T016 dependem da criação do `cmd/main.go` (spec 005, Fase 3).
