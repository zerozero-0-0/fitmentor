package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Exercise struct {
	ID int64
	Name string
	MuscleGroup string
	Equipment string
	IsCardio bool
	AvailableWeight []float64
}

type Store interface {
	ListExercises(ctx context.Context) ([]Exercise, error)
}

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}