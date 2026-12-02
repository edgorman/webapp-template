package repository

import (
	"context"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
)

type UserRepository interface {
	Get(ctx context.Context, id string) (entity.User, error)
	GetMany(ctx context.Context, ids []string) (map[string]entity.User, error)
	GetByUsername(ctx context.Context, username string) (entity.User, error)
	Put(ctx context.Context, user entity.User) (entity.User, error)
	Delete(ctx context.Context, id string) error
}
