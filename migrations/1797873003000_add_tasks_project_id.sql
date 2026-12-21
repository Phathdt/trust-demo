-- +goose Up
ALTER TABLE tasks
    ADD COLUMN project_id BIGINT NOT NULL REFERENCES projects (id) ON DELETE CASCADE;
CREATE INDEX tasks_project_id_idx ON tasks (project_id);

-- +goose Down
DROP INDEX tasks_project_id_idx;
ALTER TABLE tasks DROP COLUMN project_id;
