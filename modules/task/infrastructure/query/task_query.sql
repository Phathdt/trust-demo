-- name: CreateTask :one
INSERT INTO tasks (title) VALUES ($1) RETURNING *;

-- name: GetTask :one
SELECT * FROM tasks WHERE id = $1;

-- name: ListTasks :many
SELECT * FROM tasks ORDER BY id;

-- name: UpdateTaskStatus :one
UPDATE tasks SET status = $2 WHERE id = $1 RETURNING *;

-- name: DeleteTask :execrows
DELETE FROM tasks WHERE id = $1;
