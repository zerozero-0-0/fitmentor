package handler

import (
	"context"
	"fmt"

	gen "github.com/zerozero-0-0/fitmentor/api/gen"
	"github.com/zerozero-0-0/fitmentor/api/internal/db"
)

type Handler struct {
	store db.Store
}

func NewHandler(store db.Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) HandleBearerAuth(ctx context.Context, _ gen.OperationName, t gen.BearerAuth) (context.Context, error) {
	if t.Token == "" {
		return ctx, fmt.Errorf("unauthorized")
	}
	return context.WithValue(ctx, "google_sub", t.Token), nil
}

func googleSubFromContext(ctx context.Context) (string, bool) {
	sub, ok := ctx.Value("google_sub").(string)
	return sub, ok
}