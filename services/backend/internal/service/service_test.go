package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/edgorman/webapp-template/services/backend/internal/api"
	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

type fakeNoteRepository struct {
	notes          map[string]entity.Note
	nextID         int
	deleteOwnedErr error
}

func newFakeNoteRepository() *fakeNoteRepository {
	return &fakeNoteRepository{notes: make(map[string]entity.Note)}
}

func (r *fakeNoteRepository) seed(notes ...entity.Note) {
	for _, note := range notes {
		r.notes[note.ID] = note
	}
}

func (r *fakeNoteRepository) Get(_ context.Context, id string) (entity.Note, error) {
	note, ok := r.notes[id]
	if !ok {
		return entity.Note{}, repository.ErrNotFound
	}
	return note, nil
}

func (r *fakeNoteRepository) List(_ context.Context, uid string, params repository.ListParams) ([]entity.Note, bool, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = len(r.notes) + 1
	}

	visible := make([]entity.Note, 0, len(r.notes))
	for _, note := range r.notes {
		if !note.CanBeReadBy(uid) {
			continue
		}
		if !params.StartAfter.IsZero() && newestFirst(note, entity.Note{ID: params.StartAfterID, CreatedAt: params.StartAfter}) <= 0 {
			continue
		}
		visible = append(visible, note)
	}
	slices.SortFunc(visible, newestFirst)

	hasMore := len(visible) > limit
	if hasMore {
		visible = visible[:limit]
	}
	return visible, hasMore, nil
}

func (r *fakeNoteRepository) Create(_ context.Context, note entity.Note) (entity.Note, error) {
	if err := note.Validate(); err != nil {
		return entity.Note{}, err
	}
	r.nextID++
	note.ID = fmt.Sprintf("note%d", r.nextID)
	now := time.Now().UTC()
	note.CreatedAt = now
	note.UpdatedAt = now
	r.seed(note)
	return note, nil
}

func (r *fakeNoteRepository) Update(_ context.Context, note entity.Note) (entity.Note, error) {
	if err := note.Validate(); err != nil {
		return entity.Note{}, err
	}
	if _, ok := r.notes[note.ID]; !ok {
		return entity.Note{}, repository.ErrNotFound
	}
	note.UpdatedAt = time.Now().UTC()
	r.seed(note)
	return note, nil
}

func (r *fakeNoteRepository) Delete(_ context.Context, id string) error {
	if _, ok := r.notes[id]; !ok {
		return repository.ErrNotFound
	}
	delete(r.notes, id)
	return nil
}

func (r *fakeNoteRepository) DeleteOwned(_ context.Context, ownerID string) error {
	if err := r.deleteOwnedErr; err != nil {
		r.deleteOwnedErr = nil
		return err
	}
	for id, note := range r.notes {
		if note.OwnerID == ownerID {
			delete(r.notes, id)
		}
	}
	return nil
}

func newestFirst(a, b entity.Note) int {
	if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
		return c
	}
	return strings.Compare(b.ID, a.ID)
}

type fakeUserRepository struct {
	users     map[string]entity.User
	usernames map[string]string
	gets      int
	beforePut func(entity.User) error
	getErr    error
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{
		users:     make(map[string]entity.User),
		usernames: make(map[string]string),
	}
}

func (r *fakeUserRepository) seed(user entity.User) {
	r.users[user.ID] = user
	r.usernames[user.UsernameKey()] = user.ID
}

func (r *fakeUserRepository) Get(_ context.Context, id string) (entity.User, error) {
	r.gets++
	if r.getErr != nil {
		return entity.User{}, r.getErr
	}
	user, ok := r.users[id]
	if !ok {
		return entity.User{}, repository.ErrNotFound
	}
	return user, nil
}

func (r *fakeUserRepository) GetMany(_ context.Context, ids []string) (map[string]entity.User, error) {
	r.gets++
	if r.getErr != nil {
		return nil, r.getErr
	}
	users := make(map[string]entity.User)
	for _, id := range ids {
		if user, ok := r.users[id]; ok {
			users[id] = user
		}
	}
	return users, nil
}

func (r *fakeUserRepository) GetByUsername(_ context.Context, username string) (entity.User, error) {
	r.gets++
	id, ok := r.usernames[strings.ToLower(username)]
	if !ok {
		return entity.User{}, repository.ErrNotFound
	}
	user, ok := r.users[id]
	if !ok {
		return entity.User{}, repository.ErrNotFound
	}
	return user, nil
}

func (r *fakeUserRepository) Put(_ context.Context, user entity.User) (entity.User, error) {
	user, err := user.Normalized()
	if err != nil {
		return entity.User{}, err
	}
	if r.beforePut != nil {
		if err := r.beforePut(user); err != nil {
			return entity.User{}, err
		}
	}
	key := user.UsernameKey()
	if owner, claimed := r.usernames[key]; claimed && owner != user.ID {
		return entity.User{}, repository.ErrUsernameTaken
	}

	now := time.Now().UTC()
	if previous, ok := r.users[user.ID]; ok {
		user.CreatedAt = previous.CreatedAt
		delete(r.usernames, previous.UsernameKey())
	}
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	user.UpdatedAt = now

	r.users[user.ID] = user
	r.usernames[key] = user.ID
	return user, nil
}

func (r *fakeUserRepository) Delete(_ context.Context, id string) error {
	if user, ok := r.users[id]; ok {
		delete(r.usernames, user.UsernameKey())
	}
	delete(r.users, id)
	return nil
}

type fakeVerifier struct {
	uid string
	err error
}

func (f fakeVerifier) Verify(_ context.Context, _ string) (entity.Caller, error) {
	if f.err != nil {
		return entity.Caller{}, f.err
	}
	return entity.Caller{UID: f.uid, ExpiresAt: time.Now().Add(time.Hour)}, nil
}

func newTestService(notes repository.NoteRepository, users repository.UserRepository) *Service {
	if notes == nil {
		notes = newFakeNoteRepository()
	}
	if users == nil {
		users = newFakeUserRepository()
	}
	return New(
		Config{
			Environment: "test",
			Commit:      "abc123",
			Logger:      slog.New(slog.DiscardHandler),
		},
		repository.Repositories{Notes: notes}, users, fakeVerifier{uid: "caller"},
	)
}

func withUID(req *http.Request, uid string) *http.Request {
	return req.WithContext(context.WithValue(req.Context(), callerContextKey, entity.Caller{UID: uid}))
}

type wireError struct {
	Error string `json:"error"`
}

func decodeAPIError(t *testing.T, rec *httptest.ResponseRecorder) wireError {
	t.Helper()

	if ct := rec.Result().Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}
	var body wireError
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body.Error == "" {
		t.Error("error body has an empty message")
	}
	return body
}

func routed(s *Service) http.Handler {
	mux := http.NewServeMux()
	api.HandlerWithOptions(s, api.StdHTTPServerOptions{BaseRouter: mux, ErrorHandlerFunc: badRequest})
	return mux
}

func assertJSONBody(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()

	var got, expected any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body is not JSON: %v\n%s", err, rec.Body.String())
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatalf("bad expectation: %v", err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("body =\n%s\nwant\n%s", strings.TrimSpace(rec.Body.String()), want)
	}
}
