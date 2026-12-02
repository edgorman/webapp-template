package firestore

import (
	"context"
	"regexp"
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

func noteToDocument(note entity.Note) noteDocument {
	return noteDocument{
		OwnerID:    note.OwnerID,
		Title:      note.Title,
		Body:       note.Body,
		Visibility: string(note.Visibility),
		CreatedAt:  note.CreatedAt,
		UpdatedAt:  note.UpdatedAt,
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
	var stored noteDocument
	if err := doc.DataTo(&stored); err != nil {
		return entity.Note{}, err
	}
	return stored.toEntity(doc.Ref.ID), nil
}

var noteIDPattern = regexp.MustCompile(`^[A-Za-z0-9]{1,64}$`)

var _ repository.NoteRepository = (*NoteRepository)(nil)

type NoteRepository struct {
	client *fs.Client
	notes  *fs.CollectionRef
}

func NewNoteRepository(client *fs.Client) *NoteRepository {
	return &NoteRepository{client: client, notes: client.Collection("notes")}
}

func (r *NoteRepository) Get(ctx context.Context, id string) (entity.Note, error) {
	if !noteIDPattern.MatchString(id) {
		return entity.Note{}, repository.ErrNotFound
	}

	doc, err := r.notes.Doc(id).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return entity.Note{}, repository.ErrNotFound
	}
	if err != nil {
		return entity.Note{}, err
	}
	return documentToNote(doc)
}

const maxNoteListPageSize = 50

func (r *NoteRepository) List(ctx context.Context, uid string, params repository.ListParams) ([]entity.Note, bool, error) {
	limit := params.Limit
	if limit <= 0 || limit > maxNoteListPageSize {
		limit = maxNoteListPageSize
	}

	public := fs.PropertyFilter{Path: "visibility", Operator: "==", Value: string(entity.VisibilityPublic)}
	// Each branch needs its composite index in infrastructure/env/firestore.tf.
	query := r.notes.WhereEntity(public)
	if uid != "" {
		query = r.notes.WhereEntity(fs.OrFilter{Filters: []fs.EntityFilter{
			public,
			fs.PropertyFilter{Path: "ownerId", Operator: "==", Value: uid},
		}})
	}
	// Without an explicit id ordering, Firestore breaks ties by id in createdAt's direction anyway.
	query = query.OrderBy("createdAt", fs.Desc)
	switch {
	case params.StartAfter.IsZero():
	case noteIDPattern.MatchString(params.StartAfterID):
		query = query.OrderBy(fs.DocumentID, fs.Desc).StartAfter(params.StartAfter, params.StartAfterID)
	default:
		query = query.StartAfter(params.StartAfter)
	}
	query = query.Limit(limit + 1)

	docs, err := query.Documents(ctx).GetAll()
	if err != nil {
		return nil, false, err
	}

	hasMore := len(docs) > limit
	if hasMore {
		docs = docs[:limit]
	}
	notes := make([]entity.Note, 0, len(docs))
	for _, doc := range docs {
		note, err := documentToNote(doc)
		if err != nil {
			return nil, false, err
		}
		if note.CanBeReadBy(uid) {
			notes = append(notes, note)
		}
	}
	return notes, hasMore, nil
}

func (r *NoteRepository) Create(ctx context.Context, note entity.Note) (entity.Note, error) {
	if err := note.Validate(); err != nil {
		return entity.Note{}, err
	}

	now := time.Now().UTC()
	note.CreatedAt = now
	note.UpdatedAt = now

	doc := r.notes.NewDoc()
	if _, err := doc.Create(ctx, noteToDocument(note)); err != nil {
		return entity.Note{}, err
	}
	note.ID = doc.ID
	return note, nil
}

func (r *NoteRepository) Update(ctx context.Context, note entity.Note) (entity.Note, error) {
	if err := note.Validate(); err != nil {
		return entity.Note{}, err
	}
	if !noteIDPattern.MatchString(note.ID) {
		return entity.Note{}, repository.ErrNotFound
	}

	note.UpdatedAt = time.Now().UTC()
	doc := noteToDocument(note)
	_, err := r.notes.Doc(note.ID).Update(ctx, []fs.Update{
		{Path: "title", Value: doc.Title},
		{Path: "body", Value: doc.Body},
		{Path: "visibility", Value: doc.Visibility},
		{Path: "updatedAt", Value: doc.UpdatedAt},
	})
	if status.Code(err) == codes.NotFound {
		return entity.Note{}, repository.ErrNotFound
	}
	if err != nil {
		return entity.Note{}, err
	}
	return note, nil
}

func (r *NoteRepository) Delete(ctx context.Context, id string) error {
	if !noteIDPattern.MatchString(id) {
		return repository.ErrNotFound
	}

	_, err := r.notes.Doc(id).Delete(ctx, fs.Exists)
	if status.Code(err) == codes.NotFound {
		return repository.ErrNotFound
	}
	return err
}

func (r *NoteRepository) DeleteOwned(ctx context.Context, ownerID string) error {
	docs, err := r.notes.Where("ownerId", "==", ownerID).Select().Documents(ctx).GetAll()
	if err != nil {
		return err
	}
	refs := make([]*fs.DocumentRef, 0, len(docs))
	for _, doc := range docs {
		refs = append(refs, doc.Ref)
	}
	return deleteAll(ctx, r.client, refs)
}

func deleteAll(ctx context.Context, client *fs.Client, refs []*fs.DocumentRef) error {
	if len(refs) == 0 {
		return nil
	}
	batch := client.BulkWriter(ctx)
	jobs := make([]*fs.BulkWriterJob, 0, len(refs))
	for _, ref := range refs {
		job, err := batch.Delete(ref)
		if err != nil {
			batch.End()
			return err
		}
		jobs = append(jobs, job)
	}
	batch.End()

	for _, job := range jobs {
		if _, err := job.Results(); err != nil {
			return err
		}
	}
	return nil
}
