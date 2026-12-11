# Tarefas: Processamento de Eventos e Saldo Diário

**Branch**: `001-processamento-de-eventos` | **Repo**: `github.com/clodoaldomarques/balances-worker`

**Entrada**: [spec.md](spec.md) e [plan.md](plan.md) deste diretório.

**Convenção**: `[x]` = comportamento **já implementado** em `699bbe8`; `[ ]` = lacuna identificada na engenharia reversa. Nenhuma tarefa `[ ]` altera regra de negócio sem atualizar esta spec.

**Formato**: `[ID] [P?] [US] Descrição com caminho exato do arquivo`.

## Fase 1: Recebimento SQS (US1)

**Objetivo**: receber o lote e expor os eventos ao consumer.

- [x] T001 [US1] Construir `sqs.Handler` em `internal/worker/infra/sqs/service.go` com `ctx`, cliente e URL da fila
- [x] T002 [US1] Implementar `Retrieve` com `ReceiveMessage` e mapeamento `receiptHandle → events.Event`
- [x] T003 [US1] Implementar `messageToEvent` lendo a chave `Message` do corpo da mensagem
- [x] T004 [US1] Implementar `DeleteMessages` com `DeleteMessageBatch` e IDs sequenciais
- [x] T005 [US1] Criar `NewSQSClient` em `internal/worker/infra/sqs/config.go` via `aws.NewCustomConfig`
- [x] T006 [US1] Declarar a interface `Queue` e o `go:generate` em `internal/worker/application/consumer/interfaces.go`
- [ ] T007 [US1] Atribuir `maxMessages` e `waitTime` no construtor de `sqs.Handler` (OBS-02)
- [ ] T008 [US1] Definir a origem dos tipos `events.Event`/`events.Type` para que o adapter compile (OBS-01)
- [ ] T009 [US1] Testar o adapter com fake do cliente SQS, sem LocalStack

**Checkpoint**: `Retrieve` e `DeleteMessages` compilam e são exercitados por teste determinístico.

---

## Fase 2: Despacho e conversão (US2, US3)

**Objetivo**: transformar o envelope em `Balance` e escolher o caso de uso.

- [x] T010 [US2] Implementar o loop `Consumer.Start()` com `Retrieve`, processamento e delete em lote
- [x] T011 [US2] Registrar o mapa `eventFunc` para os três tipos de evento
- [x] T012 [US2] Implementar `processCreateAccount`, `processUpdateAccount` e `processProcessEntry` com `Marshal`/`Unmarshal`
- [x] T013 [US2] Registrar o log `event processed` com os quatro campos do envelope
- [x] T013a [US2] Declarar os três tipos de evento e as constantes em `internal/worker/domain/daily/events.go`
- [x] T014 [US3] Implementar `ToDailyBalance` para os três eventos
- [x] T015 [US3] Implementar `calculate` com `total_limit`, `available`, `savings` e `blocked`
- [x] T016 [US3] Implementar `parseBalanceDate` com layout `2006-01-02` e UTC
- [x] T017 [US3] Declarar `Balance` e as chaves `AvailableBalance`, `AvailableSavings`, `Holdfunds`
- [ ] T018 [US2] Rejeitar/logar `event_type` desconhecido em vez de chamar `nil` (OBS-04)
- [ ] T019 [US3] Propagar erro de parse de data ou validar o formato recebido (OBS-08)
- [ ] T020 [US3] Adicionar teste de conversão com valores decimais e datas borderline

**Checkpoint**: os três despachos produzem o mesmo `Balance` para o mesmo `event_data`.

---

## Fase 3: Regra de saldo (US4)

**Objetivo**: gravar e preencher a série diária.

- [x] T021 [US4] Implementar `Service.CreateNewBalance` delegando a `SaveNewBalance`
- [x] T022 [US4] Implementar `UpdateExistingBalance` com `RetrieveLastBalance` e decisão por data
- [x] T023 [US4] Implementar `FillMissingBalances` com `math.Round(diff)` e loop de inserts
- [x] T024 [US4] Implementar `buildFillBalance` com valores antigos nos dias intermediários
- [x] T025 [US4] Declarar a interface `Repository` e o `go:generate` em `internal/worker/domain/daily/interfaces.go`
- [x] T026 [US4] Regenerar `internal/worker/domain/daily/mock.go` a partir da interface
- [x] T027 [US4] Cobrir 4 cenários em `service_test.go` (update, 9 dias, erro de retrieve, erro de update)
- [ ] T028 [US4] Substituir o arredondamento por comparação de datas para não perder saldos com menos de 12h (OBS-05)
- [ ] T029 [US4] Tornar o preenchimento atômico ou documentar compensação para falha parcial (OBS-06)
- [ ] T030 [US4] Executar a suíte após o reparo do build da spec 005

**Checkpoint**: os 4 cenários de `service_test.go` passam sem MySQL.

---

## Fase 4: Persistência MySQL (US5, US6)

**Objetivo**: mapear a entidade para `daily_balances` e registrar consultas.

- [x] T031 [US5] Implementar `Connect` com `sql.Open`, `Ping` e string de conexão do `config`
- [x] T032 [US5] Declarar `INSERT_BALANCE`, `UPDATE_BALANCE`, `SELECT_LAST_BALANCE` e `SELECT_BALANCES_BY_PERIOD`
- [x] T033 [US5] Implementar `SaveNewBalance`, `UpdateExistingBalance` e `RetrieveLastBalance`
- [x] T034 [US5] Implementar `Balance`, `toEntity` e `buildBalanceTable` em `tables.go`
- [x] T035 [US5] Registrar logs estruturados nas falhas de prepare e query
- [x] T036 [US6] Declarar `RetrieveBalanceByPeriod` e `Service.RetrieveBalanceByDate` como stubs
- [ ] T037 [US5] Retornar erro de conexão em `NewRepository` em vez de `db == nil` (OBS-07)
- [ ] T038 [US5] Proteger `Close()` contra `db == nil` (OBS-07)
- [ ] T039 [US5] Remover credenciais dos campos de log de `Connect` (OBS-09)
- [x] T040 [US6] Implementar as consultas por período em spec própria e atualizar esta spec — ver [spec 006](../006-consulta-saldo-por-periodo/spec.md)

**Checkpoint**: nenhuma consulta muda sem atualização do plano e da spec.

---

## Fase N: Consolidação

- [ ] T041 [P] Manter `spec.md`, `plan.md` e `platform.md` alinhados a qualquer mudança de regra
- [ ] T042 Rodar `go test ./...` e `go build ./...` após a Fase 0 da spec 005

## Dependências e Ordem de Execução

- T008 bloqueia a compilação das Fases 1 e 2; é tratada na Fase 0 da spec 005.
- T010 depende de T002/T003; T014 depende de T013a.
- T021-T027 dependem da regra de conversão (T014-T016).
- T031-T036 dependem da entidade `Balance` (T017) e do contrato da interface (T025).
- T030 depende do reparo de dependências em `go.mod`/`go.sum` (spec 003/005).
