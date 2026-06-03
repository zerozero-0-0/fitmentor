-- +goose Up
CREATE TABLE sets (
    id BIGSERIAL PRIMARY KEY,
    session_id BIGINT NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    exercise_name TEXT NOT NULL,
    weight_kg INTEGER NOT NULL,
    reps INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- +goose Down
DROP TABLE sets;
