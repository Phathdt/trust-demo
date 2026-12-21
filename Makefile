-include .env
export

BIN := bin/trust-demo

# Testcontainers ignores Docker contexts (OrbStack, Colima, ...); point it at the active one.
export DOCKER_HOST ?= $(shell docker context inspect --format '{{.Endpoints.docker.Host}}' 2>/dev/null)

.PHONY: help sqlc build run migrate-up migrate-down migrate-status hooks vet lint test test-integration test-e2e test-all check

help: ## list targets
	@grep -E '^[a-z-]+:.*##' $(firstword $(MAKEFILE_LIST)) | awk -F':.*## ' '{printf "%-18s %s\n", $$1, $$2}'

sqlc: ## regenerate sqlc code from migrations + queries
	go tool sqlc generate

build: ## build binary into bin/
	go build -o $(BIN) .

run: ## start the HTTP server
	go run . serve

migrate-up: ## apply pending goose migrations
	go run . migrate up

migrate-down: ## roll back the latest migration
	go run . migrate down

migrate-status: ## show migration status
	go run . migrate status

vet: ## go vet
	go vet ./...

hooks: ## install git hooks (lefthook)
	lefthook install

lint: ## golangci-lint (includes layer boundary rules)
	go tool golangci-lint run

test: ## unit tests
	go test ./...

test-integration: ## repository tests on a throwaway Postgres (testcontainers; needs Docker)
	go test -count=1 -tags integration ./modules/...

test-e2e: ## full HTTP flows against the real app and a throwaway Postgres (needs Docker)
	go test -count=1 -tags e2e ./e2e/...

test-all: test test-integration test-e2e ## unit + integration + e2e

check: lint test ## lint + tests
