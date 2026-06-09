package db

import "context"

func (s *PostgresStore) ListExercises(ctx context.Context) ([]Exercise, error) {
	rows, err := s.pool.Query(
		ctx, `
		SELECT id, name, muscle_group, equipment, is_cardio, available_weights
		FROM exercises
		ORDER BY id
	`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exercises []Exercise

	for rows.Next() {
		var e Exercise
		if err := rows.Scan(
			&e.ID,
			&e.Name,
			&e.MuscleGroup,
			&e.Equipment,
			&e.IsCardio,
			&e.AvailableWeights,
		); err != nil {
			return nil, err
		}
		exercises = append(exercises, e)
	}

	return exercises, nil
}
