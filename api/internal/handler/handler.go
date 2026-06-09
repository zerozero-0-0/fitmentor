package handler

import (
	"context"
	"fmt"

	"google.golang.org/api/idtoken"

	gen "github.com/zerozero-0-0/fitmentor/api/gen"
	"github.com/zerozero-0-0/fitmentor/api/internal/db"
)

type Handler struct {
	store          db.Store
	googleClientID string
}

func NewHandler(store db.Store, googleClientID string) *Handler {
	return &Handler{store: store, googleClientID: googleClientID}
}

func (h *Handler) HandleBearerAuth(ctx context.Context, _ gen.OperationName, t gen.BearerAuth) (context.Context, error) {
	if t.Token == "" {
		return ctx, fmt.Errorf("unauthorized")
	}

	payload, err := idtoken.Validate(ctx, t.Token, h.googleClientID)
	if err != nil {
		return ctx, fmt.Errorf("unauthorized")
	}

	sub, ok := payload.Claims["sub"].(string)
	if !ok || sub == "" {
		return ctx, fmt.Errorf("unauthorized")
	}

	return context.WithValue(ctx, "google_sub", sub), nil
}

func googleSubFromContext(ctx context.Context) (string, bool) {
	sub, ok := ctx.Value("google_sub").(string)
	return sub, ok
}