# Plano de Implementação: API de Health Check

**Branch**: `002-api-de-health` | **Data**: 2026-11-22 | **Spec**: [spec.md](spec.md)

**Entrada**: especificação derivada de `internal/worker/infra/rest/server/server.go`, `config/config.go`, `scripts/docker/Dockerfile` e `README.md`.

**Nota**: este plano descreve decisões **já presentes** no código. O servidor existe como biblioteca; não há binário que o execute.

## Resumo

Um único handler Echo (`HealthCheck`) responde a `GET /` com um JSON fixo. A função `New()` configura as rotas e devolve o `*echo.Echo`. Não há middlewares, sondas de prontidão, bind de porta nem graceful shutdown no baseline.

## Contexto Técnico

**Linguagem/Versão**: Go `1.26.1` (`go.mod`)

**Dependências principais**: Echo `v4.15.2` (marcado como `// indirect`, mas importado diretamente)

**Armazenamento**: nenhum; a rota não consulta dependências

**Testes**: nenhum teste de HTTP neste repo; `httptest` é a verificação sugerida

**Plataforma alvo**: container Linux; Dockerfile expõe `5001`, config default é `5000`

**Restrições**: `cmd/` vazio, sem `main`; sem CI e sem contrato OpenAPI

**Escopo**: 1 rota, 1 handler, 1 construtor

## Verificação da Constituição

| Princípio | Situação | Evidência |
|---|---|---|
| I. Separação em camadas | Passa | Servidor isolado em `infra/rest/server`, sem dependência de domínio |
| II. O domínio valida, a interface transporta | N/A | Rota não transporta dados de domínio |
| III. Configuração singleton | Atenção | `APP_PORT` existe no config, mas não é usada pelo pacote `server` |
| IV. Observabilidade no request | Falha | Nenhum middleware registrado; ver spec 004 |
| V. Consultas no modelo de dados | N/A | Sem acesso a dados |
| VI. Testes determinísticos | Atenção | Nenhum teste; `httptest` não exige serviços externos |
| VII. Infraestrutura como código | Atenção | Dockerfile presente, mas aponta para `cmd/worker/main.go` inexistente |

## Estrutura do Projeto

### Documentação (esta funcionalidade)

```text
docs/specs/002-api-de-health/
├── spec.md
├── plan.md
└── tasks.md
```

### Código-fonte (baseline)

```text
internal/worker/infra/rest/server/server.go  # Server, New, routes, HealthCheck
config/config.go                             # AppPort (não usado pelo server)
scripts/docker/Dockerfile                    # EXPOSE 5001
cmd/                                         # vazio: nenhum main
```

## Detalhamento do código

```text
server.New()
 ├── echo.New()
 ├── routes(e)
 │    └── e.GET("/", HealthCheck)
 └── return e

HealthCheck(c)
 └── c.JSON(200, {"data": "Server is up and running"})
```

| Elemento | Tipo | Status |
|---|---|---|
| `Server.http` | `*echo.Echo` | Declarado, não usado |
| `New()` | `func() *echo.Echo` | Implementado |
| `routes()` | `func(*echo.Echo)` | Uma rota |
| `HealthCheck()` | `func(echo.Context) error` | JSON fixo |
| Middlewares | — | Ausentes |
| `e.Start(...)` | — | Ausente |
| `e.Shutdown(...)` | — | Ausente |

## Complexidade Conhecida

| Desvio | Por que existe | Alternativa mais simples considerada |
|---|---|---|
| OBS-01: `Server` não usado | Construtor devolve o Echo diretamente | Usar `*Server` como tipo de retorno na spec 005 |
| OBS-02: apenas `/` | Nunca foram criadas sondas separadas | Adicionar `/health/live` e `/health/ready` com porta injetada |
| OBS-03: sem `HealthChecker` | Nenhum verificador no repo | Definir porta no core e injetar no adaptador HTTP (spec 005) |
| OBS-04: porta divergente | Dockerfile e config evoluíram separadamente | Unificar em `APP_PORT` |
| OBS-05: sem `main` | Worker nunca foi completado | Criar `cmd/main.go` na Fase 3 da spec 005 |
| OBS-06: sem shutdown | Depende de `main` | Registrar sinais e chamar `Shutdown` na raiz de composição |

## Verificação

```bash
# inspeção estática disponível hoje
grep -n 'e.GET\|func New\|func HealthCheck' internal/worker/infra/rest/server/server.go

# verificação sugerida (após incluir teste com httptest)
go test ./internal/worker/infra/rest/server -run TestHealthCheck
```

## Dependências e Ordem de Execução

- FR-003 depende apenas do Echo; pode ser verificado isoladamente com `httptest`.
- A execução real da rota depende da criação do composition root (spec 005, Fase 3).
- Sondas de prontidão dependem de um `HealthChecker` e dos adapters de MySQL/SQS (spec 001 e 005).
- Middlewares e desligamento gracioso são tratados na spec 004 e na spec 005.
