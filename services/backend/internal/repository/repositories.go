package repository

import "context"

// Repositories holds one repository for each resource.
type Repositories struct {
	Notes NoteRepository
}

// DeleteOwned erases everything an account owns, resource by resource.
func (r Repositories) DeleteOwned(ctx context.Context, ownerID string) error {
	if r.Notes != nil {
		if err := r.Notes.DeleteOwned(ctx, ownerID); err != nil {
			return err
		}
	}
	return nil
}
