# Plano de Implementação: Observabilidade e Desligamento Gracioso

**Branch**: `004-observabilidade-e-shutdown` | **Data**: 2026-11-22 | **Spec**: [spec.md](spec.md)

**Entrada**: especificação derivada de `consumer`, `infra/sqs`, `infra/database/mysqldb`, `infra/rest/server`, `scripts/docker/Dockerfile` e `cmd/`.

**Nota**: este plano descreve decisões **já presentes** no código. As seções de telemetria e ciclo de vida registram ausências, não intenção implementada.

## Resumo

O único mecanismo de observabilidade é o logger estruturado do `core-sdk`, usado no consumer e nos adapters. Não há correlação, spans, métricas ou middlewares. O processo não tem ponto de entrada versionado, o consumer roda em loop infinito com `context.Background()` e a conexão MySQL nunca é fechada explicitamente.

## Contexto Técnico

**Linguagem/Versão**: Go `1.26.1` (`go.mod`)

**Dependências principais**: `core-sdk/pkg/logger` (`pkg/zap/logger` na working tree); `pkg/tracer` e `pkg/opentelemetry` existem no módulo, mas não são importados

**Armazenamento**: nenhum campo de correlação em `daily_balances`; a tabela está descrita em `platform.md`

**Testes**: nenhum teste de logs/telemetria/shutdown

**Plataforma alvo**: container Linux sem `HEALTHCHECK`; sem manifests Kubernetes neste repo

**Restrições**: `cmd/` vazio; loop sem cancelamento; `logger.Fatal` encerra o processo; build quebrado no baseline

**Escopo**: 3 categorias de log no consumer, logs em 2 adapters, 0 spans, 0 sinais tratados

## Verificação da Constituição

| Princípio | Situação | Evidência |
|---|---|---|
| I. Separação em camadas | Passa | Logs ficam no consumer e nos adapters |
| II. O domínio valida, a interface transporta | Passa | Nenhuma regra de saldo depende de log |
| III. Configuração singleton | Passa | Adapters leem `config.New()`; não há config de log neste repo |
| IV. Observabilidade no request | Falha documentada | Sem `x-cid`, spans ou middlewares; desvio aceito no baseline |
| V. Consultas no modelo de dados | Passa | Logs de SQL incluem a consulta literal |
| VI. Testes determinísticos | Atenção | Nenhum teste de observabilidade; a captura de log não exige serviços externos |
| VII. Infraestrutura como código | Falha documentada | Sem coletor, probes ou `HEALTHCHECK` |

## Estrutura do Projeto

### Documentação (esta funcionalidade)

```text
docs/specs/004-observabilidade-e-shutdown/
├── spec.md
├── plan.md
└── tasks.md
```

### Código-fonte (baseline)

```text
internal/worker/application/consumer/service.go        # logs Info/Error, loop sem fim
internal/worker/infra/sqs/service.go                   # logs de Receive/Delete
internal/worker/infra/sqs/config.go                    # logger.Fatal na config AWS
internal/worker/infra/database/mysqldb/connection.go   # logger.Fatal + connection_string
internal/worker/infra/database/mysqldb/service.go      # logs de connect/prepare/query
internal/worker/infra/rest/server/server.go            # sem middlewares
cmd/                                                   # vazio
scripts/docker/Dockerfile                              # ENTRYPOINT, sem HEALTHCHECK
```

## Mapa de logs

| Local | Nível | Mensagem / campos |
|---|---|---|
| `consumer.process` | Info | `event processed` — `event_id`, `event_type`, `event_data`, `event_date` |
| `consumer.Start` (retrieve) | Error | `err.Error()` — sem campos |
| `consumer.Start` (process) | Error | `err.Error()` — sem campos |
| `consumer.Start` (delete) | Error | `err.Error()` — sem campos |
| `sqs.Retrieve` | Error | `Couldn't get messages from queue.` — `queue`, `error` |
| `sqs.DeleteMessages` | Error | `Couldn't delete messages from queue.` — `queue`, `error` |
| `sqs.NewSQSClient` | Fatal | `falha ao carregar configuração:` — `error`, `AwsRegion`, `AwsAddress` |
| `mysqldb.Connect` | Fatal | `error on connect database` — `error`, `connection_string` |
| `mysqldb.NewRepository` | Error | `error on connect to database` — `error` |
| `mysqldb` (save/update/retrieve) | Error | `error on save/update/retrieve ...` — `balance`, `account`, `error`, `sql` |

## Lacunas de telemetria e ciclo de vida

| Lacuna | Evidência no código | Efeito operacional |
|---|---|---|
| Sem correlation id | Nenhum `x-cid`, `cid` ou coluna de correlação | Logs não ligam eventos a gravações |
| Sem spans | Nenhum import de `tracer`/OTel | Sem latência por etapa ou propagação de contexto |
| Sem métricas | Nenhum exportador/coletor neste repo | Sem sinal de taxa de falha ou vazão |
| Sem middlewares | `routes()` registra apenas `GET /` | Telemetria HTTP inexistente |
| Sem `main` | `cmd/` vazio | Sem startup, sinais ou shutdown |
| Loop sem saída | `for {}` em `Consumer.Start` | `SIGTERM` não interrompe o processamento de forma ordenada |
| `Close()` órfão | Nenhum chamador de `Repository.Close` | Conexão MySQL depende do fim do processo |
| Sem `Close` no SQS | `sqs.Handler` não expõe fechamento | Recursos do cliente AWS sem liberação explícita |

## Complexidade Conhecida

| Desvio | Por que existe | Alternativa mais simples considerada |
|---|---|---|
| OBS-01: `Fatal` com `cfg` possivelmente inválido | Código original | Logar apenas `err` e abortar |
| OBS-02/03: sem correlação | Worker nunca teve telemetria | Usar `event_id` como chave de correlação (spec futura) |
| OBS-04/05/06: sem spans e coletor | Fora do escopo inicial | Adicionar interceptadores e `otel.Start` na raiz (spec 005) |
| OBS-07/08: sem `main` e sem cancelamento | Worker incompleto | Criar `cmd/main.go` com `signal.Notify` e contexto cancelável |
| OBS-09/10: recursos não fechados | Depende de shutdown | Chamar `Close` dos adapters na raiz |
| WIP do logger | Troca de import sem atualizar `go.mod` | Decidir versão do core-sdk na Fase 0 da spec 005 |

## Verificação

```bash
# inspeção estática disponível no baseline
grep -R -n 'logger\.' --include='*.go' internal/worker
grep -R -n -E 'signal\.Notify|otel\.|tracer\.|Shutdown\(|\.Close\(\)' --include='*.go' . || true

# verificação futura (após reparo do build e criação do main)
go test ./... -run TestConsumer_Logs
go build ./...
```

## Dependências e Ordem de Execução

- A captura de logs depende do reparo do build (spec 003 / spec 005, Fase 0).
- Correlação e spans dependem de decisão sobre portas e composition root (spec 005, Fases 2-3).
- Desligamento gracioso depende da criação de `cmd/main.go` (spec 005, Fase 3) e de um `Close` no adapter SQS.
- Mudanças no contrato de log devem atualizar `spec.md`, `plan.md` e `platform.md` na mesma alteração.
- Esta spec não altera regras de saldo (spec 001), o contrato de health (spec 002) nem as variáveis de ambiente (spec 003).
