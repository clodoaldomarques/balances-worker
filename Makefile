worker = balances-worker
repository = clodoaldomarques

run:
	go run cmd/main.go

build:
	docker build -t $(repository)/$(worker):$(version) -f scripts/docker/Dockerfile .
	docker tag $(repository)/$(worker):$(version) $(repository)/$(worker):latest

push:
	docker push $(repository)/$(worker):$(version)
	docker push $(repository)/$(worker):latest

publish: build push

version:
	docker images | grep $(worker)

test:
	go test ./... -coverprofile cover.out
	go tool cover -html=cover.out

.PHONY: arch-check
arch-check:
	bash scripts/check-architecture.sh

.PHONY: verify
verify:
	go build ./...
	go test ./...
	go vet ./...
	$(MAKE) arch-check
