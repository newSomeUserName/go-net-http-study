-- +goose Up
CREATE TABLE notes (
    id   INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title TEXT NOT NULL
);
-- +goose Down
DROP TABLE notes;