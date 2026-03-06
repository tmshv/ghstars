-- +goose Up
CREATE TABLE IF NOT EXISTS storage (
    key   TEXT PRIMARY KEY,
    value TEXT
);

-- +goose Down
DROP TABLE IF EXISTS storage;
