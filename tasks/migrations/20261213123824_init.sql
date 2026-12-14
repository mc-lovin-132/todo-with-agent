-- +goose Up
CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    owner_id INTEGER NOT NULL,
    title VARCHAR(100) NOT NULL CHECK (char_length(title) >= 1),
    description TEXT NOT NULL CHECK (char_length(description) <= 1000)
);

CREATE INDEX idx_tasks_owner_id ON tasks (owner_id);

-- +goose Down
DROP TABLE tasks;
