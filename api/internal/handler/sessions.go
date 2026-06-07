package handler

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	gen "github.com/zerozero-0-0/fitmentor/api/gen"
)

func (h *Handler) ListSessions(ctx context.Context) ([]gen.Session, error) {
	googleSub, ok := googleSubFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("unauthorized")
	}

	sessions, err := h.store.ListSessions(ctx, googleSub)
	if err != nil {
		return nil, err
	}

	result := make([]gen.Session, len(sessions))
	for i, s := range sessions {
		result[i] = gen.Session{
			ID:        s.ID,
			TrainedOn: s.TrainedOn,
			CreatedAt: s.CreatedAt,
		}
	}
	return result, nil
}

func (h *Handler) DeleteSession(ctx context.Context, params gen.DeleteSessionParams) error {
	googleSub, ok := googleSubFromContext(ctx)
	if !ok {
		return fmt.Errorf("unauthorized")
	}
	return h.store.DeleteSession(ctx, params.ID, googleSub)
}

func (h *Handler) GetSession(ctx context.Context, params gen.GetSessionParams) (gen.GetSessionRes, error) {
	googleSub, ok := googleSubFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("unauthorized")
	}

	detail, err := h.store.GetSession(ctx, params.ID, googleSub)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &gen.Error{Message: "session not found"}, nil
		}
		return nil, err
	}

	sets := make([]gen.Set, len(detail.Sets))
	for i, s := range detail.Sets {
		sets[i] = gen.Set{
			ID:             s.ID,
			ExerciseID:     s.ExerciseID,
			LapNumber:      s.LapNumber,
			OrderInSession: s.OrderInSession,
		}
		// 有酸素は exercises.is_cardio=true の種目で weight_kg/reps が nil になる
		if s.WeightKg != nil {
			sets[i].WeightKg = gen.NewOptFloat64(*s.WeightKg)
		}
		if s.Reps != nil {
			sets[i].Reps = gen.NewOptInt(*s.Reps)
		}
	}

	return &gen.SessionDetail{
		ID:        detail.ID,
		TrainedOn: detail.TrainedOn,
		CreatedAt: detail.CreatedAt,
		Sets:      sets,
	}, nil
}

func (h *Handler) CreateSession(ctx context.Context, req *gen.CreateSessionRequest) (*gen.Session, error) {
	googleSub, ok := googleSubFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("unauthorized")
	}

	sess, err := h.store.CreateSession(ctx, googleSub, req.TrainedOn)
	if err != nil {
		return nil, err
	}

	return &gen.Session{
		ID:        sess.ID,
		TrainedOn: sess.TrainedOn,
		CreatedAt: sess.CreatedAt,
	}, nil
}
