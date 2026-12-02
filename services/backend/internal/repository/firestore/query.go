package firestore

import (
	"context"
	"regexp"

	fs "cloud.google.com/go/firestore"

	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

// documentIDPattern matches the ids NewDoc generates, so a malformed id never reaches Firestore.
var documentIDPattern = regexp.MustCompile(`^[A-Za-z0-9]{1,64}$`)

const maxListPageSize = 50

// pageQuery orders newest first and continues after (StartAfter, StartAfterID).
func pageQuery(query fs.Query, params repository.ListParams, limit int) fs.Query {
	// Without an explicit id ordering, Firestore breaks ties by id in createdAt's direction anyway.
	query = query.OrderBy("createdAt", fs.Desc)
	switch {
	case params.StartAfter.IsZero():
	case documentIDPattern.MatchString(params.StartAfterID):
		query = query.OrderBy(fs.DocumentID, fs.Desc).StartAfter(params.StartAfter, params.StartAfterID)
	default:
		query = query.StartAfter(params.StartAfter)
	}
	return query.Limit(limit + 1)
}

func deleteWhereOwner(ctx context.Context, client *fs.Client, collection *fs.CollectionRef, ownerID string) error {
	docs, err := collection.Where("ownerId", "==", ownerID).Select().Documents(ctx).GetAll()
	if err != nil {
		return err
	}
	refs := make([]*fs.DocumentRef, 0, len(docs))
	for _, doc := range docs {
		refs = append(refs, doc.Ref)
	}
	return deleteAll(ctx, client, refs)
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
