package repository

import (
	"context"
	"time"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
)

type ListParams struct {
	Limit        int
	StartAfter   time.Time
	StartAfterID string
}

type NoteRepository interface {
	Get(ctx context.Context, id string) (entity.Note, error)
	List(ctx context.Context, uid string, params ListParams) (notes []entity.Note, hasMore bool, err error)
	Create(ctx context.Context, note entity.Note) (entity.Note, error)
	Update(ctx context.Context, note entity.Note) (entity.Note, error)
	Delete(ctx context.Context, id string) error
	DeleteOwned(ctx context.Context, ownerID string) error
}
