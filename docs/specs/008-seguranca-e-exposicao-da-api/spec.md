# Especificação da Funcionalidade: Segurança e Exposição da API de Consulta

**Branch da funcionalidade**: `008-seguranca-e-exposicao-da-api`

**Criado**: 2026-12-10

**Status**: Implementada em 2026-12-10 — especificação **prescritiva**

**Entrada**: [spec 007](../007-api-consulta-saldo-por-periodo/spec.md), [spec 002](../002-api-de-health/spec.md), `core-sdk/pkg/auth` e a configuração do Kong em `infra-local`

> **Escopo**: tirar a consulta de saldo do modo piloto sem autenticação, derivar o tenant do header confiável injetado pelo gateway, publicar a rota no Kong e levar o worker para o cluster local. O caminho de escrita, o consumer SQS e o health permanecem inalterados. A versão de estreia do worker é **v1.0.0**.
>
> **Migração posterior**: a consulta foi movida para o `balances-api` e publicada pelo Kong em `/balances-api/v1/balances/daily`. O worker não tem mais rota no Kong; permanece apenas com a projeção SQS e o health local. O diagrama e os exemplos abaixo descrevem o estado histórico desta spec.

## Contexto e Motivação

A spec 007 entregou `GET /v1/balances/daily`, mas com duas limitações explícitas: nenhuma autenticação e `org_id` vindo da query string. Isso permitia que qualquer cliente com acesso à porta consultasse outra organização apenas trocando o parâmetro.

Esta spec fecha a lacuna usando o mesmo modelo do `balances-api`:

```text
cliente --(Authorization: Bearer <jwt>)--> Kong :30080
                                              │  valida iss/exp
                                              │  remove x-tenant do cliente
                                              │  injeta x-tenant = custom_id
                                              ▼
                              /balances-worker/v1/balances/daily
                                              │
                                              ▼
                              balances-worker:5000
                              (valida x-tenant e ignora org_id)
```

O tenant autenticado passa a ser a **única fonte** de `org_id` na consulta. O worker continua validando o header como defesa em profundidade, mesmo atrás do gateway.

## Cenários de Usuário e Testes *(obrigatório)*

### US1 — Isolar consultas por tenant (Prioridade: P1)

Como operador de segurança, quero que a consulta só retorne dados do tenant autenticado, para impedir acesso cruzado entre organizações.

**Por que esta prioridade**: a rota lê dados financeiros multi-tenant e estava aberta.

**Teste independente**: chamar `GET /v1/balances/daily` sem `x-tenant` e receber `401`; chamar com `x-tenant: TN-Test` e `org_id=TN-Other` na query e verificar que o caso de uso recebe `TN-Test`.

**Cenários de aceitação**:

1. **Dado** o servidor HTTP, **Quando** uma requisição chega sem `x-tenant`, **Então** responde `401` com `ERR0004` e não chama o caso de uso.
2. **Dado** `x-tenant: TN-Test`, **Quando** a consulta é válida, **Então** o caso de uso recebe `orgID = TN-Test`.
3. **Dado** `x-tenant: TN-Test` e `org_id=TN-Other` na query, **Quando** a consulta é válida, **Então** o parâmetro é ignorado e o caso de uso recebe `TN-Test`.
4. **Dado** `GET /`, **Quando** chamado sem `x-tenant`, **Então** continua respondendo `200` (health público).
5. **Dado** uma rota inexistente, **Quando** autenticada, **Então** responde `404` com `ERR0006`.
6. **Dado** um método não permitido, **Quando** autenticado, **Então** responde `405` com `ERR0006`.

### US2 — Publicar a rota no gateway (Prioridade: P1)

Como cliente externo, quero consultar a série diária pelo Kong com um JWT, para não acessar o worker diretamente.

**Por que esta prioridade**: expor a porta do worker sem gateway anularia a autenticação.

**Teste independente**: validar o `ConfigMap` do Kong e verificar a rota `/balances-worker`, os plugins `jwt` e `request-transformer`, e o upstream `balances-worker:5000`.

**Cenários de aceitação**:

1. **Dado** o Kong configurado, **Quando** a configuração é aplicada, **Então** existe a rota `/balances-worker` com `strip_path: true`.
2. **Dado** um JWT válido, **Quando** o cliente chama `/balances-worker/v1/balances/daily`, **Então** o Kong injeta `x-tenant` e encaminha para `balances-worker:5000/v1/balances/daily`.
3. **Dado** um JWT ausente ou inválido, **Quando** o cliente chama a rota, **Então** o Kong responde `401` antes do worker.
4. **Dado** um header `x-tenant` forjado pelo cliente, **Quando** a requisição passa pelo Kong, **Então** o header é removido e substituído pelo `custom_id` do consumidor.
5. **Dado** `infra-local`, **Quando** `make apps` roda, **Então** o `balances-worker` é incluído no loop de aplicação.

### US3 — Versionar e operar o worker no cluster (Prioridade: P2)

Como mantenedor, quero manifests Kubernetes e uma versão de estreia, para que o worker seja implantável e rastreável.

**Por que esta prioridade**: o worker já roda em Docker Compose, mas não tinha Deployment/Service nem tag de release.

**Teste independente**: aplicar `scripts/k8s/` em um cluster local e verificar Deployment, Service e probes; validar `v1.0.0` no OpenAPI e na tag Git.

**Cenários de aceitação**:

1. **Dado** `scripts/k8s/`, **Quando** aplicado, **Então** cria `ConfigMap balances-worker-env`, `Deployment balances-worker` e `Service balances-worker:5000`.
2. **Dado** o Deployment, **Quando** o pod inicia, **Então** as probes usam `GET /` e o worker recebe MySQL/SQS por env/secret.
3. **Dado** `make apply` no repo do worker, **Quando** executado, **Então** aplica os manifests.
4. **Dado** o release, **Quando** a tag `v1.0.0` é criada, **Então** o CI publica a imagem `clodoaldomarques/balances-worker:1.0.0`.
5. **Dado** o OpenAPI, **Quando** lido, **Então** declara `version: 1.0.0`, `bearerAuth` e o header `x-tenant`.

### Casos Limite

- Chamada direta ao worker sem Kong pode forjar `x-tenant`; a porta deve permanecer interna (ClusterIP/rede local).
- O Kong do lab usa segredo HS256 compartilhado entre tenants; aceitável apenas em demonstração.
- `org_id` na query é ignorado, não rejeitado, para não quebrar clientes antigos do piloto.
- O health não valida tenant nem banco; o contrato da spec 002 permanece congelado.
- A rota não tem paginação; o risco da spec 007 continua válido.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O servidor DEVE aplicar o interceptor de tenant do `core-sdk`, liberando apenas `/`. *(US1)*
- **FR-002**: Requisições sem `x-tenant` DEVEM responder `401` com `ERR0004` e não chamar o caso de uso. *(US1)*
- **FR-003**: O handler DEVE usar `auth.GetTenant` como `org_id`, ignorando `org_id` da query. *(US1)*
- **FR-004**: Erros de middleware e do Echo DEVEM usar o envelope `{code,error}` com `ERR0004`/`ERR0005`/`ERR0006`. *(US1)*
- **FR-005**: `GET /` DEVE continuar público e responder `200`. *(US1)*
- **FR-006**: O Kong DEVE expor `/balances-worker` para `balances-worker:5000` com `jwt` e `request-transformer`. *(US2)*
- **FR-007**: O Kong DEVE remover `x-tenant`/`x-caller`/`x-version` do cliente e injetar `x-tenant` e `x-caller:kong`. *(US2)*
- **FR-008**: `infra-local` DEVE incluir `balances-worker` em `APPS`. *(US2)*
- **FR-009**: O repo DEVE ter `scripts/k8s/{configmap,deployment,service}.yaml` e alvos `apply`/`destroy`/`restart`. *(US3)*
- **FR-010**: O OpenAPI DEVE declarar `version: 1.0.0`, `bearerAuth`, `x-tenant` e as respostas `401`/`403`. *(US3)*
- **FR-011**: A release `v1.0.0` DEVE ser criada após a verificação e publicada no upstream. *(US3)*
- **FR-012**: consumer SQS, caminho de escrita, schema MySQL e `GET /` NÃO DEVEM mudar de contrato. *(US1, US3)*

### Entidades Principais

| Entidade | Campos | Origem |
|---|---|---|
| `ErrorResponse` | `code`, `error` | envelope HTTP |
| `balances-worker-env` | `APP_PORT`, MySQL, AWS, fila SQS | ConfigMap |
| Rota Kong | `/balances-worker`, `jwt`, `request-transformer` | `infra-local/minikube/kong/configmap.yaml` |
| Release | `v1.0.0` | tag Git + CI |

## Critérios de Sucesso *(obrigatório)*

- **SC-001**: Sem `x-tenant`, a consulta retorna `401` e zero chamadas ao caso de uso.
- **SC-002**: Com `x-tenant`, o caso de uso recebe exatamente o tenant do header, mesmo com `org_id` divergente na query.
- **SC-003**: O Kong publica `/balances-worker` com JWT e injeção de tenant.
- **SC-004**: `make apps` no `infra-local` aplica o worker no cluster.
- **SC-005**: `go build ./...`, `go test ./...`, `go vet ./...` e `make arch-check` passam.
- **SC-006**: A tag `v1.0.0` e o OpenAPI `1.0.0` estão consistentes e publicados.
