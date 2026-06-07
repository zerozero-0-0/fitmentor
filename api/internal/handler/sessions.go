package handler

import (
	"context"
	"fmt"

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
