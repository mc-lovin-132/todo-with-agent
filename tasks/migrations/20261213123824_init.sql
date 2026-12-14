-- +goose Up
CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    owner_id INTEGER NOT NULL,
    title VARCHAR(100) NOT NULL,
    description TEXT NOT NULL
);

CREATE INDEX idx_tasks_owner_id ON tasks (owner_id);

-- +goose Down
DROP TABLE tasks;
