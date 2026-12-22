package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/edgorman/webapp-template/services/backend/internal/api"
	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

func selfHTTPRequest(method, uid string, body []byte) *http.Request {
	var req *http.Request
	if body == nil {
		req = httptest.NewRequest(method, "/users/me", nil)
	} else {
		req = httptest.NewRequest(method, "/users/me", bytes.NewReader(body))
	}
	return withUID(req, uid)
}

func usernameHTTPRequest(username string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/users/"+username, nil)
	req.SetPathValue("username", username)
	return req
}

func ptr(s string) *string { return &s }

type wireUser struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Bio       string `json:"bio"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type wireCurrentUser struct {
	wireUser
}

func userRequestBody(t *testing.T, body *api.UpdateCurrentUserRequest) []byte {
	t.Helper()

	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	return encoded
}

func TestPutUser_CreatesOwnProfile(t *testing.T) {
	repo := newFakeUserRepository()
	s := newTestService(nil, repo)

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{Bio: ptr("hello")})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusCreated)
	}
	stored := repo.users["caller"]
	if stored.Bio != "hello" {
		t.Errorf("Bio = %q, want %q", stored.Bio, "hello")
	}
	if stored.CreatedAt.IsZero() || stored.UpdatedAt.IsZero() {
		t.Error("timestamps must be stamped by the server")
	}
}

func TestPutUser_UpdatePreservesCreatedAt(t *testing.T) {
	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "sly-dancing-monkey", CreatedAt: created})
	s := newTestService(nil, repo)

	body := []byte(`{"bio":"Edward","createdAt":"1999-01-01T00:00:00Z"}`)
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d (existing profile)", rec.Result().StatusCode, http.StatusOK)
	}
	stored := repo.users["caller"]
	if !stored.CreatedAt.Equal(created) {
		t.Errorf("CreatedAt = %v, want %v (must be carried over, not taken from the body)", stored.CreatedAt, created)
	}
	if stored.Bio != "Edward" {
		t.Errorf("Bio = %q, want %q", stored.Bio, "Edward")
	}
}

func TestPutUser_AlwaysWritesTheCallersOwnProfile(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "someone-else", Username: "bold-leaping-lynx"})
	s := newTestService(nil, repo)

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{Bio: ptr("impostor")})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusCreated)
	}
	if got := repo.users["caller"].Bio; got != "impostor" {
		t.Errorf("caller's Bio = %q, want the write to have landed on the caller", got)
	}
	if got := repo.users["someone-else"].Bio; got != "" {
		t.Errorf("someone-else's Bio = %q, want it untouched", got)
	}
}

func TestPutUser_OmittedBioKeepsIt(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "calm-smiling-kestrel", Bio: "hello"})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", userRequestBody(t, &api.UpdateCurrentUserRequest{Username: ptr("brave-dancing-otter")})))
	assertStatus(t, rec, http.StatusOK)
	if got := repo.users["caller"]; got.Username != "brave-dancing-otter" || got.Bio != "hello" {
		t.Errorf("stored = %+v, want the new username and the bio kept", got)
	}

	rec = httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", []byte(`{"bio":""}`)))
	assertStatus(t, rec, http.StatusOK)
	if got := repo.users["caller"].Bio; got != "" {
		t.Errorf("Bio = %q, want an explicit empty string to clear it", got)
	}
}

func TestPutUser_RejectsOverlongBio(t *testing.T) {
	s := newTestService(nil, nil)

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{Bio: ptr(strings.Repeat("a", entity.MaxBioLength+1))})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusBadRequest)
	}
	if got := decodeAPIError(t, rec).Error; !strings.Contains(got, "bio") {
		t.Errorf("error = %q, want it to name the bio field", got)
	}
}

func TestPutUser_MalformedBodySkipsTheLookup(t *testing.T) {
	repo := newFakeUserRepository()
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", []byte("not json")))

	if rec.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusBadRequest)
	}
	if repo.gets != 0 {
		t.Errorf("repository Get calls = %d, want 0 for a malformed body", repo.gets)
	}
}

func TestDeleteUser_Owner(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "sly-dancing-monkey"})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	s.DeleteUser(rec, selfHTTPRequest(http.MethodDelete, "caller", nil))

	if rec.Result().StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusNoContent)
	}
	if _, ok := repo.users["caller"]; ok {
		t.Error("profile still present after delete")
	}
}

func TestDeleteUser_AlwaysDeletesTheCallersOwnProfile(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "someone-else", Username: "bold-leaping-lynx"})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	s.DeleteUser(rec, selfHTTPRequest(http.MethodDelete, "caller", nil))

	if rec.Result().StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusNotFound)
	}
	if _, ok := repo.users["someone-else"]; !ok {
		t.Error("another caller's profile was deleted")
	}
}

func TestDeleteUser_NotFound(t *testing.T) {
	s := newTestService(nil, nil)

	rec := httptest.NewRecorder()
	s.DeleteUser(rec, selfHTTPRequest(http.MethodDelete, "caller", nil))

	if rec.Result().StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusNotFound)
	}
	decodeAPIError(t, rec)
}

func TestPutUser_AssignsAGeneratedUsername(t *testing.T) {
	repo := newFakeUserRepository()
	s := newTestService(nil, repo)

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusCreated)
	}

	stored := repo.users["caller"]
	if strings.Count(stored.Username, "-") != 2 {
		t.Errorf("Username = %q, want a generated three-word name", stored.Username)
	}
	var candidate entity.User
	if err := candidate.SetUsername(stored.Username); err != nil {
		t.Errorf("stored username %q is not valid: %v", stored.Username, err)
	}

	if repo.usernames[stored.UsernameKey()] != "caller" {
		t.Error("generated username was not reserved for the profile")
	}

	var got wireUser
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Username != stored.Username {
		t.Errorf("response Username = %q, want the stored %q", got.Username, stored.Username)
	}
}

func TestPutUser_RetriesWhenAGeneratedUsernameCollides(t *testing.T) {
	repo := newFakeUserRepository()
	s := newTestService(nil, repo)

	rejected := 0
	repo.beforePut = func(entity.User) error {
		if rejected < 2 {
			rejected++
			return repository.ErrUsernameTaken
		}
		return nil
	}

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d after retrying past collisions", rec.Result().StatusCode, http.StatusCreated)
	}
	if rejected != 2 {
		t.Errorf("rejected draws = %d, want both to have been retried", rejected)
	}
	if _, ok := repo.users["caller"]; !ok {
		t.Error("profile was not written after the retries succeeded")
	}
}

func TestPutUser_GivesUpAfterRepeatedCollisions(t *testing.T) {
	repo := newFakeUserRepository()
	repo.beforePut = func(entity.User) error { return repository.ErrUsernameTaken }
	s := newTestService(nil, repo)

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusInternalServerError)
	}
	decodeAPIError(t, rec)
	if _, ok := repo.users["caller"]; ok {
		t.Error("profile was written despite every draw colliding")
	}
}

func TestPutUser_OmittedUsernameIsUnchanged(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "sly-dancing-monkey"})
	s := newTestService(nil, repo)

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{Bio: ptr("new bio")})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusOK)
	}
	if got := repo.users["caller"].Username; got != "sly-dancing-monkey" {
		t.Errorf("Username = %q, want it left alone", got)
	}
}

func TestPutUser_RenameReleasesTheOldUsername(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "sly-dancing-monkey"})
	s := newTestService(nil, repo)

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{Username: ptr("bold-leaping-lynx")})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusOK)
	}
	if got := repo.users["caller"].Username; got != "bold-leaping-lynx" {
		t.Errorf("Username = %q, want %q", got, "bold-leaping-lynx")
	}
	if _, ok := repo.usernames["sly-dancing-monkey"]; ok {
		t.Error("the old username is still reserved, so nobody else could ever claim it")
	}
	if repo.usernames["bold-leaping-lynx"] != "caller" {
		t.Error("the new username was not reserved")
	}
}

func TestPutUser_RejectsAUsernameHeldByAnotherUser(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "someone", Username: "sly-dancing-monkey"})
	s := newTestService(nil, repo)

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{Username: ptr("Sly-Dancing-Monkey")})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusConflict)
	}
	decodeAPIError(t, rec)
	if _, ok := repo.users["caller"]; ok {
		t.Error("profile was written despite the username being taken")
	}
}

func TestPutUser_RejectsAMalformedUsername(t *testing.T) {
	s := newTestService(nil, nil)

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{Username: ptr("sly dancing monkey")})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusBadRequest)
	}
	if got := decodeAPIError(t, rec).Error; !strings.Contains(got, "username") {
		t.Errorf("error = %q, want it to name the username field", got)
	}
}

func TestGetUser(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "someone", Username: "sly-dancing-monkey"})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	routed(s).ServeHTTP(rec, usernameHTTPRequest("sly-dancing-monkey"))

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusOK)
	}
	var got wireUser
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != "" {
		t.Errorf("ID = %q, want the uid withheld from a public profile", got.ID)
	}
}

func TestGetUser_IgnoresCase(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "someone", Username: "Sly-Dancing-Monkey"})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	routed(s).ServeHTTP(rec, usernameHTTPRequest("sly-DANCING-monkey"))

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusOK)
	}
}

func TestGetUser_NotFound(t *testing.T) {
	s := newTestService(nil, nil)

	rec := httptest.NewRecorder()
	routed(s).ServeHTTP(rec, usernameHTTPRequest("sly-dancing-monkey"))

	if rec.Result().StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusNotFound)
	}
	decodeAPIError(t, rec)
}

func TestGetUser_RejectsAMalformedName(t *testing.T) {
	repo := newFakeUserRepository()
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	routed(s).ServeHTTP(rec, usernameHTTPRequest("no"))

	if rec.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusBadRequest)
	}
	if got := decodeAPIError(t, rec).Error; !strings.Contains(got, "username") {
		t.Errorf("error = %q, want it to name the username field", got)
	}
	if repo.gets != 0 {
		t.Errorf("repository lookups = %d, want 0 for a name that cannot exist", repo.gets)
	}
}

func TestDeleteUser_ReleasesTheUsername(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "sly-dancing-monkey"})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	s.DeleteUser(rec, selfHTTPRequest(http.MethodDelete, "caller", nil))

	if rec.Result().StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusNoContent)
	}
	if _, ok := repo.usernames["sly-dancing-monkey"]; ok {
		t.Error("username is still reserved after the profile was deleted")
	}
}

func TestHandler_RoutesMeAheadOfTheUsernameWildcard(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "sly-dancing-monkey"})
	repo.seed(entity.User{ID: "someone", Username: "me"})
	handler := newTestService(nil, repo).Handler()

	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	req.Header.Set(authorizationHeader, bearerPrefix+"token")
	req.Header.Set(authorizationProviderHeader, string(providerGoogle))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusOK)
	}
	var got wireUser
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != "caller" {
		t.Errorf("ID = %q, want the caller's own profile, not the one named \"me\"", got.ID)
	}
}

func TestHandler_RoutesUsernameLookups(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "someone", Username: "sly-dancing-monkey"})
	handler := newTestService(nil, repo).Handler()

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users/sly-dancing-monkey", nil))

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusOK)
	}
	var got wireUser
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != "" {
		t.Errorf("ID = %q, want the uid withheld from a public profile", got.ID)
	}
}

func TestHandler_RejectsLookupByID(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "123456789", Username: "sly-dancing-monkey"})
	handler := newTestService(nil, repo).Handler()

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users/123456789", nil))

	if rec.Result().StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusNotFound)
	}
}

func TestGetCurrentUser(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "sly-dancing-monkey"})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	s.GetCurrentUser(rec, selfHTTPRequest(http.MethodGet, "caller", nil))

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusOK)
	}
	var got wireUser
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Username != "sly-dancing-monkey" {
		t.Errorf("Username = %q, want %q", got.Username, "sly-dancing-monkey")
	}
}

func TestGetCurrentUser_NotFound(t *testing.T) {
	s := newTestService(nil, nil)

	rec := httptest.NewRecorder()
	s.GetCurrentUser(rec, selfHTTPRequest(http.MethodGet, "caller", nil))

	if rec.Result().StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusNotFound)
	}
	decodeAPIError(t, rec)
}

func TestPutUser_RejectsAReservedUsername(t *testing.T) {
	s := newTestService(nil, nil)

	body := userRequestBody(t, &api.UpdateCurrentUserRequest{Username: ptr("me")})
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusBadRequest)
	}
	if got := decodeAPIError(t, rec).Error; !strings.Contains(got, "username") {
		t.Errorf("error = %q, want it to name the username field", got)
	}
}

func TestPutUser_RejectsAnExplicitlyEmptyUsername(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "sly-dancing-monkey"})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", []byte(`{"username":"","bio":"hi"}`)))

	if rec.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusBadRequest)
	}
	if got := decodeAPIError(t, rec).Error; !strings.Contains(got, "username") {
		t.Errorf("error = %q, want it to name the username field", got)
	}
	if got := repo.users["caller"].Bio; got != "" {
		t.Errorf("Bio = %q, want the rejected request not to have been written", got)
	}
}

func TestPutUser_OmittedUsernameKeepsTheStoredName(t *testing.T) {
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "sly-dancing-monkey"})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", []byte(`{"bio":"hi"}`)))

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusOK)
	}
	if got := repo.users["caller"].Username; got != "sly-dancing-monkey" {
		t.Errorf("Username = %q, want it unchanged", got)
	}
}

func TestGetUser_WireBody(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "someone", Username: "sly-dancing-monkey", Bio: "hi", CreatedAt: at, UpdatedAt: at})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	routed(s).ServeHTTP(rec, usernameHTTPRequest("sly-dancing-monkey"))

	want := `{"username":"sly-dancing-monkey","bio":"hi","createdAt":"2026-01-02T03:04:05Z","updatedAt":"2026-01-02T03:04:05Z"}`
	assertJSONBody(t, rec, want)
}

func TestGetCurrentUser_WireBody(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	repo := newFakeUserRepository()
	repo.seed(entity.User{ID: "caller", Username: "calm-smiling-kestrel", CreatedAt: at, UpdatedAt: at})
	s := newTestService(nil, repo)

	rec := httptest.NewRecorder()
	s.GetCurrentUser(rec, selfHTTPRequest(http.MethodGet, "caller", nil))

	want := `{"id":"caller","username":"calm-smiling-kestrel","bio":"","createdAt":"2026-01-02T03:04:05Z","updatedAt":"2026-01-02T03:04:05Z"}`
	assertJSONBody(t, rec, want)
}

type eraseFixture struct {
	s     *Service
	notes *fakeNoteRepository
	users *fakeUserRepository
}

func newEraseFixture() eraseFixture {
	f := eraseFixture{notes: newFakeNoteRepository(), users: newFakeUserRepository()}
	f.users.seed(entity.User{ID: "caller", Username: "sly-dancing-monkey"})
	f.users.seed(entity.User{ID: "other", Username: "bold-leaping-lynx"})
	f.notes.seed(
		entity.Note{ID: "mine", OwnerID: "caller", Visibility: entity.VisibilityPublic},
		entity.Note{ID: "minePrivate", OwnerID: "caller", Visibility: entity.VisibilityPrivate},
		entity.Note{ID: "theirs", OwnerID: "other", Visibility: entity.VisibilityPublic},
	)
	f.s = newTestService(f.notes, f.users)
	return f
}

func (f eraseFixture) deleteAccount(t *testing.T, want int) {
	t.Helper()
	rec := httptest.NewRecorder()
	f.s.DeleteUser(rec, selfHTTPRequest(http.MethodDelete, "caller", nil))
	if rec.Result().StatusCode != want {
		t.Fatalf("DELETE /users/me status = %d, want %d", rec.Result().StatusCode, want)
	}
}

func (f eraseFixture) assertErased(t *testing.T) {
	t.Helper()

	if _, ok := f.users.users["caller"]; ok {
		t.Error("profile still stored")
	}
	for _, id := range []string{"mine", "minePrivate"} {
		if _, ok := f.notes.notes[id]; ok {
			t.Errorf("note %q still stored", id)
		}
	}
	if _, ok := f.users.users["other"]; !ok {
		t.Error("another account's profile was erased too")
	}
	if _, ok := f.notes.notes["theirs"]; !ok {
		t.Error("another account's note was erased too")
	}
}

func TestDeleteUser_ErasesEverythingTheAccountCreated(t *testing.T) {
	f := newEraseFixture()
	f.deleteAccount(t, http.StatusNoContent)
	f.assertErased(t)
}

func TestDeleteUser_RetryFinishesAPartialErasure(t *testing.T) {
	f := newEraseFixture()
	f.notes.deleteOwnedErr = errors.New("firestore unavailable")

	f.deleteAccount(t, http.StatusInternalServerError)
	if _, ok := f.users.users["caller"]; !ok {
		t.Fatal("profile deleted although its content was not")
	}

	f.deleteAccount(t, http.StatusNoContent)
	f.assertErased(t)
}

func TestInternalError_LogsTheCauseAndHidesIt(t *testing.T) {
	var logs bytes.Buffer
	notes := newFakeNoteRepository()
	notes.deleteOwnedErr = errors.New("firestore unavailable")
	users := newFakeUserRepository()
	users.seed(entity.User{ID: "caller", Username: "otter"})
	s := New(Config{Logger: slog.New(slog.NewTextHandler(&logs, nil))}, repository.Repositories{Notes: notes}, users, fakeVerifier{})

	rec := httptest.NewRecorder()
	routed(s).ServeHTTP(rec, selfHTTPRequest(http.MethodDelete, "caller", nil))

	if got := decodeAPIError(t, rec).Error; rec.Code != http.StatusInternalServerError || got != "internal error" {
		t.Errorf("got %d %q, want 500 with no cause", rec.Code, got)
	}
	if got := logs.String(); !strings.Contains(got, "firestore unavailable") || !strings.Contains(got, `route="DELETE /users/me"`) {
		t.Errorf("logs = %q, want the route and the cause", got)
	}
}

func TestPutUser_RejectsOversizedBody(t *testing.T) {
	s := newTestService(nil, newFakeUserRepository())

	body := []byte(`{"bio":"` + strings.Repeat("a", maxRequestBody) + `"}`)
	rec := httptest.NewRecorder()
	s.PutUser(rec, selfHTTPRequest(http.MethodPut, "caller", body))

	if rec.Result().StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", rec.Result().StatusCode, http.StatusRequestEntityTooLarge)
	}
}
