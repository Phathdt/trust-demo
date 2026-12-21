# trust-demo

Demo of the inverted pyramid from Lauren Tan (poteto): put most effort into codebase design and deterministic checks, verify at runtime, keep prose minimal. Research notes and the layer-to-code mapping are in [docs/inverted-pyramid.md](docs/inverted-pyramid.md).

Stack: Go 1.27.5, Fiber v3, sqlc (pgx/v5), goose, Postgres 17, urfave/cli v3, godotenv, golangci-lint, testcontainers.

## Quick start

```bash
cp .env.example .env         # then set JWT_SECRET (32+ random bytes)
docker compose up -d --wait   # Postgres on :5439
make migrate-up               # goose migrations
make run                      # server on :3000
docker compose down           # when finished
```

## Layout

```
main.go                      calls cmd.Execute()
cmd/                         urfave/cli commands: serve, migrate (up|down|status); NewApp wires modules to HTTP
cmd/handlers/                Fiber HTTP handlers (auth, user, project, task, comment)
migrations/                  goose SQL files (embedded; also sqlc's schema source)
e2e/                         HTTP flows against the real app (build tag e2e)
internal/testdb/             throwaway migrated Postgres via testcontainers
modules/{auth,user,project,task,comment}/ one module each, same shape:
  domain/{entities,exceptions,interfaces}
  application/{dto,services}
  infrastructure/{query,query/gen,repositories}   (auth also has jwt/ and password/)
```

## API

Relations (enforced by the database, so the modules never import each other):
- A project has many tasks (`tasks.project_id`, `ON DELETE CASCADE`).
- A project has many users and a user can be in many projects (`project_members`).
- Each task is assigned to exactly one user, who must be a member of the task's project (composite foreign key).
- A member who still has assigned tasks cannot be removed and their user cannot be deleted (409).
- A task has many comments. The author must be a member of the task's project. If the author is later removed from the project the comment stays with `author_id: null`; deleting the task or project deletes its comments.

- Auth: `JWT_SECRET` (at least 32 bytes) and optional `JWT_TTL` (default `1h`) are required by `serve`. Passwords are bcrypt-hashed in a separate `credentials` table that only the auth module reads. Login failures always answer 401 `invalid email or password`, whether the email exists or not.
- Validation: request DTOs carry `validate` tags ([go-playground/validator](https://github.com/go-playground/validator)), checked by Fiber inside `c.Bind().JSON`. A failed rule answers 422 `{"error":"validation failed","fields":[{"field":"name","rule":"required"}]}`; malformed JSON stays 400. Tags check shape only (required, `gt=0` ids, max lengths, status `oneof`). Limits (characters): user/project/auth name 100, email 254, task title 200, project description 2000, comment body 2000; titles and descriptions are also capped by DB `CHECK` constraints; trimming, blank values, email shape and password bytes remain in each module's entities.
- Public: `GET /healthz` · `POST /auth/register` (body `name`, `email`, `password` of 8-72 bytes) · `POST /auth/login` (body `email`, `password`). Both return `{access_token, token_type, expires_at, user}`.
- Every route below needs `Authorization: Bearer <access_token>` and answers 401 without it. Routes registered after `RequireAuth` in `cmd/app.go` are protected by default, so a new module cannot be exposed by accident.
- `GET /auth/me`
- Users: `POST /users` · `GET /users` · `GET /users/:id` · `PUT /users/:id` · `DELETE /users/:id`
- Projects: `POST /projects` · `GET /projects` · `GET /projects/:id` · `PUT /projects/:id` · `DELETE /projects/:id`
- Members: `POST /projects/:id/members` (body `user_id`) · `GET /projects/:id/members` · `DELETE /projects/:id/members/:user_id`
- Transactions (one transaction, several tables): each module exposes a `UnitOfWork` port (`Do(ctx, fn)`) that commits when `fn` succeeds and rolls back on any error, panic included. Services keep the business rules; infrastructure only opens the transaction (`pgx.BeginFunc`).
  - Every task write records an event in `task_events` in the same transaction (`created`, `status_changed`, `assigned`), naming the authenticated caller; repeating the current status or assignee is a no-op that writes nothing. `GET /tasks/:id/events` returns the trail. Deleting the actor keeps the event with `actor_id: null`.
  - `POST /tasks/reassign` (body `project_id`, `from_user_id`, `to_user_id`) moves all of one user's tasks in a project to another member and writes one event per task. If the target is not a member, or any step fails, nothing moves and no event is written.
  - `POST /projects` accepts `member_ids`: the project and its members are created together, so one unknown user means no project.
- Tasks: `POST /tasks` (body needs `project_id` and `assignee_id`) · `GET /tasks[?project_id=]` · `GET /tasks/:id` · `PATCH /tasks/:id/status` · `PATCH /tasks/:id/assignee` (body `assignee_id`, must be a project member) · `DELETE /tasks/:id`
- Comments: `POST /tasks/:id/comments` (body `author_id`, `body`) · `GET /tasks/:id/comments` · `GET /comments/:id` · `PATCH /comments/:id` (body `body`) · `DELETE /comments/:id`

## Testing

| Command | What it runs | Needs Docker |
|---------|--------------|--------------|
| `make check` | golangci-lint (layer and module rules via depguard) + unit tests | no |
| `make test-integration` | repository tests (build tag `integration`) | yes |
| `make test-e2e` | full HTTP flows through the real app (build tag `e2e`) | yes |
| `make test-all` | all of the above tests | yes |

Integration and e2e tests start their own Postgres with testcontainers and migrate it with goose, so they need no `.env`, no running compose stack and no cleanup. Run them through `make`: it points testcontainers at the active Docker context (OrbStack, Colima, ...), which plain `go test` does not.

Git hooks (lefthook) run gofmt, lint and sqlc drift checks on commit, enforce conventional commit messages, and run all tests (unit, integration, e2e) on push, which needs Docker. Install them once with `make hooks`.

Run `make help` for all targets. Agent guidance is in [AGENTS.md](AGENTS.md).
