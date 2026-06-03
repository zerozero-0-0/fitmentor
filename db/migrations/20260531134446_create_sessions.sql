-- +goose Up
CREATE TABLE sessions (
    id BIGSERIAL PRIMARY KEY,
    google_sub TEXT NOT NULL,
    trained_on DATE NOT NULL,
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (google_sub, trained_on)
);

-- +goose Down
DROP TABLE sessions;
