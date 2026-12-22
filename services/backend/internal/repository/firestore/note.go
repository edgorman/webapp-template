package firestore

import (
	"context"
	"time"

	fs "cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

type noteDocument struct {
	OwnerID    string    `firestore:"ownerId"`
	Title      string    `firestore:"title"`
	Body       string    `firestore:"body"`
	Visibility string    `firestore:"visibility"`
	CreatedAt  time.Time `firestore:"createdAt"`
	UpdatedAt  time.Time `firestore:"updatedAt"`
}

func noteToDocument(x entity.Note) noteDocument {
	return noteDocument{
		OwnerID:    x.OwnerID,
		Title:      x.Title,
		Body:       x.Body,
		Visibility: string(x.Visibility),
		CreatedAt:  x.CreatedAt,
		UpdatedAt:  x.UpdatedAt,
	}
}

func (d noteDocument) toEntity(id string) entity.Note {
	return entity.Note{
		ID:         id,
		OwnerID:    d.OwnerID,
		Title:      d.Title,
		Body:       d.Body,
		Visibility: entity.Visibility(d.Visibility),
		CreatedAt:  d.CreatedAt,
		UpdatedAt:  d.UpdatedAt,
	}
}

func documentToNote(doc *fs.DocumentSnapshot) (entity.Note, error) {
	var d noteDocument
	if err := doc.DataTo(&d); err != nil {
		return entity.Note{}, err
	}
	return d.toEntity(doc.Ref.ID), nil
}

var _ repository.NoteRepository = (*NoteRepository)(nil)

type NoteRepository struct {
	client     *fs.Client
	collection *fs.CollectionRef
}

func NewNoteRepository(client *fs.Client) *NoteRepository {
	return &NoteRepository{client: client, collection: client.Collection("notes")}
}

func (r *NoteRepository) Get(ctx context.Context, id string) (entity.Note, error) {
	if !documentIDPattern.MatchString(id) {
		return entity.Note{}, repository.ErrNotFound
	}
	doc, err := r.collection.Doc(id).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return entity.Note{}, repository.ErrNotFound
	}
	if err != nil {
		return entity.Note{}, err
	}
	return documentToNote(doc)
}

func (r *NoteRepository) List(ctx context.Context, uid string, params repository.ListParams) ([]entity.Note, bool, error) {
	limit := params.Limit
	if limit <= 0 || limit > maxListPageSize {
		limit = maxListPageSize
	}
	public := fs.PropertyFilter{Path: "visibility", Operator: "==", Value: string(entity.VisibilityPublic)}
	query := r.collection.WhereEntity(public)
	if uid != "" {
		query = r.collection.WhereEntity(fs.OrFilter{Filters: []fs.EntityFilter{
			public,
			fs.PropertyFilter{Path: "ownerId", Operator: "==", Value: uid},
		}})
	}
	query = pageQuery(query, params, limit)

	docs, err := query.Documents(ctx).GetAll()
	if err != nil {
		return nil, false, err
	}
	hasMore := len(docs) > limit
	if hasMore {
		docs = docs[:limit]
	}
	page := make([]entity.Note, 0, len(docs))
	for _, doc := range docs {
		x, err := documentToNote(doc)
		if err != nil {
			return nil, false, err
		}
		if x.CanBeReadBy(uid) {
			page = append(page, x)
		}
	}
	return page, hasMore, nil
}

func (r *NoteRepository) Create(ctx context.Context, x entity.Note) (entity.Note, error) {
	if err := x.Validate(); err != nil {
		return entity.Note{}, err
	}
	now := time.Now().UTC()
	x.CreatedAt = now
	x.UpdatedAt = now

	doc := r.collection.NewDoc()
	if _, err := doc.Create(ctx, noteToDocument(x)); err != nil {
		return entity.Note{}, err
	}
	x.ID = doc.ID
	return x, nil
}

func (r *NoteRepository) Update(ctx context.Context, x entity.Note) (entity.Note, error) {
	if err := x.Validate(); err != nil {
		return entity.Note{}, err
	}
	if !documentIDPattern.MatchString(x.ID) {
		return entity.Note{}, repository.ErrNotFound
	}

	x.UpdatedAt = time.Now().UTC()
	d := noteToDocument(x)
	_, err := r.collection.Doc(x.ID).Update(ctx, []fs.Update{
		{Path: "title", Value: d.Title},
		{Path: "body", Value: d.Body},
		{Path: "visibility", Value: d.Visibility},
		{Path: "updatedAt", Value: d.UpdatedAt},
	})
	if status.Code(err) == codes.NotFound {
		return entity.Note{}, repository.ErrNotFound
	}
	if err != nil {
		return entity.Note{}, err
	}
	return x, nil
}

func (r *NoteRepository) Delete(ctx context.Context, id string) error {
	if !documentIDPattern.MatchString(id) {
		return repository.ErrNotFound
	}
	_, err := r.collection.Doc(id).Delete(ctx, fs.Exists)
	if status.Code(err) == codes.NotFound {
		return repository.ErrNotFound
	}
	return err
}

func (r *NoteRepository) DeleteOwned(ctx context.Context, ownerID string) error {
	return deleteWhereOwner(ctx, r.client, r.collection, ownerID)
}
