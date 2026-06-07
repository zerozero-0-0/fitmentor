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
