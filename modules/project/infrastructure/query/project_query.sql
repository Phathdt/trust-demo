-- name: CreateProject :one
INSERT INTO projects (name, description) VALUES ($1, $2) RETURNING *;

-- name: GetProject :one
SELECT * FROM projects WHERE id = $1;

-- name: ListProjects :many
SELECT * FROM projects ORDER BY id;

-- name: UpdateProject :one
UPDATE projects SET name = $2, description = $3 WHERE id = $1 RETURNING *;

-- name: DeleteProject :execrows
DELETE FROM projects WHERE id = $1;

-- name: AddProjectMember :exec
INSERT INTO project_members (project_id, user_id) VALUES ($1, $2)
ON CONFLICT (project_id, user_id) DO NOTHING;

-- name: GetProjectMember :one
SELECT u.id AS user_id, u.name, u.email
FROM project_members pm JOIN users u ON u.id = pm.user_id
WHERE pm.project_id = $1 AND pm.user_id = $2;

-- name: ListProjectMembers :many
SELECT u.id AS user_id, u.name, u.email
FROM project_members pm JOIN users u ON u.id = pm.user_id
WHERE pm.project_id = $1
ORDER BY u.id;

-- name: RemoveProjectMember :execrows
DELETE FROM project_members WHERE project_id = $1 AND user_id = $2;
