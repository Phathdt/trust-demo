  # AGENTS.md

Go demo of Lauren Tan's inverted pyramid: enforce with code and checks first, prose last. Keep this file short; if a rule here can become a check, make it a check and delete the rule.

## Commands
- `make check` lint (golangci-lint) + unit tests
- `make test-integration` / `make test-e2e` / `make test-all` need Docker (testcontainers); always run them through `make`, which sets `DOCKER_HOST`
- `make sqlc` regenerate `modules/task/infrastructure/query/gen` (never edit generated files)
- `make run` starts the server

## Conventions
- Run `make hooks` once per clone. Commits must use conventional commit format; hooks reject anything else.
- Schema changes: add a new goose file in `migrations/`, then `make sqlc`. Do not edit applied migrations.
- SQL lives in `modules/<name>/infrastructure/query/*.sql`; no inline SQL in Go (raw SQL in integration test setup is the only exception).
- Modules (`modules/auth`, `modules/user`, `modules/project`, `modules/task`, `modules/comment`) must not import each other; relate them through the database (FK, joins in the owning module's SQL), not Go code. Membership belongs to `project`, assignment to `task`, comments to `comment` (which reads `tasks` in its own SQL), login and password hashes to `auth` (which reads `users` in its own SQL).
- Routes registered in `cmd/app.go` after `RequireAuth` need a bearer token; only `/healthz` and `/auth/register|login` are public. Add new module routes after it.
- Layers point inward: cmd/handlers -> application -> domain; infrastructure implements domain interfaces. `.golangci.yml` (depguard) enforces this; a new recurring mistake should become a lint rule there, not a line here.
- New domain errors go in `domain/exceptions`; map them to HTTP codes only in `handlers.ErrorHandler`.
- CLI commands live in `cmd/`; `main.go` only calls `cmd.Execute()`.
- Config comes from env (`.env` is loaded by godotenv, never committed).
