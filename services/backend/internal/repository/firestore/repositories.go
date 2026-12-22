package firestore

import (
	fs "cloud.google.com/go/firestore"

	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

// NewRepositories gives every resource its Firestore adapter.
func NewRepositories(client *fs.Client) repository.Repositories {
	return repository.Repositories{
		Notes: NewNoteRepository(client),
	}
}
