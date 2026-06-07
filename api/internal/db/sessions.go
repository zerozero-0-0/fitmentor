package db

import (
	"context"
	"time"
)

func (s *PostgresStore) ListSessions(ctx context.Context, googleSub string) ([]Session, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, google_sub, trained_on, created_at
		FROM sessions
		WHERE google_sub = $1
		ORDER BY trained_on DESC
	`, googleSub)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var sess Session
		if err := rows.Scan(&sess.ID, &sess.GoogleSub, &sess.TrainedOn, &sess.CreatedAt); err != nil {
			return nil, err
		}
		sessions = append(sessions, sess)
	}
	return sessions, nil
}

func (s *PostgresStore) DeleteSession(ctx context.Context, id int64, googleSub string) error {
	_, err := s.pool.Exec(ctx, `
		DELETE FROM sessions
		WHERE id = $1 AND google_sub = $2
	`, id, googleSub)
	return err
}

func (s *PostgresStore) GetSession(ctx context.Context, id int64, googleSub string) (*SessionDetail, error) {
	var sess Session
	err := s.pool.QueryRow(ctx, `
		SELECT id, google_sub, trained_on, created_at
		FROM sessions
		WHERE id = $1 AND google_sub = $2
	`, id, googleSub).Scan(&sess.ID, &sess.GoogleSub, &sess.TrainedOn, &sess.CreatedAt)
	if err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, session_id, exercise_id, weight_kg, reps, lap_number, order_in_session
		FROM sets
		WHERE session_id = $1
		ORDER BY order_in_session
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sets []Set
	for rows.Next() {
		var st Set
		if err := rows.Scan(&st.ID, &st.SessionID, &st.ExerciseID, &st.WeightKg, &st.Reps, &st.LapNumber, &st.OrderInSession); err != nil {
			return nil, err
		}
		sets = append(sets, st)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &SessionDetail{Session: sess, Sets: sets}, nil
}

func (s *PostgresStore) CreateSession(ctx context.Context, googleSub string, trainedOn time.Time) (*Session, error) {
	var sess Session
	err := s.pool.QueryRow(ctx, `
		INSERT INTO sessions (google_sub, trained_on)
		VALUES ($1, $2)
		RETURNING id, google_sub, trained_on, created_at
	`, googleSub, trainedOn).Scan(&sess.ID, &sess.GoogleSub, &sess.TrainedOn, &sess.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &sess, nil
}
