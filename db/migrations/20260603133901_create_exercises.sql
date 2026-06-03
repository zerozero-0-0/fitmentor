-- +goose Up
CREATE TABLE exercises (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    muscle_group TEXT NOT NULL,
    equipment TEXT NOT NULL,
    is_cardio BOOLEAN NOT NULL DEFAULT FALSE,
    available_weights NUMERIC [] NOT NULL DEFAULT '{}'
);
-- +goose Down
DROP TABLE exercises;
