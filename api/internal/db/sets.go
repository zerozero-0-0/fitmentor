package db

import "context"

func (s *PostgresStore) DeleteSet(ctx context.Context, setID int64, sessionID int64) error {
	_, err := s.pool.Exec(ctx, `
		DELETE FROM sets
		WHERE id = $1 AND session_id = $2
	`, setID, sessionID)
	return err
}

func (s *PostgresStore) UpdateSet(ctx context.Context, setID int64, sessionID int64, weightKg *float64, reps *int) (*Set, error) {
	var st Set
	err := s.pool.QueryRow(ctx, `
		UPDATE sets
		SET weight_kg = COALESCE($1, weight_kg), reps = COALESCE($2, reps)
		WHERE id = $3 AND session_id = $4
		RETURNING id, session_id, exercise_id, weight_kg, reps, lap_number, order_in_session
	`, weightKg, reps, setID, sessionID).Scan(
		&st.ID, &st.SessionID, &st.ExerciseID, &st.WeightKg, &st.Reps, &st.LapNumber, &st.OrderInSession,
	)
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (s *PostgresStore) CreateSet(ctx context.Context, sessionID int64, exerciseID int64, weightKg *float64, reps *int, lapNumber int, orderInSession int) (*Set, error) {
	var st Set
	err := s.pool.QueryRow(ctx, `
		INSERT INTO sets (session_id, exercise_id, weight_kg, reps, lap_number, order_in_session)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, session_id, exercise_id, weight_kg, reps, lap_number, order_in_session
	`, sessionID, exerciseID, weightKg, reps, lapNumber, orderInSession).Scan(
		&st.ID, &st.SessionID, &st.ExerciseID, &st.WeightKg, &st.Reps, &st.LapNumber, &st.OrderInSession,
	)
	if err != nil {
		return nil, err
	}
	return &st, nil
}
