-- name: CreateTask :one
INSERT INTO tasks (project_id, assignee_id, title) VALUES ($1, $2, $3) RETURNING *;

-- name: GetTask :one
SELECT * FROM tasks WHERE id = $1;

-- name: ListTasks :many
SELECT * FROM tasks
WHERE (sqlc.narg('project_id')::bigint IS NULL OR project_id = sqlc.narg('project_id')::bigint)
ORDER BY id;

-- name: UpdateTaskStatus :one
UPDATE tasks SET status = $2 WHERE id = $1 RETURNING *;

-- name: UpdateTaskAssignee :one
UPDATE tasks SET assignee_id = $2 WHERE id = $1 RETURNING *;

-- name: DeleteTask :execrows
DELETE FROM tasks WHERE id = $1;

-- name: GetTaskForUpdate :one
-- Locks the row so the event recorded next describes the state that was really replaced.
SELECT * FROM tasks WHERE id = $1 FOR UPDATE;

-- name: ListTasksByAssigneeForUpdate :many
SELECT * FROM tasks WHERE project_id = $1 AND assignee_id = $2 ORDER BY id FOR UPDATE;

-- name: CreateTaskEvent :one
INSERT INTO task_events (task_id, actor_id, kind, from_value, to_value)
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: ListTaskEvents :many
SELECT * FROM task_events WHERE task_id = $1 ORDER BY id;
