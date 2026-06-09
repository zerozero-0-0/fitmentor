package handler

import (
	"context"
	"fmt"

	gen "github.com/zerozero-0-0/fitmentor/api/gen"
)

func (h *Handler) DeleteSet(ctx context.Context, params gen.DeleteSetParams) error {
	googleSub, ok := googleSubFromContext(ctx)
	if !ok {
		return fmt.Errorf("unauthorized")
	}

	session, err := h.store.GetSession(ctx, params.ID, googleSub)
	if err != nil {
		return err
	}

	return h.store.DeleteSet(ctx, params.SetID, session.ID)
}

func (h *Handler) UpdateSet(ctx context.Context, req *gen.UpdateSetRequest, params gen.UpdateSetParams) (*gen.Set, error) {
	googleSub, ok := googleSubFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("unauthorized")
	}

	session, err := h.store.GetSession(ctx, params.ID, googleSub)
	if err != nil {
		return nil, err
	}

	var weightKg *float64
	if req.WeightKg.Set {
		weightKg = &req.WeightKg.Value
	}
	var reps *int
	if req.Reps.Set {
		reps = &req.Reps.Value
	}

	st, err := h.store.UpdateSet(ctx, params.SetID, session.ID, weightKg, reps)
	if err != nil {
		return nil, err
	}

	result := &gen.Set{
		ID:             st.ID,
		ExerciseID:     st.ExerciseID,
		LapNumber:      st.LapNumber,
		OrderInSession: st.OrderInSession,
	}
	// 有酸素は exercises.is_cardio=true の種目で weight_kg/reps が nil になる
	if st.WeightKg != nil {
		result.WeightKg = gen.NewOptFloat64(*st.WeightKg)
	}
	if st.Reps != nil {
		result.Reps = gen.NewOptInt(*st.Reps)
	}
	return result, nil
}

func (h *Handler) CreateSet(ctx context.Context, req *gen.CreateSetRequest, params gen.CreateSetParams) (*gen.Set, error) {
	googleSub, ok := googleSubFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("unauthorized")
	}

	// セッションが本人のものか確認
	session, err := h.store.GetSession(ctx, params.ID, googleSub)
	if err != nil {
		return nil, err
	}

	var weightKg *float64
	if req.WeightKg.Set {
		weightKg = &req.WeightKg.Value
	}
	var reps *int
	if req.Reps.Set {
		reps = &req.Reps.Value
	}

	st, err := h.store.CreateSet(ctx, session.ID, req.ExerciseID, weightKg, reps, req.LapNumber, req.OrderInSession)
	if err != nil {
		return nil, err
	}

	result := &gen.Set{
		ID:             st.ID,
		ExerciseID:     st.ExerciseID,
		LapNumber:      st.LapNumber,
		OrderInSession: st.OrderInSession,
	}
	// 有酸素は exercises.is_cardio=true の種目で weight_kg/reps が nil になる
	if st.WeightKg != nil {
		result.WeightKg = gen.NewOptFloat64(*st.WeightKg)
	}
	if st.Reps != nil {
		result.Reps = gen.NewOptInt(*st.Reps)
	}
	return result, nil
}
