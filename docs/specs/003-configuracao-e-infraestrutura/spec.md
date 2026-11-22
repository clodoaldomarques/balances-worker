# Especificação da Funcionalidade: Configuração, Infraestrutura e Verificação

**Branch da funcionalidade**: `003-configuracao-e-infraestrutura`

**Criado**: 2026-11-22

**Status**: Rascunho AS-IS (derivado de `699bbe8`; divergências da working tree em [`../README.md`](../README.md))

**Entrada**: engenharia reversa de `config/config.go`, `go.mod`, `go.sum`, `README.md`, `scripts/docker/Dockerfile`, `cmd/`, `scripts/{k8s,sql,terraform}/` e do módulo `core-sdk v0.5.12`

> **Escopo**: espelho `AS-IS` do suporte de execução do worker. A tabela completa de variáveis e o contrato de eventos estão em [`../platform.md`](../platform.md). `OBS-xx` registra lacuna; o reparo do build pertence à Fase 0 da spec 005.

## Visão Geral

A configuração vem exclusivamente de variáveis de ambiente lidas por `config.New()`, um singleton `sync.Once`. O repositório contém um Dockerfile e diretórios vazios para Kubernetes, SQL e Terraform; não há Makefile, Compose, CI, `.env.example` nem `main`. Consequentemente, `go build ./...` e `go test ./...` falham no baseline — as causas estão inventariadas abaixo.

## Cenários de Usuário e Testes *(obrigatório)*

### História de Usuário 1 — Configurar a aplicação por ambiente (Prioridade: P1)

Um desenvolvedor precisa apontar o worker para MySQL e AWS sem recompilar.

**Por que esta prioridade**: é a única fonte de configuração do projeto; qualquer valor ausente vira conexão vazia em runtime.

**Teste independente**: com variáveis de ambiente controladas, chamar `config.New()` em um processo novo e verificar os campos retornados e a string de conexão.

**Cenários de aceitação**:

1. **Dado** `APP_PORT` ausente, **Quando** `config.New()` é chamado, **Então** `AppPort` é `5000`.
2. **Dado** `MYSQL_HOST`/`MYSQL_PORT` ausentes, **Quando** o config é criado, **Então** os valores são `192.168.49.2`/`30001`; `MYSQL_DATABASE` default é `balances`.
3. **Dado** `AWS_ADDRESS`, `AWS_REGION` e credenciais ausentes, **Quando** o config é criado, **Então** todos os campos AWS ficam com string vazia.
4. **Dado** uma primeira chamada a `config.New()`, **Quando** outra chamada ocorre com ambiente diferente, **Então** os valores já lidos são reaproveitados por `sync.Once`.
5. **Dado** uma opção `With...`, **Quando** ela é passada em qualquer chamada, **Então** muta a instância compartilhada e afeta todo o processo (OBS-01).
6. **Dado** `WithAwsAddress`, **Quando** a opção é aplicada, **Então** altera apenas `AwsAddress`; não existem opções para `AccessKeyID`, `SecretAccessKey` nem `BalancesSQSQueue` (OBS-02).
7. **Dado** `GetMySQLConnectionString()`, **Quando** chamado, **Então** devolve `user:pass@tcp(host:port)/db?charset=utf8&parseTime=True&loc=Local`.
8. **Dado** `BALANCES_SNS_TOPIC`, **Quando** o config é lido, **Então** o campo é preenchido, mas nenhum código deste repo o utiliza (OBS-03).

---

### História de Usuário 2 — Conectar ao MySQL (Prioridade: P1)

O repositório precisa abrir e fechar a conexão usada pela spec 001.

**Por que esta prioridade**: é a única dependência de dados do worker e a origem de falhas silenciosas no baseline.

**Teste independente**: apontar `MYSQL_HOST` para um endereço inválido e observar o comportamento de `Connect` e `NewRepository`.

**Cenários de aceitação**:

1. **Dado** `mysqldb.Connect()`, **Quando** `sql.Open` falha, **Então** `logger.Fatal` registra `error on connect database` com `error` e `connection_string` — incluindo credenciais (OBS-04).
2. **Dado** `db.Ping()` com falha, **Quando** a validação termina, **Então** `Connect` fecha o `db` e retorna `nil, err` sem logar.
3. **Dado** sucesso, **Quando** `Connect` termina, **Então** devolve um `*sql.DB` com `parseTime=True`.
4. **Dado** `mysqldb.NewRepository(ctx)`, **Quando** `Connect` falha, **Então** ele loga `error on connect to database` e devolve um repositório com `db == nil` em vez de erro (OBS-05).
5. **Dado** um repositório com `db == nil`, **Quando** `Close` ou qualquer método de consulta é chamado, **Então** ocorre `panic` por dereferência (OBS-05).
6. **Dado** o driver, **Quando** o pacote é importado, **Então** `_ "github.com/go-sql-driver/mysql"` registra o driver `mysql`.

---

### História de Usuário 3 — Compilar e testar o módulo (Prioridade: P1)

Um mantenedor precisa executar build e testes; hoje nenhum dos dois passa.

**Por que esta prioridade**: é o bloqueio explícito da Fase 0 da spec 005 e impede qualquer verificação das specs 001-004.

**Teste independente**: `go build ./...` e `go test ./...` na raiz do repo.

**Cenários de aceitação**:

1. **Dado** `go.mod`, **Quando** ele é lido, **Então** declara `go 1.26.1`, `core-sdk v0.5.12`, `mysql v1.10.0`, `decimal v1.4.0` e Echo `v4.15.2` como `// indirect`.
2. **Dado** `go build ./...`, **Quando** executado, **Então** falha com imports inexistentes: `balances-api/internal/shared/domain/events`, `balances-worker/internal/shared/domain/events`, `balances-api/config`, `golang/mock/gomock` e `core-sdk/pkg/zap/logger` (OBS-06).
3. **Dado** o mesmo comando, **Quando** os imports são resolvidos, **Então** ainda faltam entradas em `go.sum` para AWS SDK v2 (`aws`, `service/sqs`, `service/sqs/types`, `config`) (OBS-07).
4. **Dado** o HEAD, **Quando** os imports de logger são lidos, **Então** apontam para `core-sdk/pkg/logger`, que existe em `v0.5.12`; na working tree apontam para `core-sdk/pkg/zap/logger`, inexistente nessa versão (OBS-08 — WIP da spec 005).
5. **Dado** `go test ./...`, **Quando** executado, **Então** falha nos mesmos pacotes; a suíte de `daily` nunca chega a rodar.
6. **Dado** o README, **Quando** ele recomenda `go build ./...`, `go test ./...` e `go run ./...`, **Então** apenas os dois primeiros são comandos válidos como intenção — nenhum passa hoje e `go run ./...` não tem pacote `main` (OBS-09).

---

### História de Usuário 4 — Gerar e usar mocks (Prioridade: P2)

Um mantenedor precisa regenerar os mocks das interfaces sem editar código gerado.

**Por que esta prioridade**: `mock.go` e `service_test.go` usam uma geração antiga que não fecha o build.

**Teste independente**: `go generate ./...` após alinhar as dependências e verificar que os arquivos gerados permanecem consistentes com as interfaces.

**Cenários de aceitação**:

1. **Dado** `domain/daily/interfaces.go`, **Quando** lido, **Então** contém `//go:generate mockgen -source=interfaces.go -destination=mock.go -package=daily`.
2. **Dado** `application/consumer/interfaces.go`, **Quando** lido, **Então** contém diretiva equivalente com `-package=consumer`; o arquivo `mock.go` correspondente **não existe** no repo (OBS-10).
3. **Dado** `domain/daily/mock.go`, **Quando** lido, **Então** foi gerado com `github.com/golang/mock/gomock`, ausente do `go.mod`.
4. **Dado** `service_test.go`, **Quando** lido, **Então** importa `gomock` e `github.com/stretchr/testify/assert`, também ausentes do `go.mod`.
5. **Dado** uma mudança em `Repository` ou `Queue`, **Quando** `go generate` é executado, **Então** os mocks devem ser regenerados — nunca editados à mão.

---

### História de Usuário 5 — Construir a imagem e declarar infraestrutura (Prioridade: P2)

Um operador precisa gerar a imagem do worker e aplicar seus recursos; o baseline está incompleto.

**Por que esta prioridade**: o Dockerfile referencia um arquivo que não existe e os diretórios de deploy estão vazios.

**Teste independente**: `docker build -f scripts/docker/Dockerfile .` — falha no `COPY cmd/worker/main.go .`.

**Cenários de aceitação**:

1. **Dado** `scripts/docker/Dockerfile`, **Quando** o build começa, **Então** usa `golang:1.21` (inferior ao `go 1.26.1` do `go.mod`, OBS-11) e copia `go.mod`/`go.sum`.
2. **Dado** a etapa de build, **Quando** `COPY cmd/worker/main.go .` é executada, **Então** falha: `cmd/` está vazio (OBS-12).
3. **Dado** a etapa final, **Quando** a imagem é montada, **Então** usa `ubuntu`, copia `/balances-worker`, define `EXPOSE 5001` e `ENTRYPOINT ["/balances-worker"]`.
4. **Dado** as variáveis do Dockerfile, **Quando** comparadas ao `config`, **Então** `MYSQL_PASS`, `AWS_ID` e `AWS_PASS` não correspondem a `MYSQL_PASSWORD`, `AWS_ACCESS_KEY_ID` e `AWS_SECRET_ACCESS_KEY` (OBS-13).
5. **Dado** `scripts/k8s/`, `scripts/sql/` e `scripts/terraform/`, **Quando** listados, **Então** estão vazios — sem Deployment, DDL ou provisionamento da fila (OBS-14).
6. **Dado** o repositório, **Quando** procurado por `Makefile`, `docker-compose.yaml`, `.env.example` ou workflow de CI, **Então** nenhum existe (OBS-15).

---

### Casos Limite

- `config.New()` não é reiniciável: variáveis lidas após a primeira chamada são ignoradas.
- Opções `With...` alteram o singleton até mesmo em chamadas posteriores à inicialização.
- Strings de conexão com credenciais aparecem em log de `Fatal`.
- `go.sum` cobre apenas parte das dependências diretas/transitivas.
- O logger foi trocado na working tree sem atualizar `go.mod`; o HEAD usa o pacote disponível na versão fixada.
- Não há schema SQL: a tabela `daily_balances` é inferida das consultas (spec 001).
- `EXPOSE 5001` diverge do default `APP_PORT=5000` (spec 002).
- Não há `HEALTHCHECK` no Dockerfile nem probes Kubernetes.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O sistema DEVE ler toda a configuração de variáveis de ambiente via `config.New()`. *(US1)*
- **FR-002**: `config.New()` DEVE ser singleton `sync.Once`, com opções `With...` explícitas. *(US1, OBS-01)*
- **FR-003**: `Config.GetMySQLConnectionString()` DEVE produzir a string com `charset=utf8&parseTime=True&loc=Local`. *(US1)*
- **FR-004**: `mysqldb.Connect()` DEVE usar `sql.Open` + `Ping` e fechar a conexão se o ping falhar. *(US2)*
- **FR-005**: O baseline NÃO DEVE ser considerado compilável; a reparação é pré-requisito da spec 005. *(US3, OBS-06..OBS-08)*
- **FR-006**: Mocks DEVEM ser gerados a partir das interfaces e NÃO editados manualmente. *(US4)*
- **FR-007**: O Dockerfile DEVE ser o único recurso de build versionado no baseline; sua correção exige atualizar esta spec. *(US5)*
- **FR-008**: `scripts/k8s/`, `scripts/sql/` e `scripts/terraform/` DEVEM ser registrados como diretórios vazios, não como infraestrutura pronta. *(US5, OBS-14)*
- **FR-009**: Nenhum segredo DEVE ser versionado; o log de `Connect` NÃO DEVE incluir a string de conexão completa após correção. *(US2, OBS-04)*
- **FR-010**: Toda mudança em `go.mod`, env, Dockerfile ou dependências DEVE atualizar este documento e `platform.md`. *(US3, US5)*

### Entidades Principais

- **Config**: singleton em `config/config.go`, com 12 campos e 9 opções `With...`.
- **Connect / NewRepository**: helpers de conexão em `internal/worker/infra/database/mysqldb`.
- **go.mod / go.sum**: inventário de dependências; `go.sum` incompleto no baseline.
- **Dockerfile**: build multi-stage incompleto (`golang:1.21` → `ubuntu`).
- **Diretórios de infra**: `scripts/{docker,k8s,sql,terraform}`; apenas `docker` tem conteúdo.

## Critérios de Sucesso *(obrigatório)*

### Resultados Mensuráveis

- **SC-001**: `config.New()` com ambiente vazio produz `AppPort=5000`, `MYSQL_HOST=192.168.49.2`, `MYSQL_PORT=30001` e `MYSQL_DATABASE=balances`.
- **SC-002**: Duas chamadas a `config.New()` retornam o mesmo ponteiro.
- **SC-003**: `go build ./...` e `go test ./...` falham no baseline com exatamente as causas listadas em US3; após a Fase 0 da spec 005, passam.
- **SC-004**: `go generate ./...` regenera os mocks sem editar arquivos gerados manualmente.
- **SC-005**: `docker build -f scripts/docker/Dockerfile .` falha no baseline por `cmd/worker/main.go` ausente.
- **SC-006**: Nenhuma credencial real aparece em arquivos versionados; o campo `connection_string` em log é removido na correção de OBS-04.

## Suposições

- O módulo `core-sdk v0.5.12` em cache é a versão de referência; a troca para `pkg/zap/logger` na working tree exige atualização de versão.
- `balances-api` é um projeto irmão, mas seu pacote `internal/shared/domain/events` não é importável de fora do módulo — daí a quebra documentada.
- Não há `.env` versionado; o desenvolvimento local depende de exportar variáveis manualmente.
- A ausência de CI é intencional neste projeto de estudo.
- Correções de OBS-01 a OBS-15 devem ser registradas em specs próprias ou na Fase 0/5 da spec 005; esta spec apenas as inventaria.
