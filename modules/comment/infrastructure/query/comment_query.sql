-- name: TaskExists :one
SELECT EXISTS (SELECT 1 FROM tasks WHERE id = $1);

-- The project is copied from the task in SQL, so this module reads tasks but never imports the task module.
-- name: CreateComment :one
INSERT INTO comments (task_id, project_id, author_id, body)
SELECT t.id, t.project_id, sqlc.arg(author_id)::bigint, sqlc.arg(body)::text
FROM tasks t
WHERE t.id = sqlc.arg(task_id)::bigint
RETURNING *;

-- name: GetComment :one
SELECT * FROM comments WHERE id = $1;

-- name: ListTaskComments :many
SELECT * FROM comments WHERE task_id = $1 ORDER BY id;

-- name: UpdateCommentBody :one
UPDATE comments SET body = $2, updated_at = now() WHERE id = $1 RETURNING *;

-- name: DeleteComment :execrows
DELETE FROM comments WHERE id = $1;
