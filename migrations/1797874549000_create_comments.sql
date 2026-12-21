-- +goose Up
-- Lets comments reference a task together with its project, so the author check below can use
-- the same project_id without trusting the caller.
ALTER TABLE tasks ADD CONSTRAINT tasks_id_project_id_key UNIQUE (id, project_id);

CREATE TABLE comments (
    id         BIGSERIAL PRIMARY KEY,
    task_id    BIGINT      NOT NULL,
    project_id BIGINT      NOT NULL,
    author_id  BIGINT,
    body       TEXT        NOT NULL CHECK (length(btrim(body)) BETWEEN 1 AND 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Deleting a task (or its project) deletes its comments.
    CONSTRAINT comments_task_fkey
        FOREIGN KEY (task_id, project_id) REFERENCES tasks (id, project_id) ON DELETE CASCADE,
    -- The author must be a member of the task's project. Removing the member keeps the comment
    -- and clears only author_id; a NULL author skips this check.
    CONSTRAINT comments_author_fkey
        FOREIGN KEY (project_id, author_id) REFERENCES project_members (project_id, user_id)
        ON DELETE SET NULL (author_id)
);
CREATE INDEX comments_task_id_idx ON comments (task_id, id);

-- +goose Down
DROP TABLE comments;
ALTER TABLE tasks DROP CONSTRAINT tasks_id_project_id_key;
