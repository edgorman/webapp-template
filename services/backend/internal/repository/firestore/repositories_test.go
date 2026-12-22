package firestore

import (
	"context"
	"reflect"
	"testing"

	fs "cloud.google.com/go/firestore"

	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

// Each resource is wired alone with a cancelled context, so DeleteOwned fails if it reaches the
// adapter and returns nil if it skips the resource.
func TestRepositories_DeleteOwnedReachesEveryResource(t *testing.T) {
	t.Setenv("FIRESTORE_EMULATOR_HOST", "127.0.0.1:1")
	client, err := fs.NewClient(t.Context(), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	wired := reflect.ValueOf(NewRepositories(client))
	for i := range wired.NumField() {
		name := wired.Type().Field(i).Name
		if wired.Field(i).IsZero() {
			t.Errorf("NewRepositories leaves %s unset", name)
			continue
		}
		var only repository.Repositories
		reflect.ValueOf(&only).Elem().Field(i).Set(wired.Field(i))
		if only.DeleteOwned(ctx, "ann") == nil {
			t.Errorf("Repositories.DeleteOwned skips %s, so deleting an account leaves its items behind", name)
		}
	}
}
