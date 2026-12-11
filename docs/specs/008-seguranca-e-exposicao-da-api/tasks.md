# Tarefas: Segurança e Exposição da API de Consulta

**Repo**: `github.com/clodoaldomarques/balances-worker` | **Branch**: `008-seguranca-e-exposicao-da-api`

**Entrada**: [spec.md](spec.md) e [plan.md](plan.md).

**Convenção**: `[x]` = concluído e verificável no código; `[ ]` = a fazer.

## Fase 1: Autenticação e isolamento

- [x] T001 [US1] Subir `core-sdk` para `v0.9.0`
- [x] T002 [US1] Aplicar `auth.InterceptorWithConfig` liberando apenas `/`
- [x] T003 [US1] Derivar `org_id` de `x-tenant` e ignorar o parâmetro da query
- [x] T004 [US1] Retornar `401` `ERR0004` quando o tenant estiver ausente
- [x] T005 [US1] Padronizar erros de middleware/Echo com `ERR0004`/`ERR0005`/`ERR0006`
- [x] T006 [US1] Manter `GET /` público e sem regressão

## Fase 2: Contrato e testes

- [x] T007 [US1] Atualizar o OpenAPI para `bearerAuth`, `x-tenant`, `401`/`403` e `1.0.0`
- [x] T008 [US1] Testar ausência de tenant, uso do header e `org_id` ignorado
- [x] T009 [US1] Testar `404`/`405` no envelope e a regressão do health
- [x] T010 [US1] Atualizar README com chamada via Kong e chamada direta

## Fase 3: Exposição e deploy

- [x] T011 [US2] Adicionar a rota `/balances-worker` no Kong com `jwt` e `request-transformer`
- [x] T012 [US2] Incluir `balances-worker` em `APPS` no `infra-local`
- [x] T013 [US2] Atualizar o README do Kong com diagrama e exemplo
- [x] T014 [US3] Criar `scripts/k8s/configmap.yaml`, `deployment.yaml` e `service.yaml`
- [x] T015 [US3] Adicionar `apply`/`destroy`/`restart` ao Makefile

## Fase 4: Documentação e release

- [x] T016 [P] Registrar a spec 008 no índice, `platform.md` e `constitution.md`
- [x] T017 [P] Adicionar nota da spec 008 na spec 007
- [x] T018 Rodar `go build ./...`, `go test -count=1 ./...`, `go vet ./...` e `make arch-check`
- [x] T019 [P] Validar OpenAPI e manifests Kubernetes
- [x] T020 [US3] Commitar, mergear na `main` e publicar `v1.0.0`

## Checkpoint

A consulta só responde ao tenant autenticado, é publicada pelo Kong em `/balances-worker`, o worker possui manifests Kubernetes e a release `v1.0.0` está publicada com o OpenAPI coerente.
