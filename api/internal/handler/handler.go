package handler

import (
	"context"
	"fmt"

	"google.golang.org/api/idtoken"

	gen "github.com/zerozero-0-0/fitmentor/api/gen"
	"github.com/zerozero-0-0/fitmentor/api/internal/db"
)

type contextKey string

const googleSubKey contextKey = "google_sub"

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

	if payload.Subject == "" {
		return ctx, fmt.Errorf("unauthorized")
	}

	return context.WithValue(ctx, googleSubKey, payload.Subject), nil
}

func googleSubFromContext(ctx context.Context) (string, bool) {
	sub, ok := ctx.Value(googleSubKey).(string)
	return sub, ok
}
