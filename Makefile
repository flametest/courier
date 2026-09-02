APP     := courier
MAIN    := cmd/courier/main.go
BUILD   := dist/$(APP)
CONFIG  ?= deploy/server-config.yaml

POSTGRES_CONTAINER := courier-postgres
POSTGRES_PORT      ?= 5432

.PHONY: build run fmt vet test test-race db-up db-down db-init tidy

build:
	CGO_ENABLED=0 go build -o $(BUILD) $(MAIN)

run:
	go run $(MAIN) --config $(CONFIG)

fmt:
	go fmt ./...

vet:
	go vet ./cmd/... ./internal/... ./pkg/...

# Scope excludes web/ so go tooling does not walk node_modules.
test:
	go test ./cmd/... ./internal/... ./pkg/...

test-race:
	go test -race ./cmd/... ./internal/... ./pkg/...

tidy:
	go mod tidy

db-up:
	docker run -d --name $(POSTGRES_CONTAINER) -p $(POSTGRES_PORT):5432 \
		-e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=courier \
		postgres:17

db-down:
	docker rm -f $(POSTGRES_CONTAINER)

db-init:
	psql "postgresql://postgres:postgres@127.0.0.1:$(POSTGRES_PORT)/courier" -f migration/init.sql
