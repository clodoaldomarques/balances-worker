# Plano Técnico: API de Consulta de Saldo Diário por Período

**Repo**: `github.com/clodoaldomarques/balances-worker`

**Entrada**: [spec.md](spec.md), [spec 006](../006-consulta-saldo-por-periodo/spec.md) e [spec 002](../002-api-de-health/spec.md)

## Decisões

| Decisão | Motivo | Alternativa descartada |
|---|---|---|
| `GET /v1/balances/daily` com filtros na query string | Todos os campos são filtros de leitura; evita hierarquia artificial na URL | `GET /v1/balances/:accountID/daily` |
| Manter projeção e consulta no mesmo deploy (opção A) | Reaproveita o caso de uso da spec 006 e o mesmo dono do read model | Criar `balances-query` agora |
| Novo pacote `internal/adapters/inbound/http/daily` | Separa o handler de consulta do servidor e do health | Colocar tudo em `server.go` |
| Injetar o handler no `server.New` | Mantém o servidor só com rotas e composição no `cmd` | Servidor construir o caso de uso |
| Decimais serializados como string | Preserva precisão financeira e evita `float64` no JSON | Serializar `decimal.Decimal` como número |
| Preencher as três chaves canônicas com `"0"` quando ausentes | Resposta estável mesmo para linhas antigas/incompletas | Repassar apenas o mapa persistido |
| Erro interno com mensagem genérica | Evita vazar detalhes de SQL/conexão | Repassar `err.Error()` ao cliente |
| Códigos `ERR0001`/`ERR0002`/`ERR0003` | Segue o envelope do `balances-api` | Códigos novos por recurso |
| Preencher lacunas na leitura, no caso de uso | Mantém o read model enxuto e garante série contínua mesmo sem evento diário | Materializar todos os dias na escrita (já feito parcialmente) ou no SQL |
| Começar a série no primeiro registro do período | Sem saldo inicial não há valor confiável para os dias anteriores | Repetir o primeiro saldo para trás, preenchendo desde `from` |
| Sem autenticação nesta fase | Mantém o escopo da opção A; endpoint tratado como interno | Adicionar middleware de tenant agora |

## Contrato HTTP

```http
GET /v1/balances/daily?account_id=1234&org_id=TN-Test&from=2024-12-01&to=2024-12-05
```

| Parâmetro | Obrigatório | Regra |
|---|---|---|
| `account_id` | sim | inteiro `int64 > 0` |
| `org_id` | sim | string não vazia (após `TrimSpace`) |
| `from` | sim | data `YYYY-MM-DD` |
| `to` | sim | data `YYYY-MM-DD`; `from <= to` é validado no core |

### Sucesso

```json
{
  "data": [
    {
      "date": "2024-12-01",
      "account_id": 1234,
      "org_id": "TN-Test",
      "balances": {
        "available_balance": "120",
        "available_savings": "30",
        "hold_funds": "5"
      },
      "version": 2
    }
  ]
}
```

Lista vazia: `{"data":[]}`.

### Continuidade

Depois de consultar o repositório, o caso de uso percorre as linhas ordenadas e insere uma cópia do último saldo para cada dia sem registro, até o próximo registro ou até `to`. A `version` acompanha o saldo repetido. Dias anteriores ao primeiro registro não são criados.

```text
registros: 05, 09        período: 01..10
resposta:  05, 06, 07, 08, 09, 10
            └─ saldo de 05 ─┘  └ saldo de 09 ┘
```

### Erros

| Status | Código | Quando |
|---|---|---|
| `400` | `ERR0001` | `account_id` não numérico |
| `400` | `ERR0002` | parâmetro ausente, `account_id <= 0`, `org_id` vazio, data inválida ou período invertido |
| `500` | `ERR0003` | erro inesperado do caso de uso/repositório |

```json
{"code":"ERR0002","error":"from must be in YYYY-MM-DD format"}
```

## Estrutura de Arquivos

```text
internal/adapters/inbound/http/
├── errors.go                    # ErrorResponse + WriteBadRequest/WriteInternalError
├── daily/
│   ├── handler.go               # Handler + parsing + mapeamento de erros
│   ├── types.go                 # DTOs de resposta
│   └── handler_test.go
└── server/
    ├── server.go                # + rota /v1/balances/daily
    └── server_test.go           # health + rota de consulta

cmd/main.go                      # injeta daily.New(useCase) no server.New
api/openapi.yaml                 # contrato da rota
```

## Composição

```go
dailyHandler := dailyhttp.New(useCase)
s := server.New(healthCheckers{queue, repository}, dailyHandler)
```

O `useCase` (`*application.Service`) implementa `ports.RetrieveBalanceByPeriodUseCase`. O `server.New` recebe o handler já construído; nenhum adapter chama `config.New()`.

## Riscos

- **Sem autenticação**: qualquer cliente com acesso à porta pode consultar qualquer `org_id`. O endpoint deve ficar restrito à rede interna/gateway até a adoção do middleware de tenant.
- **Sem paginação/limite de período**: uma janela ampla pode retornar muitas linhas. Limite e paginação ficam para spec de performance/relatório.
- **`org_id` explícito**: em produção, o tenant deve vir do principal autenticado, não do parâmetro.
- **Mudança de contrato**: a rota é nova e versionada em `/v1`; o health permanece estável.

## Verificação

```bash
go build ./...
go test ./...
go vet ./...
make arch-check
```
