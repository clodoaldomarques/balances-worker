# Especificação da Funcionalidade: Consulta de Saldo Diário por Período

**Branch da funcionalidade**: `006-consulta-saldo-por-periodo`

**Criado**: 2026-12-10

**Status**: Implementada em 2026-12-10 — especificação **prescritiva**

**Entrada**: [spec 001](../001-processamento-de-eventos/spec.md) (US6, OBS-10, T040), `internal/core/daily/**` e `internal/adapters/outbound/mysql/**`

> **Escopo**: implementar a consulta de saldos diários já declarada em `SELECT_BALANCES_BY_PERIOD`. Não altera o caminho de escrita, o contrato de eventos, o schema MySQL nem o endpoint de health.
>
> **Atualização posterior**: a [spec 007](../007-api-consulta-saldo-por-periodo/spec.md) expôs esta consulta via `GET /v1/balances/daily`. **Migração posterior**: o caso de uso e o adaptador HTTP foram movidos para o `balances-api` (`internal/core/daily` e `internal/adapters/inbound/http/daily`); o `balances-worker` mantém apenas a projeção de `daily_balances` e o health local.

## Contexto e Motivação

O worker grava um snapshot por dia em `daily_balances`, mas a leitura por período existe apenas como SQL declarado: `Repository.RetrieveBalanceByPeriod` e `Service.RetrieveBalanceByDate` retornam `nil, nil` (OBS-10). Um consumidor de relatórios não tem contrato algum para consultar a série diária.

Esta spec fecha a lacuna sem tocar no processamento de eventos: define a porta de consulta no core, valida e normaliza o período e executa a consulta no adapter MySQL.

## Cenários de Usuário e Testes *(obrigatório)*

### US1 — Consultar a série diária de uma conta (Prioridade: P1)

Como consumidor de relatórios, quero consultar os saldos diários de uma conta em um período inclusivo, para montar séries temporais sem recalcular eventos.

**Por que esta prioridade**: é a única forma de leitura da tabela `daily_balances`; sem ela, os snapshots gravados não podem ser consultados.

**Teste independente**: com um repositório fake contendo saldos em `2024-12-01`, `2024-12-05` e `2024-12-10`, consultar `2024-12-01` a `2024-12-05` e receber exatamente os dois primeiros registros, em ordem de data.

**Cenários de aceitação**:

1. **Dado** o core, **Quando** inspecionado, **Então** existe a porta de entrada `RetrieveBalanceByPeriodUseCase` e `Service` a implementa.
2. **Dado** um período `initialDate`/`finalDate`, **Quando** o caso de uso é chamado, **Então** ambas as datas são normalizadas para o dia de calendário (meia-noite UTC) antes da consulta.
3. **Dado** `initialDate` posterior a `finalDate`, **Quando** o caso de uso é chamado, **Então** retorna `domain.ErrInvalidPeriod` sem chamar o repositório.
4. **Dado** um período válido, **Quando** o repositório executa, **Então** usa `SELECT_BALANCES_BY_PERIOD` com `QueryContext`, filtrando `account_id`, `org_id` e `date BETWEEN ? AND ?`.
5. **Dado** o resultado do MySQL, **Quando** as linhas são lidas, **Então** cada uma vira `domain.Balance` via `toEntity()`, preservando a ordem por `date`.
6. **Dado** um período sem linhas, **Quando** a consulta termina, **Então** o retorno é um slice vazio não nulo.
7. **Dado** erro de query, scan ou `rows.Err()`, **Quando** ele ocorre, **Então** é logado com conta, organização, período e SQL, e propagado ao chamador.
8. **Dado** erro do repositório, **Quando** o caso de uso recebe, **Então** ele propaga sem alterar o erro.
9. **Dado** o caminho de escrita, **Quando** esta spec é aplicada, **Então** `INSERT_BALANCE`/`UPDATE_BALANCE` e o despacho de eventos permanecem inalterados.

### Casos Limite

- `initialDate` e `finalDate` no mesmo dia retornam os saldos daquele dia.
- Horários dentro do primeiro/último dia são ignorados pela normalização (granularidade diária).
- JSON inválido em `balances` gera erro de scan e não retorna resultado parcial.
- Contexto cancelado é respeitado pelo `QueryContext`.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O core DEVE declarar `RetrieveBalanceByPeriodUseCase` com `RetrieveBalanceByPeriod(ctx, accountID, orgID, initialDate, finalDate)`. *(US1)*
- **FR-002**: `Service` DEVE implementar a porta e normalizar as duas datas para o dia de calendário em UTC. *(US1)*
- **FR-003**: `Service` DEVE retornar `domain.ErrInvalidPeriod` quando a data inicial for posterior à final, sem consultar o repositório. *(US1)*
- **FR-004**: O adapter MySQL DEVE executar `SELECT_BALANCES_BY_PERIOD` com `QueryContext` e os quatro argumentos na ordem declarada. *(US1)*
- **FR-005**: O adapter DEVE mapear cada linha para `domain.Balance` com `toEntity()`. *(US1)*
- **FR-006**: O adapter DEVE retornar slice vazio não nulo quando não houver linhas. *(US1)*
- **FR-007**: O adapter DEVE checar `rows.Err()` após a iteração. *(US1)*
- **FR-008**: Erros de query, scan e `rows.Err()` DEVEM ser logados e propagados. *(US1)*
- **FR-009**: `Service` DEVE propagar erros do repositório sem encapsulamento. *(US1)*
- **FR-010**: Nenhum SQL de escrita, payload de evento ou rota HTTP DEVE mudar. *(US1)*

### Entidades Principais

Nenhuma entidade nova. Permanecem `domain.Balance` e a tabela `daily_balances` da spec 001. A única adição é o erro sentinela `domain.ErrInvalidPeriod`.

## Critérios de Sucesso *(obrigatório)*

- **SC-001**: Consulta de `2024-12-01` a `2024-12-05` retorna somente as linhas nesse intervalo, em ordem crescente de data.
- **SC-002**: Período invertido retorna `domain.ErrInvalidPeriod` e zero chamadas ao repositório.
- **SC-003**: Período sem linhas retorna slice vazio não nulo.
- **SC-004**: `go build ./...`, `go test ./...`, `go vet ./...` e `make arch-check` passam.
- **SC-005**: `INSERT_BALANCE`, `UPDATE_BALANCE` e o caminho SQS → use case não são alterados.
