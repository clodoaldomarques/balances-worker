# Plano Técnico: Consulta de Saldo Diário por Período

**Repo**: `github.com/clodoaldomarques/balances-worker`

**Entrada**: [spec.md](spec.md) e [spec 001](../001-processamento-de-eventos/spec.md) (US6/OBS-10/T040)

## Decisões

| Decisão | Motivo | Alternativa descartada |
|---|---|---|
| Criar a porta `RetrieveBalanceByPeriodUseCase` no core | Dá contrato explícito ao caso de uso de leitura, como já ocorre com `ProcessBalanceEventUseCase` | Manter método solto no `Service` |
| Renomear `Service.RetrieveBalanceByDate` para `RetrieveBalanceByPeriod` | Alinhar o nome ao da porta e ao SQL (`SELECT_BALANCES_BY_PERIOD`); não há chamadores | Manter dois nomes |
| Normalizar o período com `domain.Day` | A tabela tem granularidade `DATE`; o evento grava o dia de calendário formatado | Truncar apenas no adapter |
| `domain.Day` preserva os componentes de calendário do `time.Time` e fixa UTC | É coerente com `parseBalanceDate`, que formata a data do evento no fuso do próprio timestamp | Converter para UTC antes de extrair a data |
| Período inclusivo nas duas pontas (`BETWEEN`) | Mantém o SQL já declarado e o comportamento esperado de relatório diário | Intervalo semiaberto |
| Erro sentinela `domain.ErrInvalidPeriod` | Permite comparação com `errors.Is` sem acoplar o core a texto de erro | `fmt.Errorf` sem sentinela |
| `QueryContext` + `rows.Err()` | Respeita cancelamento e não esconde falha parcial | `Query` sem contexto |
| Slice vazio não nulo | Evita `null` em serialização futura e simplifica o contrato | Retornar `nil` |
| Testar o adapter com `go-sqlmock` | Mantém a suíte determinística, sem MySQL real | Teste de integração obrigatório |

## Estrutura de Arquivos

```text
internal/core/daily/
├── domain/
│   ├── balance.go              # + Day(t time.Time) time.Time
│   └── errors.go               # + ErrInvalidPeriod
├── application/
│   ├── service.go              # + RetrieveBalanceByPeriod
│   └── retrieve_balance_test.go
└── ports/
    ├── inbound.go              # + RetrieveBalanceByPeriodUseCase
    ├── outbound.go             # go:generate atualizado
    └── mock.go                 # regenerado

internal/adapters/outbound/mysql/
├── service.go                  # RetrieveBalanceByPeriod real
└── service_test.go             # sqlmock

docs/specs/006-consulta-saldo-por-periodo/
├── spec.md
├── plan.md
└── tasks.md
```

## Contrato

```go
type RetrieveBalanceByPeriodUseCase interface {
    RetrieveBalanceByPeriod(ctx context.Context, accountID int64, orgID string, initialDate, finalDate time.Time) ([]domain.Balance, error)
}
```

- Entrada: identificação da conta/organização e período inclusivo.
- Saída: `[]domain.Balance` ordenado por `date`; vazio não nulo.
- Erros: `domain.ErrInvalidPeriod` para período invertido; erro do adapter nos demais casos.

## SQL

Mantém-se a constante existente:

```sql
select db.date, db.account_id, db.org_id, db.balances, db.version
from daily_balances db
where db.account_id = ? and db.org_id = ? and db.date between ? and ?
order by db.date
```

A chave primária `(date, account_id, org_id)` atende à ordenação por `date`. Para filtros por conta em janelas amplas, um índice por `(account_id, org_id, date)` pode ser avaliado em spec de performance, fora deste escopo.

## Riscos

- Datas com fuso: a normalização usa os componentes de calendário, igual ao caminho de escrita; horários não são considerados.
- `BETWEEN` com parâmetros de meia-noite UTC inclui o dia final porque a coluna é `DATE`.
- O adapter não valida o período; a validação é do caso de uso. Chamadas diretas ao repositório devem passar datas normalizadas.

## Verificação

```bash
go build ./...
go test ./...
go vet ./...
make arch-check
```
