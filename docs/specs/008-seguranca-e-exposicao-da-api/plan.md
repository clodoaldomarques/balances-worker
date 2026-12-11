# Plano Técnico: Segurança e Exposição da API de Consulta

**Repo**: `github.com/clodoaldomarques/balances-worker`

**Entrada**: [spec.md](spec.md), [spec 007](../007-api-consulta-saldo-por-periodo/spec.md) e `infra-local/minikube/kong/configmap.yaml`

## Decisões

| Decisão | Motivo | Alternativa descartada |
|---|---|---|
| Subir `core-sdk` para `v0.9.0` | `pkg/auth` só existe a partir dessa tag | Copiar o interceptor para o worker |
| Usar `auth.InterceptorWithConfig` | Mesmo modelo do `balances-api`, com defesa em profundidade | Validar JWT dentro do worker |
| `org_id` vem exclusivamente de `x-tenant` | Elimina acesso cruzado por query string | Manter `org_id` e comparar com o header |
| Ignorar `org_id` na query em vez de rejeitar | Evita quebrar clientes do piloto da spec 007 | Retornar `400` para parâmetro desconhecido |
| Health fora do interceptor | Probes do Kubernetes/docker-compose precisam continuar públicas | Exigir tenant no `/` |
| Envelope de erro customizado no servidor | Middleware e Echo passam a responder no mesmo contrato | Deixar o Echo responder `{"message":...}` |
| Rota Kong `/balances-worker` com `strip_path` | Mantém o path `/v1/balances/daily` no upstream | Reescrever o path no Kong |
| Deployment/Service no próprio repo do worker | Segue o padrão do `balances-api` e do `ledger-worker` | Manifests apenas no `infra-local` |
| `Recreate` e uma réplica | Evita dois consumers concorrentes no lab | Deployment com múltiplas réplicas |
| Release `v1.0.0` | Primeira versão publicável do worker | `v1.1.0`/`v0.2.0` |

## Modelo de segurança

```text
1. Kong valida o JWT (iss/exp) e identifica o consumidor.
2. Kong remove x-tenant, x-caller e x-version enviados pelo cliente.
3. Kong injeta x-tenant = custom_id e x-caller = kong.
4. O worker exige x-tenant e usa esse valor como org_id.
5. A query org_id é ignorada; não há como escolher outro tenant.
```

O interceptor do `core-sdk` retorna `401 missing tenant` quando o header falta. O servidor converte esse erro para `{"code":"ERR0004","error":"missing tenant"}`. `403` fica reservado para futuras checagens de posse de recurso, e `404`/`405` usam `ERR0006`.

## Contrato

```http
GET /balances-worker/v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-05
Authorization: Bearer <jwt>
```

O cliente **não** envia `x-tenant`; o Kong injeta. Em chamada direta ao worker:

```http
GET /v1/balances/daily?account_id=1234&from=2024-12-01&to=2024-12-05
x-tenant: TN-Test
```

## Arquivos

```text
balances-worker/
├── api/openapi.yaml                         # bearerAuth + x-tenant + 1.0.0
├── go.mod                                   # core-sdk v0.9.0
├── internal/adapters/inbound/http/
│   ├── errors.go                            # ERR0004/5/6
│   ├── daily/handler.go                     # tenant como org_id
│   └── server/server.go                     # interceptor + error handler
└── scripts/k8s/
    ├── configmap.yaml
    ├── deployment.yaml
    └── service.yaml

infra-local/
├── Makefile                                 # APPS += balances-worker
└── minikube/kong/
    ├── configmap.yaml                       # rota /balances-worker
    └── README.md                            # diagrama e exemplo
```

## Kubernetes

- `ConfigMap balances-worker-env`: porta, MySQL, LocalStack, fila SQS.
- `Secret mysql-credentials`: `admin_user`/`admin_password`.
- `Secret aws-credentials`: chaves do LocalStack.
- `Deployment`: imagem `clodoaldomarques/balances-worker:latest`, probes em `/`.
- `Service balances-worker:5000` do tipo `ClusterIP`, consumido pelo Kong.

## Release

1. Verificar `go build`, `go test`, `go vet` e `make arch-check`.
2. Commitar a spec 007, depois a 008.
3. Fazer merge fast-forward na `main`.
4. Criar e publicar a tag `v1.0.0`.
5. O CI gera a imagem `clodoaldomarques/balances-worker:1.0.0` e `latest`.

## Riscos

- **Acesso direto**: `x-tenant` é confiável apenas atrás do Kong; mantenha o Service como `ClusterIP` e a porta local restrita.
- **HS256 compartilhado**: o Kong do lab usa um segredo para todos os tenants; não reutilizar em produção.
- **Sem paginação**: o risco da spec 007 permanece.
- **Migração de clientes**: clientes do piloto que enviavam `org_id` continuam funcionando, mas precisam passar a enviar `x-tenant` em chamadas diretas.
- **Tag**: a release depende de push para o GitHub; o push da imagem depende dos secrets do CI.

## Verificação

```bash
go build ./...
go test -count=1 ./...
go vet ./...
make arch-check
python3 -c "import yaml; yaml.safe_load(open('api/openapi.yaml'))"
kubectl apply --dry-run=client -f scripts/k8s/
```
