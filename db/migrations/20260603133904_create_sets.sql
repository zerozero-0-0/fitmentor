-- +goose Up
CREATE TABLE sets (
    id BIGSERIAL PRIMARY KEY,
    session_id BIGINT NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    exercise_id BIGINT NOT NULL REFERENCES exercises (id),
    weight_kg NUMERIC(5, 1),
    reps INTEGER,
    lap_number INTEGER NOT NULL DEFAULT 1,
    order_in_session INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE sets;
