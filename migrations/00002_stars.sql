-- +goose Up
CREATE TABLE IF NOT EXISTS stars (
    id         INTEGER PRIMARY KEY,
    starred_at DATETIME NOT NULL,
    data       TEXT NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS stars;
