worker = balances-worker
repository = clodoaldomarques

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down -v

docker-logs:
	docker compose logs -f $(service)

up: docker-up

down: docker-down

logs:
	docker compose logs $(service)

run:
	@set -a; [ -f .env ] && . ./.env; set +a; go run cmd/main.go

build:
	docker build -t $(repository)/$(worker):$(version) -f scripts/docker/Dockerfile .
	docker tag $(repository)/$(worker):$(version) $(repository)/$(worker):latest

push:
	docker push $(repository)/$(worker):$(version)
	docker push $(repository)/$(worker):latest

publish: build push

version:
	docker images | grep $(worker)

# Aplica os manifests do worker no cluster local. O schema e os secrets são
# provisionados pelo infra-local; este alvo só registra o worker e o Service.
apply:
	kubectl apply -f scripts/k8s/

destroy:
	kubectl delete -f scripts/k8s/ --ignore-not-found

restart: destroy apply

test:
	go test ./... -coverprofile cover.out
	go tool cover -html=cover.out

LOCALSTACK_ENDPOINT ?= http://localhost:4566
TOPIC_ARN ?= arn:aws:sns:us-east-1:000000000000:balances-sns-topic

send-event:
	@echo "📤 Publicando evento 'create_account' no tópico balances-sns-topic..."
	@if command -v aws >/dev/null 2>&1; then \
		aws --endpoint-url=$(LOCALSTACK_ENDPOINT) sns publish \
			--topic-arn $(TOPIC_ARN) \
			--message file://scripts/docker/localstack/event.json; \
	else \
		echo "aws CLI não encontrado; usando o awslocal do container localstack"; \
		docker compose exec -T localstack awslocal sns publish \
			--topic-arn $(TOPIC_ARN) \
			--message file:///etc/localstack/init/ready.d/event.json; \
	fi
	@echo "✅ Evento publicado!"

.PHONY: arch-check
arch-check:
	bash scripts/check-architecture.sh

.PHONY: verify
verify:
	go build ./...
	go test ./...
	go vet ./...
	$(MAKE) arch-check

.PHONY: docker-up docker-down docker-logs up down logs run build push publish version test send-event apply destroy restart
