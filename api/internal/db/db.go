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

type SessionDetail struct {
	Session
	Sets []Set
}

type Set struct {
	ID             int64
	SessionID      int64
	ExerciseID     int64
	WeightKg       *float64
	Reps           *int
	LapNumber      int
	OrderInSession int
}

type Store interface {
	ListExercises(ctx context.Context) ([]Exercise, error)
	ListSessions(ctx context.Context, googleSub string) ([]Session, error)
	CreateSession(ctx context.Context, googleSub string, trainedOn time.Time) (*Session, error)
	GetSession(ctx context.Context, id int64, googleSub string) (*SessionDetail, error)
	DeleteSession(ctx context.Context, id int64, googleSub string) error
	CreateSet(ctx context.Context, sessionID int64, exerciseID int64, weightKg *float64, reps *int, lapNumber int, orderInSession int) (*Set, error)
	UpdateSet(ctx context.Context, setID int64, sessionID int64, weightKg *float64, reps *int) (*Set, error)
	DeleteSet(ctx context.Context, setID int64, sessionID int64) error
}

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}
