-- +goose Up
-- Mirrors the limits enforced by the domain and the request validation tags.
-- Fails if existing rows already exceed them; trim those rows first.
ALTER TABLE tasks ADD CONSTRAINT tasks_title_length CHECK (char_length(title) <= 200);
ALTER TABLE projects ADD CONSTRAINT projects_description_length CHECK (char_length(description) <= 2000);

-- +goose Down
ALTER TABLE projects DROP CONSTRAINT projects_description_length;
ALTER TABLE tasks DROP CONSTRAINT tasks_title_length;
