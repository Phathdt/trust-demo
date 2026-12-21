-- +goose Up
-- Login secrets live apart from users so the user module never sees password hashes.
CREATE TABLE credentials (
    user_id       BIGINT      PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    password_hash TEXT        NOT NULL CHECK (password_hash <> ''),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE credentials;
