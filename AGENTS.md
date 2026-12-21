  # AGENTS.md

Go demo of Lauren Tan's inverted pyramid: enforce with code and checks first, prose last. Keep this file short; if a rule here can become a check, make it a check and delete the rule.

## Commands
- `make check` lint (golangci-lint) + unit tests
- `make up migrate-up test-integration` tests against real Postgres
- `make sqlc` regenerate `modules/task/infrastructure/query/gen` (never edit generated files)
- `make run` / `make verify` start the server / smoke-test it

## Conventions
- Run `make hooks` once per clone. Commits must use conventional commit format; hooks reject anything else.
- Schema changes: add a new goose file in `migrations/`, then `make sqlc`. Do not edit applied migrations.
- SQL lives in `modules/<name>/infrastructure/query/*.sql`; no inline SQL in Go (integration test setup is the only exception).
- Modules (`modules/user`, `modules/project`, `modules/task`) must not import each other; relate them through the database (FK, joins in the owning module's SQL), not Go code. Membership belongs to `project`, assignment to `task`.
- Layers point inward: cmd/handlers -> application -> domain; infrastructure implements domain interfaces. `.golangci.yml` (depguard) enforces this; a new recurring mistake should become a lint rule there, not a line here.
- New domain errors go in `domain/exceptions`; map them to HTTP codes only in `handlers.ErrorHandler`.
- CLI commands live in `cmd/`; `main.go` only calls `cmd.Execute()`.
- Config comes from env (`.env` is loaded by godotenv, never committed).
