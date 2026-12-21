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
