package handler

import (
	"context"

	gen "github.com/zerozero-0-0/fitmentor/api/gen"
)

func (h *Handler) ListExercises(ctx context.Context) ([]gen.Exercise, error) {
	exercises, err := h.store.ListExercises(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]gen.Exercise, len(exercises))

	for i, e := range exercises {
		result[i] = gen.Exercise{
			ID:               e.ID,
			Name:             e.Name,
			MuscleGroup:      e.MuscleGroup,
			Equipment:        e.Equipment,
			IsCardio:         e.IsCardio,
			AvailableWeights: e.AvailableWeights,
		}
	}

	return result, nil
}
