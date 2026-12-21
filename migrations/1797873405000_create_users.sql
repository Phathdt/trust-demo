-- +goose Up
CREATE TABLE users (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 100),
    email      TEXT        NOT NULL UNIQUE CHECK (length(email) <= 254 AND position('@' in email) > 1),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE users;
