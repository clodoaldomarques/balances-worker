# Constitution — balances-worker

> Princípios extraídos da implementação atual (commit `699bbe8`, com WIP registrado no [README](README.md)). Servem para julgar mudanças futuras e manter as specs coerentes. A spec 005 reescreve explicitamente o princípio I; os demais permanecem como restrição de comportamento.

## I. Separação em camadas

`internal/worker/domain/daily` contém entidades, eventos e regra de cálculo; `internal/worker/application/consumer` orquestra o consumo; `internal/worker/infra/{sqs,database,rest}` contém os adapters. **Desvio AS-IS**: o consumer chama `sqs.New` e `mysqldb.NewRepository`, invertendo a dependência `application → infra`. A spec 005 substitui este princípio por "regra de dependência via portas".

## II. O domínio valida, a interface transporta

A conversão de `event_data` para `Balance` e o cálculo `total_limit + available`, `savings`, `blocked` ficam em `domain/daily/events.go`. O adapter SQS apenas desserializa o envelope e o JSON; o consumer apenas despacha por `event_type`. DTOs de transporte não devem conter regra de saldo.

## III. Configuração por ambiente, com singleton explícito

`config.New()` usa `sync.Once`: a primeira chamada fixa os valores lidos do ambiente e as opções `With...` mutam a instância compartilhada. Nenhum valor de infraestrutura deve ser embutido no binário. Em testes, isolar ou evitar a mutação do singleton.

## IV. Observabilidade é parte do request

**Desvio AS-IS**: há apenas logs estruturados via logger do `core-sdk` (`Error`, `Info`, `Fatal`) com `logger.Fields`. Não há correlation id, spans, métricas, middlewares Echo nem inicialização de telemetria. A especificação atual registra o desvio; a spec 005 mantém `tracer`/`logger` no core por enquanto.

## V. Consultas são desenhadas no modelo de dados

As quatro consultas MySQL (`INSERT_BALANCE`, `UPDATE_BALANCE`, `SELECT_LAST_BALANCE`, `SELECT_BALANCES_BY_PERIOD`) são literais em `infra/database/mysqldb/service.go` e refletem a tabela lógica `daily_balances` (`date`, `account_id`, `org_id`, `balances`, `version`). Toda mudança de consulta exige atualizar a spec 001 e `platform.md`.

## VI. Testes unitários determinísticos

A intenção é testar a regra de saldo com mock de repositório (`service_test.go`, `go:generate mockgen`). **Desvio AS-IS**: o baseline não compila — `mock.go` usa `github.com/golang/mock/gomock` ausente do `go.mod` e há imports de pacotes inexistentes. Nenhum teste pode depender de MySQL, LocalStack ou rede.

## VII. Infraestrutura como código

`scripts/docker/Dockerfile` é o único recurso de build versionado. `scripts/k8s/`, `scripts/sql/` e `scripts/terraform/` existem, mas estão **vazios**; não há Makefile, Compose, CI ou `.env.example`. Toda mudança de deploy ou provisionamento deve atualizar a spec 003.

## Governança

- Mudanças no despacho de eventos, no cálculo de saldo ou nas consultas exigem atualização da spec 001.
- Mudanças na rota HTTP ou na resposta de health exigem atualização da spec 002.
- Mudanças em `config`, `go.mod`, Dockerfile ou infraestrutura exigem atualização da spec 003 e de `platform.md`.
- Mudanças em logs, correlação ou ciclo de vida exigem atualização da spec 004.
- Mudanças nos princípios I-VII exigem revisão explícita deste documento antes do código.
- A spec 005 é a única autorizada a prescrever mudança estrutural (portas e adapters); ela não altera regras de negócio.
