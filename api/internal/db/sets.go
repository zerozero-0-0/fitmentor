package db

import "context"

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
