package repository

import (
	"context"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
)

type TokenVerifier interface {
	Verify(ctx context.Context, idToken string) (entity.Caller, error)
}
