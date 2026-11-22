# Tarefas: Configuração, Infraestrutura e Verificação

**Branch**: `003-configuracao-e-infraestrutura` | **Repo**: `github.com/clodoaldomarques/balances-worker`

**Entrada**: [spec.md](spec.md) e [plan.md](plan.md) deste diretório.

**Convenção**: `[x]` = comportamento **já implementado** em `699bbe8`; `[ ]` = lacuna identificada.

**Formato**: `[ID] [P?] [US] Descrição com caminho exato do arquivo`.

## Fase 1: Configuração (US1)

**Objetivo**: documentar o singleton e suas lacunas.

- [x] T001 [US1] Declarar `Config` com 12 campos em `config/config.go`
- [x] T002 [US1] Implementar `New(options ...Option)` com `sync.Once` e aplicação das opções a cada chamada
- [x] T003 [US1] Implementar defaults de `APP_PORT`, MySQL, AWS e fila em `config/config.go`
- [x] T004 [US1] Implementar as 9 opções `With...` existentes
- [x] T005 [US1] Implementar `GetMySQLConnectionString`, `GetString` e `GetInt`
- [ ] T006 [US1] Adicionar opções para `AccessKeyID`, `SecretAccessKey` e `BalancesSQSQueue` (OBS-02)
- [ ] T007 [US1] Testar defaults e singleton isolando o `sync.Once` entre testes
- [ ] T008 [US1] Decidir se `BALANCES_SNS_TOPIC` permanece como campo órfão (OBS-03)

**Checkpoint**: SC-001 e SC-002 verificáveis sem serviços externos.

---

## Fase 2: Conexão MySQL (US2)

**Objetivo**: registrar o comportamento de `Connect` e `NewRepository`.

- [x] T009 [US2] Implementar `Connect` com `sql.Open`, `Ping` e `logger.Fatal`
- [x] T010 [US2] Registrar o driver `mysql` via import blank em `connection.go`
- [x] T011 [US2] Implementar `NewRepository` com fallback para `db == nil`
- [x] T012 [US2] Implementar `Repository.Close` sem checagem de nil
- [ ] T013 [US2] Retornar erro de `NewRepository` em vez de repositório inválido (OBS-05)
- [ ] T014 [US2] Proteger `Close` contra `db == nil` (OBS-05)
- [ ] T015 [US2] Remover `connection_string` dos campos de log (OBS-04)

**Checkpoint**: nenhuma credencial em log; falha de conexão interrompe ou é propagada explicitamente.

---

## Fase 3: Build e mocks (US3, US4)

**Objetivo**: substituir o baseline quebrado por uma suíte executável.

- [x] T016 [US3] Declarar `go 1.26.1` e dependências básicas em `go.mod`
- [x] T017 [US4] Declarar `go:generate` em `domain/daily/interfaces.go` e `application/consumer/interfaces.go`
- [x] T018 [US4] Manter `domain/daily/mock.go` como arquivo gerado
- [x] T019 [US3] Registrar `go build ./...` e `go test ./...` como falhos no baseline
- [ ] T020 [US3] Resolver imports de `internal/shared/domain/events` e `balances-api/internal/shared/domain/events`
- [ ] T021 [US3] Substituir o import de `balances-api/config` pelo config deste repo
- [ ] T022 [US3] Alinhar `core-sdk` com o caminho do logger usado (HEAD `pkg/logger` ou WIP `pkg/zap/logger`)
- [ ] T023 [US3] Adicionar `gomock`, `testify` e AWS SDK v2 ao `go.mod`/`go.sum` (`go mod tidy`)
- [ ] T024 [US4] Gerar o mock faltante do pacote `consumer` após definir a interface final
- [ ] T025 [US3] Executar `go build ./...`, `go test ./...` e `go vet ./...` verdes

**Checkpoint**: Fase 0 da spec 005 concluída; nenhuma tarefa das Fases 1+ daquela spec antes disso.

---

## Fase 4: Imagem e infraestrutura (US5)

**Objetivo**: corrigir o build da imagem e declarar o que existe.

- [x] T026 [US5] Manter `scripts/docker/Dockerfile` como único recurso de build versionado
- [x] T027 [US5] Declarar `EXPOSE 5001` e `ENTRYPOINT ["/balances-worker"]`
- [x] T028 [US5] Manter `scripts/k8s/`, `scripts/sql/` e `scripts/terraform/` vazios no baseline
- [ ] T029 [US5] Corrigir `COPY cmd/worker/main.go .` para o caminho do `main` criado na spec 005
- [ ] T030 [US5] Alinhar a imagem `golang:1.21` com `go 1.26.1` do `go.mod`
- [ ] T031 [US5] Corrigir `MYSQL_PASS`/`AWS_ID`/`AWS_PASS` para os nomes lidos por `config`
- [ ] T032 [US5] Alinhar `EXPOSE 5001` com `APP_PORT` ou justificar a divergência
- [ ] T033 [US5] Criar schema SQL e manifests Kubernetes em spec própria, se desejado

**Checkpoint**: `docker build` conclui e a imagem usa as mesmas variáveis do código.

---

## Fase 5: Operação local (US6)

**Objetivo**: tornar o README executável.

- [x] T034 [US6] Documentar `go mod download`, `go test ./...` e `go build ./...` no README
- [ ] T035 [US6] Corrigir `go run ./...` para `go run ./cmd/...` após criar o `main`
- [ ] T036 [US6] Adicionar `.env.example` com os nomes reais das variáveis
- [ ] T037 [US6] Registrar ausência de Makefile/Compose/CI como decisão explícita

**Checkpoint**: um desenvolvedor consegue clonar, configurar e executar o worker sem ler o código.

---

## Fase N: Consolidação

- [ ] T038 [P] Atualizar `platform.md` e `constitution.md` com qualquer mudança de config ou dependência
- [ ] T039 Rodar `go build ./...`, `go test ./...`, `go vet ./...` e `go generate ./...`

## Dependências e Ordem de Execução

- T020-T023 compostam a Fase 0 da spec 005 e bloqueiam T025 e toda a spec 001.
- T024 depende das portas finais definidas na spec 005 (Fase 2).
- T029 depende da criação de `cmd/main.go` na spec 005 (Fase 3).
- T007 depende de isolamento do singleton para não afetar outras suítes.
- T038 é obrigatório após qualquer alteração em `go.mod`, env ou Dockerfile.
