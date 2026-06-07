package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Exercise struct {
	ID               int64
	Name             string
	MuscleGroup      string
	Equipment        string
	IsCardio         bool
	AvailableWeights []int
}

type Session struct {
	ID        int64
	GoogleSub string
	TrainedOn time.Time
	CreatedAt time.Time
}

type Store interface {
	ListExercises(ctx context.Context) ([]Exercise, error)
	ListSessions(ctx context.Context, googleSub string) ([]Session, error)
	CreateSession(ctx context.Context, googleSub string, trainedOn time.Time) (*Session, error)
}

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}