package repository

import (
	"context"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
)

type NoteRepository interface {
	Get(ctx context.Context, id string) (entity.Note, error)
	List(ctx context.Context, uid string, params ListParams) (page []entity.Note, hasMore bool, err error)
	Create(ctx context.Context, x entity.Note) (entity.Note, error)
	Update(ctx context.Context, x entity.Note) (entity.Note, error)
	Delete(ctx context.Context, id string) error
	DeleteOwned(ctx context.Context, ownerID string) error
}
