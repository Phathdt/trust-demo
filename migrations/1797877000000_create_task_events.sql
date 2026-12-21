-- +goose Up
-- Audit trail of task changes. It is written in the same transaction as the change it describes,
-- so a task can never change without its event, nor an event exist without its change.
CREATE TABLE task_events (
    id         BIGSERIAL   PRIMARY KEY,
    task_id    BIGINT      NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    actor_id   BIGINT,
    kind       TEXT        NOT NULL CHECK (kind IN ('created', 'status_changed', 'assigned')),
    from_value TEXT        NOT NULL DEFAULT '',
    to_value   TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT task_events_actor_fkey FOREIGN KEY (actor_id) REFERENCES users (id) ON DELETE SET NULL
);
CREATE INDEX task_events_task_id_idx ON task_events (task_id, id);

-- +goose Down
DROP TABLE task_events;
