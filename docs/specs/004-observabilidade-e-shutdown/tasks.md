# Tarefas: Observabilidade e Desligamento Gracioso

**Branch**: `004-observabilidade-e-shutdown` | **Repo**: `github.com/clodoaldomarques/balances-worker`

**Entrada**: [spec.md](spec.md) e [plan.md](plan.md) deste diretório.

**Convenção**: `[x]` = comportamento **já implementado** em `699bbe8`; `[ ]` = lacuna identificada.

**Formato**: `[ID] [P?] [US] Descrição com caminho exato do arquivo`.

## Fase 1: Logs existentes (US1)

**Objetivo**: preservar e verificar os pontos de log atuais.

- [x] T001 [US1] Registrar `event processed` com quatro campos em `consumer/service.go::process`
- [x] T002 [US1] Registrar `logger.Error` nas três falhas do loop `Consumer.Start`
- [x] T003 [US1] Registrar `Couldn't get messages from queue.` em `infra/sqs/service.go::Retrieve`
- [x] T004 [US1] Registrar `Couldn't delete messages from queue.` em `infra/sqs/service.go::DeleteMessages`
- [x] T005 [US1] Registrar `falha ao carregar configuração:` em `infra/sqs/config.go::NewSQSClient`
- [x] T006 [US1] Registrar `error on connect database` com `connection_string` em `infra/database/mysqldb/connection.go`
- [x] T007 [US1] Registrar erros de save/update/retrieve em `infra/database/mysqldb/service.go`
- [ ] T008 [US1] Evitar leitura de `cfg` após falha em `NewSQSClient` (OBS-01)
- [ ] T009 [US1] Adicionar teste com captura de log para os quatro cenários do consumer
- [ ] T010 [US1] Decidir o caminho do logger (`pkg/logger` no HEAD ou `pkg/zap/logger` no WIP) com `go.mod` coerente

**Checkpoint**: SC-001 e SC-002 verificáveis por teste determinístico.

---

## Fase 2: Correlação (US2 — lacuna)

**Objetivo**: tornar o `event_id` rastreável ponta a ponta.

- [x] T011 [US2] Registrar `event_id` do envelope no log do consumer
- [ ] T012 [US2] Definir um correlation id para o fluxo assíncrono e documentar sua origem
- [ ] T013 [US2] Propagar o correlation id para logs dos adapters SQS e MySQL
- [ ] T014 [US2] Decidir se o schema `daily_balances` recebe coluna de correlação (impacta spec 001)
- [ ] T015 [US2] Gerar/propagar `x-cid` no adaptador HTTP se a correlação também cobrir health

**Checkpoint**: um `event_id` conhecido aparece em todos os logs daquele processamento.

---

## Fase 3: Spans e métricas (US3 — lacuna)

**Objetivo**: instrumentar o caminho SQS → domínio → MySQL.

- [ ] T016 [US3] Decidir onde `tracer`/`logger` ficam após a migração (spec 005)
- [ ] T017 [US3] Definir spans para `Consumer::Process`, `Service::UpdateExistingBalance` e `Repository::SaveNewBalance`
- [ ] T018 [US3] Registrar interceptadores no Echo conforme spec 002, se aplicável
- [ ] T019 [US3] Adicionar coletor OTLP/Zipkin/Prometheus em spec de infraestrutura própria
- [ ] T020 [US3] Adicionar teste com tracer noop para manter a suíte determinística
- [ ] T021 [US3] Atualizar `spec.md`, `plan.md` e `platform.md` com os nomes de spans escolhidos

**Checkpoint**: rastro visível no ambiente local sem alterar regras de saldo.

---

## Fase 4: Ciclo de vida (US4 — lacuna)

**Objetivo**: iniciar e encerrar o worker de forma controlada.

- [ ] T022 [US4] Criar `cmd/main.go` com configuração, cliente SQS, repositório, consumer e servidor (spec 005, Fase 3)
- [ ] T023 [US4] Substituir `context.Background()` do loop por contexto cancelável injetado
- [ ] T024 [US4] Registrar `signal.Notify` para `SIGINT`/`SIGTERM`
- [ ] T025 [US4] Chamar `Repository.Close()` na raiz de composição
- [ ] T026 [US4] Adicionar `Close`/`Stop` ao adapter SQS e chamá-lo no shutdown
- [ ] T027 [US4] Chamar `Echo.Shutdown(ctx)` quando o servidor for iniciado
- [ ] T028 [US4] Definir timeout de shutdown e registrá-lo em `platform.md`
- [ ] T029 [US4] Decidir o destino de mensagens em voo no shutdown (reentrega SQS vs. confirmação)

**Checkpoint**: `SIGTERM` encerra loop, HTTP e adapters em ordem definida.

---

## Fase N: Consolidação

- [ ] T030 [P] Revisar `spec.md`, `plan.md` e `platform.md` após qualquer mudança de log ou ciclo de vida
- [ ] T031 Rodar `go build ./...`, `go test ./...` e `go vet ./...` após a Fase 0 da spec 005

## Dependências e Ordem de Execução

- T009 e T010 dependem do reparo do build (spec 003 / spec 005, Fase 0).
- T012-T015 dependem de decisão de contrato; mudanças no schema exigem atualização da spec 001.
- T016-T021 dependem da arquitetura de portas da spec 005 e de decisão de infraestrutura.
- T022 bloqueia T023-T029; a raiz de composição é pré-requisito para qualquer shutdown real.
- Nenhuma tarefa desta spec pode alterar cálculo de saldo ou contrato de eventos sem nova spec.
