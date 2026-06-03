package db

import "context"

func (s *PostgresStore) ListExercises(ctx context.Context) ([]Exercise, error) {
	rows, err := s.pool.Query(
		ctx, `
		SELECT id, name, muscle_group, equipment, is_cardio, available_weights
		FROM exercise
		ORDER BY id
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exercises []Exercise

	for rows.Next() {}
}