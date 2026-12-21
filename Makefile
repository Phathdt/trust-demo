-include .env
export

BIN := bin/trust-demo

.PHONY: help env up down sqlc build run migrate-up migrate-down migrate-status hooks verify vet lint test test-integration check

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

verify: ## smoke-test a running server
	go run . verify

vet: ## go vet
	go vet ./...

hooks: ## install git hooks (lefthook)
	lefthook install

lint: ## golangci-lint (includes layer boundary rules)
	go tool golangci-lint run

test: ## unit tests
	go test ./...

test-integration: ## tests against real Postgres (needs `make up migrate-up`)
	TEST_DATABASE_URL=$(DATABASE_URL) go test -count=1 ./...

check: lint test ## lint + tests
