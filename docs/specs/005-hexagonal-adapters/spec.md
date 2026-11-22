# Especificação da Funcionalidade: Adoção da Arquitetura Hexagonal — `balances-worker`

**Branch da funcionalidade**: `005-hexagonal-adapters`

**Criado**: 2026-11-22

**Repo**: `github.com/clodoaldomarques/balances-worker`

**Status**: Implementada em 2026-11-22 — especificação **prescritiva** (Fases 0, 1, 2, 3 e 5 concluídas; Fase 4 diferida)

**Entrada**: engenharia reversa deste repo (`internal/worker/**`, `go.mod`, `cmd/` vazio) e convenção da família ledger/balances registrada neste diretório.

> **Escopo**: esta é a spec 005 aplicada a `balances-worker`. Os IDs `US1`-`US5`, `FR-001`..`FR-014` e `SC-001`..`SC-007` são idênticos nos repos da família para rastreabilidade; o conteúdo abaixo descreve **somente este repo**. Nenhuma mudança de comportamento externo está autorizada.

## Contexto e Motivação

`balances-worker` hoje **não compila**. `internal/worker/application/consumer/service.go`/`interfaces.go` importam `infra/mysqldb` e `infra/sqs` (inversão `application → infra`) e referenciam pacotes de eventos que não existem nem aqui nem no módulo `balances-api` importado; `infra/sqs/config.go` importa `balances-api/config`; `mock.go` usa `github.com/golang/mock/gomock` fora do `go.mod`; e há entradas `go.sum` ausentes para a AWS SDK e versão incompatível de `core-sdk`. `cmd/` está vazio.

Isso torna o reparo do build pré-requisito de qualquer migração. Depois disso, o objetivo é alinhar o worker à topologia hexagonal: `internal/core/daily/{domain,application,ports}`, `internal/adapters/{inbound,outbound}` e `cmd/main.go` como composition root. Regras de cálculo de saldo diário, contrato de eventos e esquema MySQL permanecem intactos.

## Cenários de Usuário e Testes *(obrigatório)*

### US1 — Trocar adaptador de saída sem alterar casos de uso (Prioridade: P1)

Como mantenedor de `balances-worker`, quero substituir MySQL ou a fila SQS por outro adaptador ou fake sem modificar `daily/service.go`.

**Por que esta prioridade**: além da garantia central da arquitetura hexagonal, aqui o core precisa deixar de depender de `infra` para que o repo volte a compilar.

**Teste independente**: executar a mesma suíte de `service_test.go` com um fake in-memory de `DailyBalanceRepository`/`BalanceEventQueue` e com os adapters reais; ambos devem satisfazer os mesmos contratos.

**Cenários de aceitação**:

1. **Dado** `internal/core/daily/**`, **Quando** inspecionar seus imports, **Então** não há import de `internal/adapters`, driver MySQL, AWS SDK, Echo, `config` nem pacote de eventos de outro módulo.
2. **Dado** um fake de `DailyBalanceRepository`, **Quando** injetado no `Service`, **Então** salvar/atualizar/consultar saldos se comporta como as regras atuais.
3. **Dado** o adapter MySQL real, **Quando** compilado, **Então** satisfaz integralmente a porta.
4. **Dado** um método novo na porta, **Quando** algum adapter não o implementar, **Então** o compilador falha — sem fallback dinâmico.

---

### US2 — Adicionar adaptador de entrada sem duplicar regra (Prioridade: P1)

Como mantenedor, quero que o consumer SQS e um futuro adaptador chamem o mesmo caso de uso pela porta `ProcessBalanceEventUseCase`.

**Por que esta prioridade**: `consumer.New(ctx)` hoje constrói suas próprias dependências, o que gera a inversão `application → infra` e impede testar o consumer com um fake.

**Teste independente**: um adaptador de entrada alternativo invoca `ProcessBalanceEventUseCase` e verifica o mesmo resultado do consumer real, com o mesmo `Service`.

**Cenários de aceitação**:

1. **Dado** o consumer SQS e um segundo adaptador, **Quando** ambos chamam o caso de uso, **Então** utilizam a mesma implementação e as mesmas regras.
2. **Dado** um DTO de qualquer adaptador de entrada, **Quando** convertido para entidade de domínio, **Então** a validação permanece em `domain`.
3. **Dado** um teste do adaptador SQS, **Quando** ele injeta um fake de `ProcessBalanceEventUseCase`, **Então** não são necessários AWS ou LocalStack.

---

### US3 — Compor dependências uma única vez na raiz (Prioridade: P1)

Como operador/mantenedor, quero criar `cmd/main.go` como raiz de composição, com adapters injetados em vez de construídos pelo consumer.

**Por que esta prioridade**: `cmd/` está vazio e `consumer.New(ctx)` concentra a composição — exatamente o que quebra a regra de dependência hoje.

**Teste independente**: subir o worker com adapters fake e verificar uma instância de cada porta por processo e fechamento explícito no graceful shutdown.

**Cenários de aceitação**:

1. **Dado** `cmd/main.go`, **Quando** a aplicação inicia, **Então** cria config, cliente SQS, repositório MySQL, caso de uso, consumer e servidor, injetando as dependências.
2. **Dado** o consumer, **Quando** uma mensagem chega, **Então** ele não chama construtores de adapter; recebe `BalanceEventQueue` e `ProcessBalanceEventUseCase` por parâmetro.
3. **Dado** o endpoint de health, **Quando** chamado, **Então** consulta `HealthChecker` injetado.
4. **Dado** o sinal de shutdown, **Quando** o graceful shutdown termina, **Então** adapters com `Close()` são fechados pela raiz.

---

### US4 — Preservar contrato externo e levantar guarda arquitetural (Prioridade: P2)

Como revisor, quero garantir que o reparo e a migração não alterem o cálculo de saldo diário nem o contrato de eventos, e que a regra de dependência continue válida.

**Por que esta prioridade**: a mudança é estrutural, mas parte dela corrige um build quebrado; é essencial separar "reparo" de "mudança de comportamento".

**Teste independente**: `go test ./...`, `go build ./...`, `go vet ./...`, `make arch-check` e a suíte existente de `daily`.

**Cenários de aceitação**:

1. **Dado** o contrato de evento de balanço, **Quando** a decisão sobre sua origem for aplicada, **Então** campos e tipos permanecem equivalentes aos usados hoje.
2. **Dado** o cálculo de saldo diário, **Quando** comparado ao estado anterior ao reparo, **Então** regras e resultados são idênticos — apenas pacotes mudaram.
3. **Dado** um import de `core` para `adapters`, **Quando** `make arch-check` roda, **Então** o comando falha com arquivo e linha infratores.
4. **Dado** o `git diff`, **Quando** revisado, **Então** as entidades em `internal/core/daily/domain` não têm regra alterada.

---

### US5 — Remover imports órfãos e dependências quebradas (Prioridade: P2)

Como mantenedor, quero eliminar os pacotes inexistentes e as dependências desatualizadas que impedem o build.

**Por que esta prioridade**: existem referências a `internal/shared/domain/events` e a `balances-api/internal/shared/domain/events`, além de `gomock` antigo, `core-sdk` incompatível e `go.sum` incompleto.

**Teste independente**: `go mod tidy` + busca por `internal/shared/domain/events`, `balances-api/config`, `golang/mock/gomock`, `gringotts`, `ProgramAPI` e `ollama` não retornam ocorrências.

**Cenários de aceitação**:

1. **Dado** `internal/worker/application/consumer/interfaces.go`, **Quando** o reparo termina, **Então** não importa mais `balances-api/internal/shared/domain/events`.
2. **Dado** `internal/worker/infra/sqs/service.go`, **Quando** o reparo termina, **Então** não importa mais `internal/shared/domain/events` inexistente.
3. **Dado** `go.mod`/`go.sum`, **Quando** `go mod tidy` roda, **Então** mocks e versões de `core-sdk`/AWS SDK ficam consistentes e o build passa.
4. **Dada** alguma funcionalidade de processamento de balanços, **Quando** comparada ao estado anterior, **Então** não houve alteração de regra.

---

### Casos Limite

- A origem do contrato de eventos precisa de decisão explícita: mover `Event`/`EventType` para `internal/core/daily/domain` ou dependência explícita de outro módulo. A decisão deve ser registrada neste diretório antes da Fase 1.
- O reparo do build (Fase 0) é pré-requisito; nenhuma tarefa de migração pode ser marcada como concluída antes de `go build ./...` passar.
- `config.New()` continua `sync.Once`; o imports de `balances-api/config` em `infra/sqs/config.go` deve ser substituído pelo config deste repo.
- `tracer`/`logger` permanecem dentro do core nesta spec; decorators são fase opcional futura.
- Os `go:generate` de `domain/daily/interfaces.go` e `application/consumer/interfaces.go` devem ser ajustados para as portas finais; `mock.go` é gerado, nunca editado à mão.
- Bugs já documentados na família não são corrigidos aqui.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O core (`internal/core/daily/**`) NÃO DEVE importar `internal/adapters`, driver MySQL, AWS SDK, Echo, `config` nem pacote de eventos de outro módulo.
- **FR-002**: As portas DEVEM ser declaradas em `internal/core/daily/ports` e implementadas pelos adapters; a dependência aponta sempre do adapter para o core.
- **FR-003**: O caso de uso DEVE ser exposto por `ProcessBalanceEventUseCase` no core, consumido pelo adaptador SQS e por qualquer outro adaptador de entrada.
- **FR-004**: A raiz de composição (`cmd/main.go`) DEVE instanciar cliente SQS, repositório, caso de uso, consumer e servidor uma única vez, injetando as dependências.
- **FR-005**: O consumer NÃO DEVE construir adapters nem casos de uso; recebe `BalanceEventQueue` e `ProcessBalanceEventUseCase` por parâmetro.
- **FR-006**: Health checks DEVEM ser expostos como porta `HealthChecker` injetada e consumida pelo adaptador HTTP.
- **FR-007**: O mapeamento de erros de domínio para resposta HTTP DEVE ficar no adaptador de entrada.
- **FR-008**: As portas DEVEM ter nomes que expressem intenção: `BalanceEventQueue`, `DailyBalanceRepository`, `ProcessBalanceEventUseCase`, `HealthChecker` — em vez de `Queue`/`Repository` genéricos.
- **FR-009**: Este repo não contém `ProgramAPI`/`gringotts`/`ollama`; imports de pacotes inexistentes e mocks obsoletos DEVEM ser removidos, e nenhuma porta órfã DEVE permanecer.
- **FR-010**: O comportamento observável NÃO PODE mudar: cálculo de saldo diário, contrato de eventos, consultas MySQL e payloads.
- **FR-011**: DEVE existir `make arch-check` neste repo, executado antes do merge.
- **FR-012**: O índice `docs/specs/README.md` e a documentação de arquitetura afetada DEVEM ser atualizados na mesma mudança de código.
- **FR-013**: O reparo do build e a limpeza de imports NÃO DEVEM alterar regras de negócio observáveis.
- **FR-014**: Este repo DEVE manter um único `spec.md`, `plan.md` e `tasks.md` coerentes com o layout alvo, mesmo que o reparo e a migração ocorram em PRs separados.

### Entidades Principais

- **Porta de entrada (driving port)**: `ProcessBalanceEventUseCase` no core.
- **Porta de saída (driven port)**: `DailyBalanceRepository`, `HealthChecker` no core; `BalanceEventQueue` é a porta de entrada implementada pelo adapter SQS.
- **Adapter de entrada**: consumer SQS (`adapters/inbound/sqs`) e servidor HTTP (`adapters/inbound/http/server`).
- **Adapter de saída**: `adapters/outbound/mysql`.
- **Composition root**: `cmd/main.go` (a criar); único lugar que conhece adapters concretos e configuração.
- **Guarda de arquitetura**: `scripts/check-architecture.sh`, exposta por `make arch-check`.

## Critérios de Sucesso *(obrigatório)*

### Resultados Mensuráveis

- **SC-001**: Após o reparo do baseline, `go test ./...`, `go build ./...` e `go vet ./...` passam neste repo antes e depois da migração.
- **SC-002**: Zero imports de `internal/adapters` a partir de `internal/core` neste repo; zero imports de `application → infra`.
- **SC-003**: Zero chamadas a construtores de adapter fora de `cmd/**` e dos próprios adapters.
- **SC-004**: Diff de `internal/core/daily/domain` restrito a movimento de pacote/imports — nenhuma regra alterada.
- **SC-005**: Nenhuma diferença no cálculo de saldo diário nem no contrato de processamento de eventos.
- **SC-006**: `go mod tidy` sem dependências órfãs e sem referências a pacotes de eventos inexistentes, `gringotts`, `ProgramAPI`, `Griphook` ou `ollama`.
- **SC-007**: `make arch-check` falha quando um import proibido é introduzido artificialmente e passa no estado final.

## Implementação

Concluída em 2026-11-22 em quatro commits de fase na branch `005-hexagonal-adapters`:

- `d0f4f9b` — reparo do baseline, decisão sobre o contrato de eventos, injeção no consumer e `make arch-check`;
- `8cbc249` — movimento físico para `internal/core/**` e `internal/adapters/**`;
- `7bda8b6` — portas nomeadas, `HealthChecker`, construtores com dependências injetadas, mocks com `go.uber.org/mock` e teste de contrato com fake in-memory;
- `ee49622` — `cmd/main.go`, consumer e servidor com portas injetadas, shutdown e testes dos adapters com fakes.

A verificação final cobre `go test ./...`, `go build ./...`, `go vet ./...`, `go generate ./...`, `go mod tidy` e `make arch-check` (inclusive falha provocada por import proibido artificial). Decisões e convenção: [decisions.md](decisions.md) e [../constitution.md](../constitution.md).

## Suposições

- A decisão sobre a origem do contrato de eventos foi tomada na Fase 0 e registrada em [decisions.md](decisions.md): `Event`/`Type` no domínio do core, sem dependência de outro módulo.
- Clientes AWS e conexões MySQL são seguros para reutilização concorrente; confirmar antes da composição compartilhada.
- O contrato externo atual é o correto; correções viram specs separadas.
- Este repo é um módulo Go independente (`go.mod` próprio), sem dependência de tipos internos de `balances-api`.
- Toda a documentação necessária para este repo está neste diretório; não há dependência de links externos.
- Não há CI; a guarda arquitetural é executada por comando local e pelo revisor.
