# Especificação da Funcionalidade: API de Consulta de Saldo Diário por Período

**Branch da funcionalidade**: `007-api-consulta-saldo-por-periodo`

**Criado**: 2026-12-10

**Status**: Implementada em 2026-12-10 e ampliada com a semente anterior ao período — especificação **prescritiva**

**Release**: `v1.1.0` (2026-12-10) — série contínua com preenchimento de lacunas e saldo anterior como semente.

**Entrada**: [spec 006](../006-consulta-saldo-por-periodo/spec.md), [spec 002](../002-api-de-health/spec.md) e a decisão de CQRS registrada nesta spec

> **Escopo**: adicionar um adaptador HTTP de entrada para `RetrieveBalanceByPeriodUseCase`. A projeção SQS, o caminho de escrita, o schema MySQL e o endpoint de health permanecem inalterados.
>
> **Atualização posterior**: a [spec 008](../008-seguranca-e-exposicao-da-api/spec.md) substitui o `org_id` da query pelo tenant confiável (`x-tenant`), publica a rota no Kong e adiciona os manifests Kubernetes. O contrato descrito aqui é o estado intermediário da implementação.
>
> **Migração posterior**: `GET /v1/balances/daily` foi movido para o `balances-api` (core `daily`, handler HTTP, repositório MySQL de leitura e OpenAPI). O `balances-worker` deixou de expor a consulta e passou a expor apenas o health local.

## Contexto e Motivação

O `balances-worker` é o **write side do read model**: consome eventos e materializa `daily_balances`. A spec 006 entregou o caso de uso de leitura (`RetrieveBalanceByPeriod`), mas sem borda de entrada — nenhum cliente conseguia consultar a série diária.

Esta spec adota a **opção A de CQRS**: manter projeção e consulta no mesmo deploy, com modelos separados. O worker passa a ser, além de projetor, o **query service** do read model, expondo uma rota HTTP somente leitura.

### Continuidade da série

O read model só grava uma linha quando há movimentação (ou quando o caminho de escrita materializa as lacunas até o próximo evento). Por isso, uma consulta por período não pode devolver apenas as linhas persistidas: a série precisa ser **contínua** para que o consumidor não interprete um dia sem linha como ausência de saldo.

A regra de leitura é:

1. Se existir saldo **anterior ao `from`**, ele é a semente da série: a série começa no `from` e repete esse saldo até o primeiro registro dentro do período (ou até `to`, quando não houver nenhum registro no período).
2. Se **não** existir saldo anterior, a série começa no primeiro registro dentro do período. Dias anteriores a esse registro não são inventados, pois não há saldo inicial para repetir.
3. Cada dia seguinte sem registro repete o saldo (e a `version`) do último registro conhecido.
4. Ao encontrar um novo registro, a repetição passa a usar os valores desse registro.
5. A série termina no `to` do período, repetindo o último registro até lá.
6. Sem saldo anterior e sem registro no período, a resposta continua `{"data":[]}`.

Exemplo com semente: última atualização em `2026-11-01` e registros em `2026-12-05` e `2026-12-09`. Consulta de `2026-12-01` a `2026-12-10` retorna `01` a `04` com o saldo de `11-01`, `05` a `08` com o saldo de `05` e `09` a `10` com o saldo de `09`.

Exemplo sem semente: consulta de `2026-12-01` a `2026-12-10` com registros apenas em `2026-12-05` e `2026-12-09` retorna `05` a `10`; os dias `01` a `04` não aparecem.

Exemplo sem registro no período: última atualização em `2026-11-01` e consulta de `2026-12-01` a `2026-12-10` retorna os dez dias com o saldo de `11-01`.

```text
commands ──► balances-api ──► MySQL accounts/entries
                                   │
                                   │ eventos (SNS → SQS)
                                   ▼
                          balances-worker
                          ├── consumer  → projeta daily_balances
                          └── HTTP GET  → consulta daily_balances
```

## Cenários de Usuário e Testes *(obrigatório)*

### US1 — Consultar a série diária via HTTP (Prioridade: P1)

Como cliente de relatórios, quero consultar os saldos diários de uma conta em um período inclusivo, para montar séries temporais sem recalcular eventos.

**Por que esta prioridade**: sem uma borda HTTP, o caso de uso da spec 006 não tem consumidor.

**Teste independente**: chamar `GET /v1/balances/daily?account_id=1234&org_id=TN-Test&from=2024-12-01&to=2024-12-05` com um fake de `RetrieveBalanceByPeriodUseCase` e verificar o status, o corpo e os argumentos repassados ao caso de uso.

**Cenários de aceitação**:

1. **Dado** o servidor HTTP, **Quando** as rotas são registradas, **Então** existe `GET /v1/balances/daily` além de `GET /`.
2. **Dado** `account_id`, `org_id`, `from` e `to`, **Quando** a requisição é válida, **Então** o handler chama `RetrieveBalanceByPeriod` com os valores convertidos.
3. **Dado** `account_id` ausente, não numérico, zero ou negativo, **Quando** a requisição chega, **Então** responde `400` com código `ERR0001` ou `ERR0002` e não chama o caso de uso.
4. **Dado** `org_id` vazio, **Quando** a requisição chega, **Então** responde `400` com `ERR0002` e não chama o caso de uso.
5. **Dado** `from` ou `to` ausente ou fora de `YYYY-MM-DD`, **Quando** a requisição chega, **Então** responde `400` com `ERR0002` e não chama o caso de uso.
6. **Dado** `from` posterior a `to`, **Quando** o caso de uso retorna `domain.ErrInvalidPeriod`, **Então** o handler responde `400` com `ERR0002`.
7. **Dado** uma consulta com resultados, **Quando** o caso de uso retorna, **Então** responde `200` com `{"data":[{"date","account_id","org_id","balances","version"}]}` em ordem crescente de data.
8. **Dado** `balances` com valores decimais, **Quando** o DTO é serializado, **Então** cada valor é uma string decimal, preservando precisão.
9. **Dado** uma consulta sem resultados, **Quando** o caso de uso retorna slice vazio, **Então** responde `200` com `{"data":[]}`.
10. **Dado** erro inesperado do caso de uso, **Quando** o handler recebe, **Então** registra a causa e responde `500` com `ERR0003` e mensagem genérica.
11. **Dado** o consumer SQS e o health check, **Quando** esta spec é aplicada, **Então** ambos continuam funcionando sem alteração de contrato.
12. **Dado** um período com registros apenas em alguns dias, **Quando** a consulta roda, **Então** a resposta contém todos os dias do primeiro registro até `to`, repetindo o último saldo nos dias sem movimentação.
13. **Dado** um período cujo primeiro registro é posterior ao `from` e **não** existe saldo anterior, **Quando** a consulta roda, **Então** os dias entre `from` e o primeiro registro não são sintetizados.
14. **Dado** um saldo anterior ao `from`, **Quando** a consulta roda, **Então** os dias de `from` até o primeiro registro do período usam esse saldo como semente.
15. **Dado** um saldo anterior ao `from` e nenhum registro dentro do período, **Quando** a consulta roda, **Então** a resposta contém todos os dias do período com o saldo anterior, em vez de `[]`.

### US2 — Manter o contrato HTTP estável (Prioridade: P2)

Como consumidor da API, quero um contrato OpenAPI versionado para a rota de consulta.

**Por que esta prioridade**: a rota passa a ser consumida por relatórios e clientes internos.

**Teste independente**: validar `api/openapi.yaml` e comparar os schemas da rota com os testes do handler.

**Cenários de aceitação**:

1. **Dado** `api/openapi.yaml`, **Quando** lido, **Então** contém `/v1/balances/daily`, parâmetros, respostas `200`, `400` e `500`, e os schemas `DailyBalance` e `ErrorResponse`.
2. **Dado** uma mudança no corpo de sucesso ou nos códigos de erro, **Quando** ela for proposta, **Então** a spec, o OpenAPI e os testes mudam no mesmo commit.

### Casos Limite

- `from` e `to` no mesmo dia retornam a série daquele dia.
- A repetição de saldo usa os mesmos valores e a mesma `version` do último registro; apenas a `date` muda.
- A semente é o registro mais recente **estritamente anterior** ao `from`; registros posteriores ao `to` não são usados.
- Um período sem nenhum registro retorna `{"data":[]}` somente quando também não há saldo anterior.
- Um único registro no meio do período é repetido até `to`; se não houver semente, os dias anteriores a ele não aparecem.
- Se houver semente, a série sempre começa no `from`, mesmo que o primeiro registro do período seja depois.
- Parâmetros de query desconhecidos são ignorados.
- Métodos diferentes de `GET` não são registrados (o Echo responde `405`/`404`).
- Períodos muito amplos não têm paginação nesta versão; o risco é registrado no plano.
- O endpoint não tem autenticação nesta fase; `org_id` é explícito e o risco de acesso cruzado é registrado no plano.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O servidor DEVE registrar `GET /v1/balances/daily`. *(US1)*
- **FR-002**: O handler DEVE exigir `account_id` (`int64 > 0`), `org_id` não vazio, `from` e `to` em `YYYY-MM-DD`. *(US1)*
- **FR-003**: O handler DEVE chamar `RetrieveBalanceByPeriodUseCase` com `accountID`, `orgID` e as datas convertidas. *(US1)*
- **FR-004**: A resposta `200` DEVE ser `{"data": [...]}`, com `date`, `account_id`, `org_id`, `balances` e `version` por item. *(US1)*
- **FR-005**: `balances` DEVE conter as três chaves canônicas (`available_balance`, `available_savings`, `hold_funds`) com valores string. *(US1)*
- **FR-006**: Lista vazia DEVE responder `200` com `{"data":[]}`. *(US1)*
- **FR-007**: Parâmetros inválidos DEVEM responder `400` com `ERR0001`/`ERR0002` e não chamar o caso de uso. *(US1)*
- **FR-008**: `domain.ErrInvalidPeriod` DEVE responder `400` com `ERR0002`. *(US1)*
- **FR-009**: Erro inesperado DEVE ser logado e responder `500` com `ERR0003` e mensagem genérica. *(US1)*
- **FR-010**: O consumer SQS, o caminho de escrita e `GET /` NÃO DEVEM mudar. *(US1)*
- **FR-011**: O contrato DEVE estar em `api/openapi.yaml`. *(US2)*
- **FR-012**: A série retornada DEVE ser contínua do primeiro registro (ou do `from`, quando houver semente) até `to`, repetindo o último saldo e a `version` nos dias sem movimentação. *(US1)*
- **FR-013**: Se existir saldo anterior ao `from`, ele DEVE ser usado como semente e a série DEVE começar no `from`; sem saldo anterior, dias anteriores ao primeiro registro NÃO DEVEM ser sintetizados. *(US1)*
- **FR-014**: Um período sem registros internos, mas com saldo anterior, DEVE retornar o período inteiro preenchido com a semente, não `[]`. *(US1)*

### Entidades Principais

| Entidade | Campos | Origem |
|---|---|---|
| `DailyBalance` (resposta) | `date`, `account_id`, `org_id`, `balances`, `version` | `domain.Balance` |
| `ErrorResponse` | `code`, `error` | padrão do `balances-api` |

## Critérios de Sucesso *(obrigatório)*

- **SC-001**: Requisição válida retorna `200` e a série em ordem crescente de data.
- **SC-002**: Todos os parâmetros inválidos retornam `400` sem chamar o caso de uso.
- **SC-003**: Consulta sem resultados retorna `200` com `data: []`.
- **SC-004**: `go build ./...`, `go test ./...`, `go vet ./...` e `make arch-check` passam.
- **SC-005**: `GET /` e o consumer SQS mantêm o comportamento anterior.
- **SC-006**: Sem semente, uma consulta com registros em `05` e `09` de um período `01`–`10` retorna `05`–`10`, com os dias `06`–`08` iguais a `05` e o dia `10` igual a `09`.
- **SC-007**: Com semente em `11-01`, a mesma consulta retorna `01`–`10`: `01`–`04` com o saldo de `11-01`, `05`–`08` com o de `05` e `09`–`10` com o de `09`.
- **SC-008**: Com semente e sem registros internos, o período inteiro é retornado com o saldo da semente.
