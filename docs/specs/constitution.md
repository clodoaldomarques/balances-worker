# Convenção Arquitetural — `balances-worker`

**Versão**: 1.0 | **Data**: 2026-11-22 | **Origem**: spec `005-hexagonal-adapters`

## Regra de dependência

O código de negócio vive em `internal/core/daily/**` e **não depende** de adaptadores, infraestrutura, SDK de nuvem, Echo, `config` nem de `database/sql`.

A dependência aponta sempre **do adaptador para o core**:

```text
cmd/main.go (composition root)
        │
        ├── internal/adapters/inbound/sqs        ──► ports.BalanceEventQueue
        │                                        ──► ports.ProcessBalanceEventUseCase
        │                                        ──► ports.HealthChecker
        │
        ├── internal/adapters/inbound/http/daily  ──► ports.RetrieveBalanceByPeriodUseCase
        │
        ├── internal/adapters/inbound/http/server ──► ports.HealthChecker
        │
        └── internal/adapters/outbound/mysql     ──► ports.DailyBalanceRepository
                                                  ──► ports.HealthChecker

internal/core/daily/application ──► ports + domain
internal/core/daily/ports       ──► domain
internal/core/daily/domain      ──► (somente bibliotecas de domínio)
```

## Portas

| Porta | Tipo | Definição |
|---|---|---|
| `ProcessBalanceEventUseCase` | entrada | `internal/core/daily/ports/inbound.go` |
| `BalanceEventQueue` | entrada | `internal/core/daily/ports/inbound.go` |
| `RetrieveBalanceByPeriodUseCase` | entrada | `internal/core/daily/ports/inbound.go` |
| `DailyBalanceRepository` | saída | `internal/core/daily/ports/outbound.go` |
| `HealthChecker` | saída | `internal/core/daily/ports/outbound.go` |

`Event`, `Type` e os payloads de conta permanecem no domínio: são contrato de negócio, não DTO de adaptador. O adaptador SQS apenas converte o corpo da mensagem no envelope e dirige o caso de uso; o despacho e o cálculo vivem no core.

## Composição

`cmd/main.go` é o único lugar que conhece adapters concretos e `config`. Ele cria config, cliente SQS, conexão MySQL, repositório, caso de uso, consumer, handler de consulta e servidor uma única vez, injetando as dependências. No shutdown, fecha o pool MySQL e o adapter SQS. Nenhum adapter chama `config.New()` nem constrói outros adapters.

## Borda HTTP e tenant

O servidor aplica `auth.InterceptorWithConfig` do `core-sdk` antes das rotas de negócio. Apenas `GET /` é público; as demais rotas exigem `x-tenant`, o header confiável injetado pelo Kong. O worker não valida JWT: ele confia no gateway e usa o tenant como `org_id`, sem aceitar `org_id` da query string. A defesa em profundidade existe para impedir acesso cruzado, mas o Service deve permanecer interno (`ClusterIP`) para que o header não possa ser forjado por chamadas diretas.

## Validação

| Comando | Objetivo |
|---|---|
| `make arch-check` | falha com arquivo e linha se o core importar pacotes proibidos ou se houver composição fora de `cmd/` e dos adapters |
| `go test ./...` | suíte de domínio/caso de uso, contrato com fake in-memory, consumer SQS e health HTTP com fakes |
| `go build ./...` / `go vet ./...` | compilação e análise estática |
| `go generate ./internal/core/daily/...` | regenera os mocks ao lado das portas |

## Desvios registrados

- `logger` permanece dentro do caso de uso nesta spec; decorators nas bordas são Fase 4.
- Comportamentos congelados das specs `001`-`004` não foram corrigidos: `context.Background()` no loop, parâmetros `maxMessages`/`waitTime` não aplicados no `ReceiveMessage`, exclusão de mensagens com falha de processamento e `event_type` desconhecido sem validação. A consulta por período, antes um stub, foi implementada pela spec `006`.
- `T017` (mapeamento de erros de domínio para HTTP) é não aplicável: o único endpoint do worker sempre responde `200` com o mesmo payload, e não expõe erros de domínio.
- O `Dockerfile` continua copiando `cmd/worker/main.go` (caminho histórico inexistente); a correção de imagem fica fora desta spec, conforme o congelamento de bugs documentados.
- Os envelope e payloads de eventos, as consultas MySQL e o contrato HTTP permanecem inalterados.
