-- +goose Up
ALTER TABLE sets
DROP COLUMN exercise_name,
ADD COLUMN exercise_id BIGINT NOT NULL REFERENCES exercises (id);
-- +goose Down
ALTER TABLE sets
DROP COLUMN exercise_id,
ADD COLUMN exercise_name VARCHAR(255) NOT NULL;
