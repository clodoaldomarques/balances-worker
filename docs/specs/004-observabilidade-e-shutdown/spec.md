# Especificação da Funcionalidade: Observabilidade e Desligamento Gracioso

**Branch da funcionalidade**: `004-observabilidade-e-shutdown`

**Criado**: 2026-11-22

**Status**: Rascunho AS-IS (derivado de `699bbe8`; divergências da working tree em [`../README.md`](../README.md))

**Entrada**: engenharia reversa de `internal/worker/application/consumer/service.go`, `internal/worker/infra/sqs/`, `internal/worker/infra/database/mysqldb/`, `internal/worker/infra/rest/server/server.go`, `scripts/docker/Dockerfile` e `cmd/`

> **Escopo**: espelho `AS-IS` de logs, correlação, spans, métricas e ciclo de vida. Onde o código não implementa algo, o item aparece como lacuna (`OBS-xx`). A spec 005 decide onde `tracer`/`logger` ficarão após a migração.

## Visão Geral

O worker registra logs estruturados com o logger do `core-sdk` (`Info`, `Error`, `Fatal` com `logger.Fields`) no consumer, nos adapters SQS e MySQL. **Não há** correlation id, spans OpenTelemetry, métricas, middlewares Echo, inicialização de telemetria nem desligamento gracioso: `cmd/` está vazio, `Consumer.Start()` é um loop infinito com `context.Background()` e `Repository.Close()` nunca é chamado.

## Cenários de Usuário e Testes *(obrigatório)*

### História de Usuário 1 — Registrar eventos e falhas em log (Prioridade: P1)

Um operador precisa localizar falhas de recebimento, processamento e persistência nos logs.

**Por que esta prioridade**: é o único mecanismo de diagnóstico disponível no baseline.

**Teste independente**: com um logger capturador, simular erro de `Retrieve`, erro de processamento e erro de `DeleteMessages`, verificando as três mensagens e seus campos.

**Cenários de aceitação**:

1. **Dado** `Consumer.process`, **Quando** um evento é recebido, **Então** registra `event processed` com `event_id`, `event_type`, `event_data` e `event_date` em `logger.Fields`.
2. **Dado** uma falha em `Queue.Retrieve`, **Quando** o consumer a recebe, **Então** registra `logger.Error(ctx, err.Error(), logger.Fields{})` e continua o loop.
3. **Dado** uma falha em `process`, **Quando** o conversor ou o serviço retorna erro, **Então** o consumer registra `logger.Error` e segue para a próxima mensagem.
4. **Dado** uma falha em `DeleteMessages`, **Quando** o batch delete retorna erro, **Então** o consumer registra `logger.Error` — a mensagem já foi processada, mas a falha não é retrada.
5. **Dado** o adapter SQS, **Quando** `ReceiveMessage` falha, **Então** ele registra `Couldn't get messages from queue.` com `queue` e `error` antes de devolver o erro.
6. **Dado** o adapter SQS, **Quando** `DeleteMessageBatch` falha, **Então** ele registra `Couldn't delete messages from queue.` com `queue` e `error` no **contexto armazenado no construtor**, não no contexto da chamada.
7. **Dado** o repositório MySQL, **Quando** `Prepare`, `QueryRow` ou a conexão falha, **Então** registra `logger.Error` com `balance`, `account`, `error` e/ou `sql`.
8. **Dado** `Connect` ou `NewSQSClient`, **Quando** a configuração falha, **Então** usam `logger.Fatal`; em `NewSQSClient`, os campos do log leem `cfg.Region` e `cfg.BaseEndpoint` mesmo após a falha (OBS-01).

---

### História de Usuário 2 — Correlacionar evento, log e banco (Prioridade: P2 — lacuna)

Um operador precisa ligar um `event_id` da fila aos logs e à linha gravada no MySQL.

**Por que esta prioridade**: sem correlação, o log `event processed` não pode ser associado a uma gravação específica durante uma investigação.

**Teste independente**: processar um evento com `event_id` conhecido e localizar esse valor em log, span e coluna de correlação — hoje apenas o log é verificável.

**Cenários de aceitação**:

1. **Dado** um evento, **Quando** `Consumer.process` loga, **Então** o campo `event_id` do envelope aparece no log.
2. **Dado** o mesmo evento, **Quando** `SaveNewBalance` é executado, **Então** nenhum identificador do evento é gravado na tabela — `daily_balances` não tem coluna de correlação (OBS-02).
3. **Dado** uma requisição HTTP à rota de health, **Quando** ela chega, **Então** nenhum `x-cid` é lido ou gerado; não há middleware que o propague (OBS-03).
4. **Dado** o logger do core-sdk, **Quando** os campos são montados, **Então** eles carregam dados de domínio/evento, mas não um correlation id padronizado.

---

### História de Usuário 3 — Emitir spans e métricas (Prioridade: P2 — lacuna)

Um operador precisa visualizar o caminho SQS → domínio → MySQL em traces e métricas.

**Por que esta prioridade**: o fluxo é assíncrono e cruza três components; sem spans não há latência por etapa nem propagação de contexto.

**Teste independente**: com coletor OTLP local, verificar spans nomeados no Zipkin — atualmente não há instrumentação nem coletor neste repo.

**Cenários de aceitação**:

1. **Dado** os imports do repo, **Quando** inspecionados, **Então** não há `core-sdk/pkg/tracer`, `pkg/opentelemetry` nem pacotes OpenTelemetry (OBS-04).
2. **Dado** `Consumer.process`, **Quando** o evento é processado, **Então** nenhum span é criado — o log Info é a única marca da etapa.
3. **Dado** `Service` e `Repository`, **Quando** executam, **Então** nenhum span é criado.
4. **Dado** `server.New()`, **Quando** o Echo é montado, **Então** não há `tracer.Interceptor()`, `logger.Interceptor()` nem `otelecho.Interceptor()` (OBS-05).
5. **Dado** o Dockerfile e `scripts/`, **Quando** examinados, **Então** não há configuração de coletor, Zipkin ou Prometheus neste repo (OBS-06).
6. **Dado** a suíte de testes, **Quando** executada, **Então** nenhum teste de telemetria existe; a verificação é apenas manual/inspecional.

---

### História de Usuário 4 — Iniciar e encerrar o processo (Prioridade: P1 — lacuna)

Um operador precisa que o worker pare de consumir e libere recursos ao receber um sinal de término.

**Por que esta prioridade**: o loop `Start()` não tem condição de saída; um `SIGTERM` interrompe o processo sem fechar a conexão MySQL e sem confirmar mensagens em voo.

**Teste independente**: enviar `SIGTERM` ao binário e verificar que o loop para, o HTTP encerra e `Repository.Close()` é chamado — nenhum desses passos existe hoje.

**Cenários de aceitação**:

1. **Dado** `cmd/`, **Quando** listado, **Então** está vazio: não há `main`, `signal.Notify` nem contexto de shutdown (OBS-07).
2. **Dado** `Consumer.Start()`, **Quando** ele é chamado, **Então** entra em `for { ... }` com `context.Background()`, sem `Done`, `cancel` ou timeout (OBS-08).
3. **Dado** `Repository.Close()`, **Quando** o código é inspecionado, **Então** o método existe em `mysqldb/service.go`, mas nenhum chamador o invoca (OBS-09).
4. **Dado** `sqs.Handler`, **Quando** inspecionado, **Então** não possui `Close` nem método de cancelamento (OBS-10).
5. **Dado** o servidor Echo, **Quando** o processo termina, **Então** não há `Shutdown`; `e.Start` sequer é chamado neste repo (spec 002).
6. **Dado** uma mensagem em processamento, **Quando** o processo é morto, **Então** ela pode ser reentregue pela SQS e processada novamente — não há idempotência local (spec 001).
7. **Dado** o Dockerfile, **Quando** a imagem é construída, **Então** o `ENTRYPOINT` aponta para um binário que ainda não pode ser gerado (spec 003).

---

### Casos Limite

- `logger.Fatal` encerra o processo; em `Connect` a chamada é seguida de `return nil, err`, que não é alcançada se `Fatal` chamar `os.Exit`.
- Na working tree, os imports de logger mudaram de `core-sdk/pkg/logger` (presente em `v0.5.12`) para `core-sdk/pkg/zap/logger` (ausente nessa versão) — WIP da spec 005, registrado em `platform.md`.
- O contexto usado por `DeleteMessages` é o do construtor do `Handler`; o de `Retrieve` é o passado por `Start` (`context.Background()`).
- Mensagens com falha são excluídas da fila (spec 001, OBS-03), então o log de erro pode ser o único vestígio da falha.
- Não há nível de log configurável, sampling, formatação própria ou sink configurado neste repo.
- Não há teste automatizado de logs, correlação, spans ou shutdown.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O sistema DEVE registrar `event processed` com `event_id`, `event_type`, `event_data` e `event_date` a cada evento. *(US1)*
- **FR-002**: Falhas de `Retrieve`, `process` e `DeleteMessages` DEVEM ser registradas com `logger.Error` sem parar o loop. *(US1)*
- **FR-003**: Falhas nos adapters SQS e MySQL DEVEM ser registradas com `logger.Error` e campos contextuais. *(US1)*
- **FR-004**: O baseline NÃO DEVE ser considerado como tendo correlation id, spans ou métricas — essas lacunas DEVEM permanecer documentadas. *(US2, US3, OBS-02..OBS-06)*
- **FR-005**: Nenhum middleware de observabilidade DEVE ser assumido na rota de health no baseline. *(US3, OBS-05)*
- **FR-006**: O baseline NÃO DEVE ser considerado como tendo desligamento gracioso; `Close`, `Shutdown` e tratamento de sinal são lacunas. *(US4, OBS-07..OBS-10)*
- **FR-007**: Toda mudança de caminho de logger, nível ou campos DEVE atualizar esta spec e `platform.md`. *(US1)*
- **FR-008**: A decisão sobre manter `tracer`/`logger` no core ou movê-los para as bordas pertence à spec 005; esta spec não a antecipa. *(US3)*

### Entidades Principais

- **Logger**: `core-sdk/pkg/logger` no HEAD (`pkg/zap/logger` na working tree), com `Fields`, `Info`, `Error`, `Fatal`.
- **Consumer**: `internal/worker/application/consumer.Consumer`, ponto onde o evento é logado e despachado.
- **Adapters**: `sqs.Handler` e `mysqldb.Repository`, responsáveis pelos logs de infraestrutura.
- **Ciclo de vida**: ausente; `cmd/`, `signal.Notify`, `Repository.Close` e `Echo.Shutdown` não formam um fluxo no baseline.

## Critérios de Sucesso *(obrigatório)*

### Resultados Mensuráveis

- **SC-001**: 100% dos eventos recebidos geram exatamente um log `event processed` com os quatro campos do envelope.
- **SC-002**: 100% das falhas de `Retrieve`, `process` e `DeleteMessages` geram um `logger.Error` e não interrompem o loop.
- **SC-003**: Nenhum log, span, coluna ou header contém um correlation id padronizado no baseline.
- **SC-004**: Zero imports de pacotes de tracing/métricas em `internal/worker/**`.
- **SC-005**: `Consumer.Start()` não possui condição de parada; nenhum chamador de `Repository.Close()` existe.
- **SC-006**: As lacunas OBS-01 a OBS-10 permanecem rastreáveis até serem resolvidas em spec própria ou na spec 005.

## Suposições

- O logger do `core-sdk` grava em stdout/stderr com formatação estruturada; a configuração de saída é responsabilidade da biblioteca.
- `event_id` do envelope é o identificador mais estável disponível para diagnóstico no baseline, embora não seja um correlation id de request.
- A versão `v0.5.12` do core-sdk é a referência para decidir qual caminho de import compila.
- A ausência de coletor OTLP neste repo é intencional; a família ledger possui configuração equivalente em outros repos.
- Correções de OBS-01 a OBS-10 não alteram regras de saldo (spec 001) nem o contrato de health (spec 002).
