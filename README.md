# trust-demo

Demo of the inverted pyramid from Lauren Tan (poteto): put most effort into codebase design and deterministic checks, verify at runtime, keep prose minimal. Research notes and the layer-to-code mapping are in [docs/inverted-pyramid.md](docs/inverted-pyramid.md).

Stack: Go 1.27.5, Fiber v3, sqlc (pgx/v5), goose, Postgres 17, urfave/cli v3, godotenv, golangci-lint.

## Quick start

```bash
make up            # creates .env, starts Postgres on :5439
make migrate-up    # goose migrations
make run           # server on :3000
make verify        # in another terminal: end-to-end smoke test
make down
```

## Layout

```
main.go                      calls cmd.Execute()
cmd/                         urfave/cli commands: serve, migrate (up|down|status), verify
cmd/handlers/                Fiber HTTP handlers (project, task)
migrations/                  goose SQL files (embedded; also sqlc's schema source)
modules/{project,task}/      one module each, same shape:
  domain/{entities,exceptions,interfaces}
  application/{dto,services}
  infrastructure/{query,query/gen,repositories}
```

## API

One project has many tasks (`tasks.project_id` is required, `ON DELETE CASCADE`). The modules never import each other; the link lives in the database.

- `GET /healthz`
- Projects: `POST /projects` · `GET /projects` · `GET /projects/:id` · `PUT /projects/:id` · `DELETE /projects/:id`
- Tasks: `POST /tasks` (body needs `project_id`) · `GET /tasks[?project_id=]` · `GET /tasks/:id` · `PATCH /tasks/:id/status` · `DELETE /tasks/:id`

## Testing

`make check` runs golangci-lint (including layer boundary rules via depguard) and unit tests. `make up migrate-up test-integration` also runs repository tests against Postgres.

Git hooks (lefthook) run gofmt, lint and sqlc drift checks on commit, enforce conventional commit messages, and run tests on push. Install them once with `make hooks`.

Run `make help` for all targets. Agent guidance is in [AGENTS.md](AGENTS.md).
