# Plano de Implementação: Configuração, Infraestrutura e Verificação

**Branch**: `003-configuracao-e-infraestrutura` | **Data**: 2026-11-22 | **Spec**: [spec.md](spec.md)

**Entrada**: especificação derivada de `config/config.go`, `go.mod`, `go.sum`, `README.md`, `scripts/` e `core-sdk v0.5.12`.

**Nota**: este plano descreve decisões **já presentes** no código. O build não fecha no baseline; o reparo é tratado na Fase 0 da spec 005.

## Resumo

Toda a configuração vem de variáveis de ambiente centralizadas em um singleton `sync.Once`. O único recurso de infraestrutura versionado é um Dockerfile multi-stage que hoje não funciona, pois copia um `main` inexistente. Não há Makefile, Compose, manifestos Kubernetes, DDL, IaC ou CI. As dependências de teste e a AWS SDK estão ausentes de `go.mod`/`go.sum`.

## Contexto Técnico

**Linguagem/Versão**: Go `1.26.1` no `go.mod`; `golang:1.21` no Dockerfile

**Dependências principais**: core-sdk `v0.5.12`, mysql `v1.10.0`, decimal `v1.4.0`, Echo `v4.15.2` (indireto), AWS SDK v2 transita via core-sdk

**Armazenamento**: MySQL `daily_balances`; DDL fora do repo

**Testes**: `gomock` e `testify` usados, não declarados; suíte não executa

**Plataforma alvo**: container Linux; `EXPOSE 5001` vs `APP_PORT=5000`

**Restrições**: sem `main`, sem CI, sem `.env.example`, singleton de config não reiniciável

**Escopo**: 1 struct de config, 9 opções, 1 Dockerfile, 4 diretórios de scripts, 2 comandos de verificação quebrados

## Verificação da Constituição

| Princípio | Situação | Evidência |
|---|---|---|
| I. Separação em camadas | Passa | Config isolada em `config/`; adapters não misturam regras |
| II. O domínio valida, a interface transporta | Passa | Config apenas transporta valores de ambiente |
| III. Configuração singleton | Passa | `sync.Once` + `With...` mutando a instância |
| IV. Observabilidade no request | Atenção | Sem OTel; ver spec 004 |
| V. Consultas no modelo de dados | Passa | String de conexão com `parseTime=True` sustenta `time.Time` |
| VI. Testes determinísticos | Falha | `go test ./...` quebra antes de executar |
| VII. Infraestrutura como código | Falha | Dockerfile incompleto; diretórios vazios; sem CI |

## Estrutura do Projeto

### Documentação (esta funcionalidade)

```text
docs/specs/003-configuracao-e-infraestrutura/
├── spec.md
├── plan.md
└── tasks.md
```

### Código-fonte e arquivos de apoio (baseline)

```text
config/config.go                 # Config, Option, singleton, GetMySQLConnectionString, GetString/GetInt
go.mod / go.sum                  # inventário incompleto de dependências
README.md                        # instruções de build/test/run
scripts/docker/Dockerfile        # único recurso de build
scripts/k8s/                     # vazio
scripts/sql/                     # vazio
scripts/terraform/               # vazio
cmd/                             # vazio
.env                             # gitignored, não versionado
```

## Variáveis de ambiente

Tabela completa em [`../platform.md`](../platform.md). Resumo dos defaults implementados:

| Grupo | Variáveis | Default |
|---|---|---|
| HTTP | `APP_PORT` | `5000` |
| MySQL | `MYSQL_USER`, `MYSQL_PASSWORD`, `MYSQL_HOST`, `MYSQL_PORT`, `MYSQL_DATABASE` | `""`, `""`, `192.168.49.2`, `30001`, `balances` |
| AWS | `AWS_ADDRESS`, `AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | `""` |
| Eventos | `BALANCES_SNS_TOPIC`, `BALANCES_SQS_QUEUE` | `""` |

Opções disponíveis: `WithAppPort`, `WithMySqlDBUser`, `WithMySqlDBPass`, `WithMySqlDBHost`, `WithMySqlDBPort`, `WithMysqlDBName`, `WithAwsAddress`, `WithAwsRegion`, `WithSnsAccountTopic`.

## Inventário de dependências

| Dependência | Declaração | Uso real | Situação |
|---|---|---|---|
| `core-sdk v0.5.12` | direta | `pkg/logger`, `pkg/aws`, `pkg/commons` no HEAD | `pkg/zap/logger` do WIP não existe nesta versão |
| `go-sql-driver/mysql v1.10.0` | direta | driver MySQL | OK |
| `shopspring/decimal v1.4.0` | direta | saldos e payloads | OK |
| `labstack/echo/v4 v4.15.2` | `// indirect` | `infra/rest/server` | deveria ser direta |
| AWS SDK v2 | transitiva | `infra/sqs` | `go.sum` incompleto |
| `github.com/golang/mock/gomock` | ausente | `mock.go`, `service_test.go` | falta no módulo |
| `stretchr/testify` | ausente | `service_test.go` | falta no módulo |
| `balances-api` | ausente | imports de `config` e eventos | pacotes internos não importáveis |

## Erros de compilação observados

```text
no required module provides package github.com/clodoaldomarques/balances-api/internal/shared/domain/events
no required module provides package github.com/clodoaldomarques/balances-worker/internal/shared/domain/events
no required module provides package github.com/golang/mock/gomock
no required module provides package github.com/clodoaldomarques/core-sdk/pkg/zap/logger
no required module provides package github.com/clodoaldomarques/balances-api/config
missing go.sum entry for github.com/aws/aws-sdk-go-v2/aws
missing go.sum entry for github.com/aws/aws-sdk-go-v2/service/sqs
missing go.sum entry for github.com/aws/aws-sdk-go-v2/service/sqs/types
missing go.sum entry for github.com/aws/aws-sdk-go-v2/config
```

## Complexidade Conhecida

| Desvio | Por que existe | Alternativa mais simples considerada |
|---|---|---|
| OBS-01/02: opções mutam singleton e faltam opções | Implementação original | Immutabilidade com novas instâncias em testes |
| OBS-03: `BALANCES_SNS_TOPIC` órfão | Copiado do padrão da família | Remover ou documentar como reservado |
| OBS-04/05: log com credenciais e `db == nil` | Construtor tolerante a falha | Falhar rápido no startup |
| OBS-06..08: build quebrado | Repo incompleto e WIP de versão do core-sdk | Fase 0 da spec 005 |
| OBS-09/12: sem `main`, Dockerfile quebra | Worker nunca foi finalizado | Criar `cmd/main.go` |
| OBS-10: mock do consumer ausente | `go:generate` sem arquivo gerado | Regenerar após decidir as portas |
| OBS-11: versões Go divergentes | Dockerfile antigo | Alinhar imagem ao `go.mod` |
| OBS-13: nomes de env divergentes | Dockerfile antigo | Usar os nomes lidos pelo `config` |
| OBS-14/15: infra e CI ausentes | Projeto de estudo | Manter vazio e documentado, ou implementar em spec própria |

## Verificação

```bash
# baseline: registrar falhas antes de qualquer mudança
go build ./...
go test ./...
go vet ./...

# reparo (spec 005, Fase 0)
go mod tidy
go build ./...
go test ./...

# rastreabilidade dos imports quebrados
grep -R -E 'shared/domain/events|balances-api/config|golang/mock/gomock|core-sdk/pkg/zap/logger' --include='*.go' --include='go.mod' . || true
```

## Dependências e Ordem de Execução

- A Fase 0 da spec 005 depende deste inventário para corrigir `go.mod`, `go.sum` e imports.
- A criação de `cmd/main.go` (spec 005, Fase 3) destrava o Dockerfile e a spec 002.
- Testes de config devem isolar o singleton para não contaminar outras suítes.
- Toda correção de env, dependência ou Dockerfile exige atualizar `platform.md` e esta spec na mesma mudança.
