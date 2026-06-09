package handler

import (
	"context"
	"fmt"
	"os"

	"google.golang.org/api/idtoken"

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

	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	payload, err := idtoken.Validate(ctx, t.Token, clientID)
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