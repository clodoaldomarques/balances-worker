# Especificação da Funcionalidade: API de Health Check

**Branch da funcionalidade**: `002-api-de-health`

**Criado**: 2026-11-22

**Status**: Rascunho AS-IS (derivado de `699bbe8`; divergências da working tree em [`../README.md`](../README.md))

**Entrada**: engenharia reversa de `internal/worker/infra/rest/server/server.go`, `config/config.go`, `scripts/docker/Dockerfile` e `README.md`

> **Escopo**: espelho `AS-IS` da única rota HTTP do repo. `INFERIDO` marca intenção deduzida; `OBS-xx` registra lacuna. Não há contrato OpenAPI versionado neste repo.
>
> **Atualização posterior**: a [spec 007](../007-api-consulta-saldo-por-periodo/spec.md) adiciona `GET /v1/balances/daily` ao mesmo servidor. O contrato de `GET /` descrito aqui permanece inalterado.

## Visão Geral

O servidor Echo expõe **uma única rota**, `GET /`, que responde `200` com `{"data":"Server is up and running"}`. Não há rotas de negócio, middlewares, sondas de prontidão nem código que efetivamente escute em uma porta: `server.New()` devolve o `*echo.Echo` configurado, mas nenhum `main` o utiliza.

| Método | Caminho | Finalidade | Sucesso | Falha |
|---|---|---|---|---|
| `GET` | `/` | Indicar que o processo HTTP está ativo | `200` + JSON fixo | — |

## Cenários de Usuário e Testes *(obrigatório)*

### História de Usuário 1 — Responder à sonda de liveness (Prioridade: P1)

Um orquestrador precisa de uma resposta HTTP simples para saber que o servidor está no ar.

**Por que esta prioridade**: é o único comportamento HTTP implementado e a base para qualquer verificação de disponibilidade.

**Teste independente**: instanciar `echo` via `server.New()`, usar `httptest` com `GET /` e verificar status e corpo.

**Cenários de aceitação**:

1. **Dado** `server.New()`, **Quando** a função é chamada, **Então** ela cria `echo.New()`, registra as rotas e devolve o `*echo.Echo`.
2. **Dado** o servidor configurado, **Quando** `GET /` é chamado, **Então** `HealthCheck` responde `http.StatusOK` com `c.JSON`.
3. **Dado** qualquer dependência externa indisponível (MySQL, SQS), **Quando** `GET /` é chamado, **Então** a resposta continua `200` — nenhuma dependência é consultada.
4. **Dado** o struct `Server`, **Quando** o código é inspecionado, **Então** ele contém apenas o campo `http *echo.Echo` e **não é usado** por `New()` (OBS-01).

---

### História de Usuário 2 — Manter o contrato de resposta estável (Prioridade: P2)

Consumidores da sonda podem depender do formato do corpo, mesmo que ele seja apenas informativo.

**Por que esta prioridade**: o corpo é fixo no código e mudá-lo é uma quebra de contrato observável.

**Teste independente**: chamar `GET /` e comparar o corpo exato com `{"data":"Server is up and running"}` e o `Content-Type` de JSON.

**Cenários de aceitação**:

1. **Dado** uma requisição bem-sucedida, **Quando** o handler responde, **Então** o corpo é `{"data":"Server is up and running"}` (sem newline acrescentado pelo código).
2. **Dado** o mesmo handler, **Quando** chamado por qualquer método diferente de GET, **Então** o Echo responde `405`/`404` conforme o roteador — não há handler alternativo.
3. **Dado** um cliente HTTP, **Quando** ele lê o cabeçalho da resposta, **Então** o tipo de conteúdo é application/json (produzido por `c.JSON`).
4. **Dado** uma alteração nessa mensagem, **Quando** ela for proposta, **Então** esta spec e o teste devem ser atualizados no mesmo commit.

---

### História de Usuário 3 — Verificar prontidão (Prioridade: P2 — lacuna)

Um orquestrador precisa saber se o worker consegue processar eventos antes de direcionar trabalho a ele.

**Por que esta prioridade**: a rota atual só prova que o servidor HTTP responde; não verifica MySQL nem a fila SQS, que são essenciais ao fluxo da spec 001.

**Teste independente**: com a fila fora do ar, chamar uma rota de prontidão e verificar `503` — atualmente não há rota nem verificador.

**Cenários de aceitação**:

1. **Dado** `server.routes()`, **Quando** as rotas são registradas, **Então** apenas `GET /` existe (OBS-02).
2. **Dado** o pacote `rest/server`, **Quando** inspecionado, **Então** não há `HealthChecker`, `Liveness`, `Readiness` nem `context.WithTimeout` (OBS-03).
3. **Dado** MySQL indisponível, **Quando** `GET /` é chamado, **Então** o status continua `200` — a falha não é detectada.
4. **Dado** uma futura sonda de prontidão, **Quando** ela for implementada, **Então** deve reutilizar adapters injetados, sem criar novos clientes por requisição.

---

### História de Usuário 4 — Escutar porta e desligar o servidor (Prioridade: P2 — lacuna)

Um operador precisa que o binário inicie o servidor na porta configurada e o encerre de forma ordenada.

**Por que esta prioridade**: hoje não há composition root; o Dockerfile define uma porta diferente do default do `config`.

**Teste independente**: iniciar o binário e chamar `GET /` em `APP_PORT`; atualmente o repositório não contém `main`, então o cenário não é executável.

**Cenários de aceitação**:

1. **Dado** `config.New()`, **Quando** `APP_PORT` não é definida, **Então** o valor é `5000`.
2. **Dado** o Dockerfile, **Quando** ele é lido, **Então** declara `EXPOSE 5001` — divergência com o default `5000` (OBS-04).
3. **Dado** o repositório, **Quando** `cmd/` é inspecionado, **Então** está vazio; ninguém chama `e.Start` ou `e.StartServer` (OBS-05).
4. **Dado** o `Dockerfile`, **Quando** o build é feito, **Então** ele tenta copiar `cmd/worker/main.go`, arquivo inexistente (OBS-05, detalhes na spec 003).
5. **Dado** o servidor, **Quando** um sinal de término chega, **Então** não há `Shutdown`, wait group ou tratamento de sinal neste repo (OBS-06; ver spec 004).

---

### Casos Limite

- `New()` devolve `*echo.Echo`, não `*Server`: o tipo `Server` existe, mas não participa da API pública.
- `routes()` não registra middlewares de tracer, logger, recuperação ou instrumentação OTel.
- Não há autenticação nem validação de headers; a rota é pública.
- Não há teste automatizado das rotas neste repo.
- O README documenta `go run ./...`, que falha por ausência de pacote `main`.
- O erro retornado por `c.JSON` é propagado ao Echo; não há handler de erro customizado.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O sistema DEVE registrar exatamente a rota `GET /` em `server.routes()`. *(US1, US3)*
- **FR-002**: `server.New()` DEVE criar um `echo.Echo`, chamar `routes()` e devolvê-lo. *(US1)*
- **FR-003**: `GET /` DEVE responder `200` com `{"data":"Server is up and running"}`. *(US1, US2)*
- **FR-004**: A rota NÃO DEVE consultar MySQL, SQS ou qualquer outra dependência externa. *(US1, US3)*
- **FR-005**: O baseline NÃO DEVE ser lido como tendo sondas `/health/live` ou `/health/ready`; elas não existem. *(US3, OBS-02)*
- **FR-006**: A porta do servidor DEVE vir de `APP_PORT` (default `5000`) quando houver composition root. *(US4)*
- **FR-007**: O comportamento observável da rota NÃO PODE mudar sem atualizar esta spec. *(US2)*

### Entidades Principais

- **Echo**: `github.com/labstack/echo/v4`, criado em `server.New()`.
- **Server**: `internal/worker/infra/rest/server.Server`, struct com campo `http *echo.Echo` — não utilizada no baseline.
- **HealthCheck**: `func(c echo.Context) error`, handler da rota `/`.
- **Config**: `config.New().AppPort`, lida em nenhum lugar do pacote `server` no baseline.

## Critérios de Sucesso *(obrigatório)*

### Resultados Mensuráveis

- **SC-001**: `GET /` responde `200` com o corpo exato `{"data":"Server is up and running"}` em 100% das chamadas com o Echo no ar.
- **SC-002**: `server.routes()` registra exatamente uma rota.
- **SC-003**: Nenhuma chamada HTTP à rota provoca consulta a MySQL ou SQS.
- **SC-004**: `GET /` continua `200` com MySQL e AWS_ADDRESS inválidos.
- **SC-005**: As lacunas OBS-01 a OBS-06 permanecem documentadas até serem resolvidas em spec própria ou na spec 005.

## Suposições

- Um orquestrador interpreta `200` como "processo ativo"; não há SLO ou probe Kubernetes neste repo.
- O corpo JSON é informativo e não carrega estado de dependências.
- A divergência de portas (`APP_PORT=5000` vs `EXPOSE 5001`) será resolvida quando o composition root da spec 005 existir.
- A ausência de middlewares é intencional no baseline; telemetria e shutdown são tratados na spec 004.
- Nenhum teste automatizado das rotas existe no baseline; um teste com `httptest` é a forma mais simples de verificar SC-001 a SC-004.
