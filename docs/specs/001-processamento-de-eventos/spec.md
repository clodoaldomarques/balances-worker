# Especificação da Funcionalidade: Processamento de Eventos e Saldo Diário

**Branch da funcionalidade**: `001-processamento-de-eventos`

**Criado**: 2026-11-22

**Status**: Rascunho AS-IS (derivado de `699bbe8`; divergências da working tree em [`../README.md`](../README.md))

**Entrada**: engenharia reversa de `internal/worker/infra/sqs/{service,config}.go`, `internal/worker/application/consumer/`, `internal/worker/domain/daily/` e do produtor `balances-api/internal/domain/accounts/events.go`

> **Escopo**: espelho `AS-IS` do caminho SQS → `Balance` → `daily_balances`. `INFERIDO` marca intenção deduzida; `OBS-xx` registra desvio/lacuna encontrado. Esta spec não prescreve mudanças — o reparo e a migração pertencem à spec 005.

## Contexto e Escopo

### Finalidade

O worker consome eventos de criação/atualização de conta e de processamento de entrada publicados pelo `balances-api`, converte cada payload em um snapshot de saldo diário (`daily.Balance`) e grava esse snapshot no MySQL. Quando o evento é posterior ao último saldo conhecido, os dias intermediários são preenchidos com o saldo anterior.

### Fronteiras do sistema

```mermaid
flowchart LR
    API[balances-api] -->|SNS: event_id/event_type/event_data/event_date| SNS[LocalStack / SNS]
    SNS -->|envelope com chave Message| SQS[Fila BALANCES_SQS_QUEUE]
    SQS -->|ReceiveMessage / DeleteMessageBatch| H[infra/sqs.Handler]
    H -->|map[receipt_handle]events.Event| C[application/consumer.Consumer]
    C -->|event_type| D[domain/daily.Service]
    D -->|SaveNewBalance / UpdateExistingBalance| R[infra/database/mysqldb.Repository]
    R --> DB[(MySQL daily_balances)]
```

### Responsabilidades

- Receber mensagens SQS e convertê-las no envelope de eventos.
- Despachar por `event_type` para o caso de uso de domínio.
- Calcular o saldo diário a partir de `limits` e `balances` do evento.
- Persistir o saldo e preencher dias ausentes até a data do evento.

### Fora do escopo

- Publicação dos eventos (responsabilidade do `balances-api`, fora deste repo).
- API HTTP de negócio; o worker expõe apenas o health check da spec 002.
- Consulta de saldo por período: a consulta SQL existe, mas os métodos ainda são stubs (US6).
- Cálculo de `impacts` de `process_entry`: o payload é recebido, mas não usado (INFERIDO: o evento já carrega o snapshot resultante).

### Atores e sistemas participantes

| Nome | Tipo | Papel |
|---|---|---|
| `balances-api` | Serviço externo | Publica `CreateAccountEvent`, `UpdateAccountEvent` e `ProcessEntryEvent` no SNS |
| SNS → SQS | Broker | Transporta o envelope; o adapter lê a chave `Message` do corpo |
| `consumer.Consumer` | Aplicação | Loop infinito de recebimento, despacho e exclusão de mensagens |
| `daily.Service` | Domínio | Regras de cálculo e preenchimento de saldos |
| `mysqldb.Repository` | Adapter | SQL e mapeamento da tabela `daily_balances` |

### Glossário

| Termo | Significado neste projeto |
|---|---|
| Saldo diário | Snapshot por `(date, account_id, org_id)` com três chaves de saldo calculadas |
| Snapshot | Estado dos saldos informado no próprio evento, não reconstruído a partir de lançamentos |
| `version` | Controle otimista: `UPDATE` só substitui linhas com versão menor |
| Receipt handle | Identificador da mensagem SQS usado como chave do mapa e para exclusão em lote |
| Fill | Inserção de saldos intermediários entre o último saldo e o evento atual |

## Cenários de Usuário e Testes *(obrigatório)*

### História de Usuário 1 — Receber um lote de mensagens da fila (Prioridade: P1)

Um operador precisa que o worker receba mensagens da fila configurada e mantenha o receipt handle de cada uma para confirmar o processamento.

**Por que esta prioridade**: sem o recebimento e o mapeamento corretos, nenhum evento chega ao domínio.

**Teste independente**: com um fake de `Queue`, devolver dois eventos e verificar que `Retrieve` foi chamado com o contexto do loop e que `DeleteMessages` recebe os dois handles.

**Cenários de aceitação**:

1. **Dado** `consumer.New(ctx)`, **Quando** o consumer é construído, **Então** ele cria `sqs.New(ctx, 10, 1)` e `*daily.NewService(mysqldb.NewRepository(ctx))` internamente.
2. **Dado** `Consumer.Start()`, **Quando** o loop executa, **Então** ele chama `c.sqs.Retrieve(context.Background())` — não o contexto recebido no construtor.
3. **Dado** o retorno de `Retrieve`, **Quando** as mensagens são iteradas, **Então** cada receipt handle vira chave de um mapa para o `events.Event` correspondente.
4. **Dado** um erro em `ReceiveMessage`, **Quando** `Handler.Retrieve` falha, **Então** ele registra `Couldn't get messages from queue.` com `queue` e `error`, devolve mapa vazio e o erro; o consumer apenas loga e continua o loop.
5. **Dado** `sqs.New(ctx, maxMessages, waitTime)`, **Quando** o `Handler` é montado, **Então** `maxMessages` e `waitTime` **não são atribuídos** ao struct, e `ReceiveMessageInput` usa os valores zero (OBS-02).
6. **Dado** qualquer mensagem processada, **Quando** o lote termina, **Então** `DeleteMessages` é chamado com **todos** os handles, inclusive os que falharam no processamento (OBS-03).

---

### História de Usuário 2 — Despachar por `event_type` (Prioridade: P1)

O consumer precisa transformar o evento genérico do envelope em um payload concreto e escolher a regra correta.

**Por que esta prioridade**: é a única fronteira entre o contrato de mensagens e o domínio de saldo.

**Teste independente**: com fakes de `Queue` e `daily.Service`, enviar um evento de cada um dos três tipos e verificar qual método do serviço foi chamado.

**Cenários de aceitação**:

1. **Dado** `event_type = create_account`, **Quando** o despacho ocorre, **Então** `processCreateAccount` converte `event_data` em `CreateAccountEvent` e chama `Service.CreateNewBalance`.
2. **Dado** `event_type = update_account` ou `process_entry`, **Quando** o despacho ocorre, **Então** o respectivo conversor chama `Service.UpdateExistingBalance`.
3. **Dado** `event_data`, **Quando** o conversor executa, **Então** ele faz `json.Marshal(e.Data)` seguido de `json.Unmarshal` na struct concreta; falha de qualquer etapa retorna o erro.
4. **Dado** um evento, **Quando** `Consumer.process` começa, **Então** registra log `event processed` com `event_id`, `event_type`, `event_data` e `event_date`.
5. **Dado** um `event_type` fora dos três conhecidos, **Quando** o mapa `eventFunc` é consultado, **Então** o valor é `nil` e a chamada seguinte gera `panic` — não há validação (OBS-04).

---

### História de Usuário 3 — Converter o payload em saldo diário (Prioridade: P1)

O domínio precisa transformar o snapshot recebido em uma entidade `Balance` com as três chaves canônicas.

**Por que esta prioridade**: é a regra de negócio central e o único ponto onde valores de saldo são produzidos.

**Teste independente**: com `limits[total_limit] = 100`, `balances[available] = 20`, `[savings] = 30` e `[blocked] = 5`, verificar `available_balance = 120`, `available_savings = 30`, `hold_funds = 5`.

**Cenários de aceitação**:

1. **Dado** um `CreateAccountEvent`, **Quando** `ToDailyBalance` é chamado, **Então** a data vem de `created_at`; com `UpdateAccountEvent`, de `updated_at`; com `ProcessEntryEvent`, de `created_at`.
2. **Dado** um timestamp, **Quando** a data é normalizada, **Então** ele é formatado como `2006-01-02`, interpretado novamente e convertido para UTC (`parseBalanceDate`).
3. **Dado** `calculate(limits, balances)`, **Quando** o mapa é montado, **Então** `available_balance = limits[total_limit] + balances[available]`, `available_savings = balances[savings]` e `hold_funds = balances[blocked]`.
4. **Dado** chaves ausentes em `limits` ou `balances`, **Quando** o mapa acessa o valor zero de `decimal.Decimal`, **Então** o cálculo usa zero — não há erro de validação.
5. **Dado** `max_limit`, `overdraft_limit` ou `Impacts`, **Quando** a conversão ocorre, **Então** esses campos são ignorados; apenas `total_limit`, `available`, `savings` e `blocked` participam do cálculo.
6. **Dado** um `version` no evento, **Quando** a entidade é construída, **Então** ele é copiado para `Balance.Version` e usado no controle otimista do `UPDATE`.
7. **Dado** um timestamp inválido, **Quando** `time.Parse` falha, **Então** o erro é descartado (`dt, _ :=`) e a data resultante é o zero value de `time.Time` (OBS-08).

---

### História de Usuário 4 — Persistir saldo e preencher dias ausentes (Prioridade: P1)

O caso de uso precisa gravar o primeiro saldo e manter a série diária contínua quando um evento chega depois de vários dias.

**Por que esta prioridade**: relatórios diários dependem de uma linha por dia, mesmo sem evento naquele dia.

**Teste independente**: com mock de `Repository`, simular último saldo em `2024-12-01` e novo saldo em `2024-12-10`; verificar nove chamadas a `SaveNewBalance` e nenhuma a `UpdateExistingBalance`.

**Cenários de aceitação**:

1. **Dado** um evento `create_account`, **Quando** `Service.CreateNewBalance` é chamado, **Então** ele delega diretamente a `Repository.SaveNewBalance`.
2. **Dado** um evento de atualização, **Quando** `Service.UpdateExistingBalance` é chamado, **Então** ele primeiro executa `RetrieveLastBalance(accountID, orgID)`; erro nessa consulta é propagado sem gravação.
3. **Dado** `old.Date.Before(new.Date) == false`, **Quando** a atualização é processada, **Então** `Repository.UpdateExistingBalance` é chamado com o novo saldo.
4. **Dado** `old.Date.Before(new.Date) == true`, **Quando** a atualização é processada, **Então** `FillMissingBalances` calcula `diff = horas/24`, arredonda com `math.Round` e executa `SaveNewBalance` para `i = 1..diff`.
5. **Dado** um dia intermediário, **Quando** `buildFillBalance` monta a entidade, **Então** ela recebe data `old.Date + i dias`, `account_id`/`org_id`/`balances`/`version` do saldo antigo; somente na data final os valores do novo saldo são usados.
6. **Dado** uma diferença superior a zero mas inferior a 12 horas, **Quando** `math.Round` arredonda para zero, **Então** nenhuma gravação ocorre e o novo saldo é perdido (OBS-05).
7. **Dado** uma falha no meio do preenchimento, **Quando** um `SaveNewBalance` retorna erro, **Então** o loop aborta e os dias já gravados permanecem — não há transação (OBS-06).
8. **Dado** a suíte `service_test.go`, **Quando** ela é executada, **Então** cobre quatro casos: sucesso no update, preenchimento de nove dias, erro no retrieve e erro no update.

---

### História de Usuário 5 — Gravar e consultar no MySQL (Prioridade: P1)

O adapter precisa traduzir a entidade de domínio para a tabela `daily_balances` usando as consultas fixas.

**Por que esta prioridade**: é a única persistência do worker; toda regra de saldo depende dela.

**Teste independente**: com MySQL local, gravar dois saldos com versões diferentes e verificar que o `UPDATE` com versão menor não altera a linha.

**Cenários de aceitação**:

1. **Dado** `mysqldb.Connect()`, **Quando** `sql.Open`/`db.Ping` falha, **Então** `logger.Fatal` registra `error on connect database` incluindo a string de conexão (OBS-09: exposição de credenciais nos logs).
2. **Dado** `mysqldb.NewRepository(ctx)`, **Quando** a conexão falha, **Então** ele loga `error on connect to database` e devolve um `Repository` com `db == nil`; o uso seguinte gera `panic` (OBS-07).
3. **Dado** `Repository.Close()`, **Quando** `db` é nil, **Então** `r.db.Close()` também gera `panic` — não há checagem (OBS-07).
4. **Dado** `SaveNewBalance`, **Quando** a instrução é preparada/executada, **Então** `INSERT_BALANCE` grava `date`, `account_id`, `org_id`, `balances` e `version`; falhas de `Prepare` são logadas com `balance`, `error` e `sql`.
5. **Dado** `UpdateExistingBalance`, **Quando** a instrução é executada, **Então** `UPDATE_BALANCE` usa `where date = ? and account_id = ? and org_id = ? and version < ?`, garantindo que versões antigas não sobrescrevam a atual.
6. **Dado** `RetrieveLastBalance`, **Quando** a linha é lida, **Então** `SELECT_LAST_BALANCE` ordena por `date DESC` com `limit 1` e o DTO é convertido via `toEntity()`.
7. **Dado** a conversão de DTO, **Quando** `buildBalanceTable`/`toEntity` executam, **Então** `commons.DecimalMap` e `map[string]decimal.Decimal` são atribuídos diretamente; datas dependem de `parseTime=True` na string de conexão.

---

### História de Usuário 6 — Consultar saldo por período (Prioridade: P3 — lacuna)

Um mantenedor precisa que a consulta por período esteja disponível para relatórios; hoje ela existe apenas como SQL declarado.

**Por que esta prioridade**: a consulta já está no adapter, mas os métodos ainda não entregam resultado — registrar isso evita pressupor contrato inexistente.

**Teste independente**: chamar `RetrieveBalanceByPeriod` com um intervalo válido e verificar o retorno observado no baseline (`nil, nil`).

**Cenários de aceitação**:

1. **Dado** `SELECT_BALANCES_BY_PERIOD`, **Quando** a consulta é inspecionada, **Então** ela filtra `account_id`, `org_id` e `date BETWEEN ? and ?`, ordenando por `date`.
2. **Dado** `Repository.RetrieveBalanceByPeriod`, **Quando** ele é chamado, **Então** retorna `nil, nil` sem executar o SQL (OBS-10).
3. **Dado** `Service.RetrieveBalanceByDate`, **Quando** ele é chamado, **Então** também retorna `nil, nil` (OBS-10).
4. **Dado** o consumer, **Quando** uma mensagem é processada, **Então** nenhum desses métodos é acionado.

---

### Casos Limite

- `events.Event` e `events.Type` não existem neste repo nem no `balances-api` importado (OBS-01): o código, como escrito, não compila.
- `New` do SQS descarta `maxMessages`/`waitTime` (OBS-02); `Start` usa `context.Background()` e não tem cancelamento.
- Mensagens com falha de processamento são excluídas da fila junto com as demais (OBS-03) — não há retry, DLQ nem visibilidade reajustada neste repo.
- `eventFunc` não trata tipo desconhecido (OBS-04); uma mensagem inesperada derruba o worker.
- `calculate` não usa `max_limit`, `overdraft_limit` nem `Impacts`.
- Preenchimento de dias não é transacional e arredonda diferenças inferiores a 12 horas para zero.
- `Repository` com `db == nil` e `Close()` sem checagem podem gerar `panic`.
- `logger.Fatal` registra a string de conexão com credenciais.
- `service_test.go` usa `gomock`/`testify` fora do `go.mod`; a suíte não executa no baseline.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O consumer DEVE receber mensagens via `Queue.Retrieve`, mantendo o receipt handle como chave do evento. *(US1)*
- **FR-002**: O adapter SQS DEVE converter o corpo da mensagem em `events.Event` a partir da chave `Message` do envelope. *(US1, IR-01)*
- **FR-003**: O consumer DEVE despachar `create_account`, `update_account` e `process_entry` para conversores distintos. *(US2)*
- **FR-004**: Os conversores DEVEM desserializar `event_data` em `CreateAccountEvent`, `UpdateAccountEvent` ou `ProcessEntryEvent`. *(US2)*
- **FR-005**: A conversão para `Balance` DEVE calcular `available_balance`, `available_savings` e `hold_funds` conforme a regra de `calculate`. *(US3, BR-01..BR-03)*
- **FR-006**: A data do saldo DEVE ser normalizada para `2006-01-02` em UTC. *(US3, BR-04)*
- **FR-007**: `CreateNewBalance` DEVE delegar a `SaveNewBalance`. *(US4)*
- **FR-008**: `UpdateExistingBalance` DEVE consultar o último saldo antes de decidir entre atualizar e preencher. *(US4, BR-05)*
- **FR-009**: `FillMissingBalances` DEVE gravar um saldo por dia entre o último saldo e o novo, reaproveitando os valores antigos até o penúltimo dia. *(US4, BR-06)*
- **FR-010**: `UPDATE_BALANCE` DEVE conter a condição `version < ?`. *(US5, BR-07)*
- **FR-011**: `SELECT_LAST_BALANCE` DEVE ordenar por `date DESC` e limitar a uma linha. *(US5)*
- **FR-012**: O adapter MySQL DEVE mapear `commons.DecimalMap` ↔ `map[string]decimal.Decimal` sem perder precisão. *(US5, NFR-01)*
- **FR-013**: Falhas de receive, processamento e delete DEVEM ser registradas com `logger.Error`, sem interromper o loop. *(US1, US2, NFR-02)*
- **FR-014**: `RetrieveBalanceByPeriod` e `RetrieveBalanceByDate` DEVEM permanecer documentados como não implementados no baseline; nenhum chamador pode assumir resultado. *(US6, OBS-10)*

### Entidades Principais

| Entidade | Campos | Origem |
|---|---|---|
| `events.Event` | `EventID`, `EventType`, `Data`, `EventDate` | Envelope SNS→SQS (tipo ausente no repo — OBS-01) |
| `CreateAccountEvent` | `AccountID`, `OrgID`, `ProgramID`, `Limits`, `Balances`, `CreatedAt`, `Status`, `Version` | `domain/daily/events.go` |
| `UpdateAccountEvent` | `AccountID`, `OrgID`, `ProgramID`, `Limits`, `Balances`, `Status`, `UpdatedAt`, `Version` | `domain/daily/events.go` |
| `ProcessEntryEvent` | `AccountID`, `OrgID`, `CorrelationID`, `ProcessingCode`, `ProgramID`, `Impacts`, `Limits`, `Balances`, `Version`, `CreatedAt` | `domain/daily/events.go` |
| `Balance` | `Date`, `AccountID`, `OrgID`, `Balances map[string]decimal.Decimal`, `Version` | `domain/daily/balance.go` |
| `Repository` (interface) | `SaveNewBalance`, `UpdateExistingBalance`, `RetrieveLastBalance`, `RetrieveBalanceByPeriod` | `domain/daily/interfaces.go` |

Regras de negócio observadas:

| ID | Regra | Rastreabilidade |
|---|---|---|
| BR-01 | `available_balance = limits[total_limit] + balances[available]`. | `events.go::calculate` |
| BR-02 | `available_savings = balances[savings]`. | `events.go::calculate` |
| BR-03 | `hold_funds = balances[blocked]`. | `events.go::calculate` |
| BR-04 | A data é truncada para o dia e convertida para UTC. | `events.go::parseBalanceDate` |
| BR-05 | Se a nova data não é posterior à última, a linha existente é atualizada. | `service.go::UpdateExistingBalance` |
| BR-06 | Se é posterior, gravam-se `(nova.Data - última.Data)` dias; o último usa os valores novos. | `service.go::FillMissingBalances`, `buildFillBalance` |
| BR-07 | `UPDATE` só substitui saldos com versão menor que a recebida. | `mysqldb/service.go::UPDATE_BALANCE` |
| BR-08 | `create_account` cria; `update_account` e `process_entry` atualizam/preenchem. | `consumer/service.go::eventFunc` |
| BR-09 | Valores monetários são `decimal.Decimal` do `shopspring/decimal`. | `balance.go`, `events.go`, `tables.go` |

## Critérios de Sucesso *(obrigatório)*

### Resultados Mensuráveis

- **SC-001**: 100% dos eventos `create_account` com payload válido resultam em uma chamada a `SaveNewBalance`.
- **SC-002**: Para último saldo em `2024-12-01` e novo em `2024-12-10`, ocorrem exatamente 9 chamadas a `SaveNewBalance` e zero a `UpdateExistingBalance`.
- **SC-003**: Todo `Balance` calculado contém exatamente as chaves `available_balance`, `available_savings` e `hold_funds`, com valores decimais exatos.
- **SC-004**: A data gerada para qualquer evento tem hora `00:00:00Z`.
- **SC-005**: 100% dos receipt handles retornados por `Retrieve` são enviados a `DeleteMessages`, inclusive os de eventos que falharam (comportamento AS-IS, risco OBS-03).
- **SC-006**: `RetrieveBalanceByPeriod` e `RetrieveBalanceByDate` retornam `nil, nil` no baseline — nenhuma spec anterior deve ser lida como contrato de consulta disponível.
- **SC-007**: `service_test.go` declara 4 casos de `UpdateExistingBalance`; a verificação automatizada só será possível após o reparo do build da spec 005.

## Suposições

- O produtor `balances-api` publica o envelope descrito em [`../platform.md`](../platform.md); o tipo `events.Event` era esperado de um pacote compartilhado que hoje não existe.
- `impacts` e os limites não usados foram mantidos no contrato porque fazem parte do payload publicado, ainda que ignorados pelo cálculo atual.
- A tabela `daily_balances` existe no MySQL de destino; o DDL não está versionado neste repo (spec 003).
- A suíte pretendida é determinística por mock; nenhum teste deve exigir LocalStack ou MySQL.
- Correções dos desvios OBS-01 a OBS-10 exigem spec própria ou a Fase 0/4 da spec 005; esta spec apenas as registra.
