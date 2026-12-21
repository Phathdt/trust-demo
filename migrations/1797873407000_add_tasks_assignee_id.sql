-- +goose Up
-- The composite key makes "assignee must be a member of the task's project" a database invariant.
-- NO ACTION on delete: a member who still has tasks cannot be removed, nor their user deleted.
ALTER TABLE tasks
    ADD COLUMN assignee_id BIGINT NOT NULL,
    ADD CONSTRAINT tasks_assignee_fkey
        FOREIGN KEY (project_id, assignee_id) REFERENCES project_members (project_id, user_id);
CREATE INDEX tasks_assignee_id_idx ON tasks (assignee_id);

-- +goose Down
DROP INDEX tasks_assignee_id_idx;
ALTER TABLE tasks DROP CONSTRAINT tasks_assignee_fkey, DROP COLUMN assignee_id;
