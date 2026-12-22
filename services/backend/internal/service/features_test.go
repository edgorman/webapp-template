package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	fs "cloud.google.com/go/firestore"
	"github.com/cucumber/godog"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
	"github.com/edgorman/webapp-template/services/backend/internal/repository/devauth"
	"github.com/edgorman/webapp-template/services/backend/internal/repository/firestore"
)

// The scenarios run twice, because a rule the Firestore adapters enforce, such as a unique username,
// has its own copy in the fakes (docs/decisions/0008-behaviour-contract.md).

func TestFeatures(t *testing.T) {
	runFeatures(t, func() (repository.NoteRepository, repository.UserRepository) {
		return newFakeNoteRepository(), newFakeUserRepository()
	})
}

func TestEmulatorFeatures(t *testing.T) {
	if os.Getenv("FIRESTORE_EMULATOR_HOST") == "" {
		t.Skip("FIRESTORE_EMULATOR_HOST is unset; see AGENTS.md to run these")
	}
	runFeatures(t, func() (repository.NoteRepository, repository.UserRepository) {
		client, err := fs.NewClient(t.Context(), fmt.Sprintf("features-%d", time.Now().UnixNano()))
		if err != nil {
			t.Fatalf("firestore client: %v", err)
		}
		t.Cleanup(func() { client.Close() })
		return firestore.NewNoteRepository(client), firestore.NewUserRepository(client)
	})
}

func runFeatures(t *testing.T, stores func() (repository.NoteRepository, repository.UserRepository)) {
	// Run reports a feature file it can't find or parse only in its status, not to t.
	status :=
		godog.TestSuite{
			ScenarioInitializer: func(sc *godog.ScenarioContext) {
				notes, users := stores()
				defineSteps(sc, notes, users)
			},
			Options: &godog.Options{
				Format: "progress", Strict: true, TestingT: t,
				Paths: []string{"../../features"},
			},
		}.Run()
	if status != 0 {
		t.Fatalf("godog exited with status %d", status)
	}
}

func defineSteps(sc *godog.ScenarioContext, notes repository.NoteRepository, users repository.UserRepository) {
	// The whole handler, so that a scenario meets the sign-in checks too.
	handler := New(
		Config{Logger: slog.New(slog.DiscardHandler)},
		repository.Repositories{Notes: notes}, users, devauth.TokenVerifier{},
	).Handler()
	noteIDs := map[string]string{} // by title, which is what a scenario calls a note
	var rec *httptest.ResponseRecorder

	send := func(caller, method, path string, body []byte) error {
		if title, ok := strings.CutPrefix(path, "/notes/"); ok {
			id, ok := noteIDs[title]
			if !ok {
				return fmt.Errorf("no step creates the note %q", title)
			}
			path = "/notes/" + id
		}
		rec = httptest.NewRecorder()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if caller != "nobody" {
			req.AddCookie(&http.Cookie{Name: sessionCookie, Value: devauth.Token + ":" + caller})
		}
		handler.ServeHTTP(rec, req)
		return nil
	}

	sc.Step(`^(\w+) has a (public|private) note "([^"]*)"$`, func(ctx context.Context, owner, visibility, title string) error {
		note, err := notes.Create(ctx, entity.Note{OwnerID: owner, Title: title, Visibility: entity.Visibility(visibility)})
		noteIDs[title] = note.ID
		return err
	})
	sc.Step(`^(\w+) has the username "([^"]*)"$`, func(ctx context.Context, uid, name string) error {
		_, err := users.Put(ctx, entity.User{ID: uid, Username: name})
		return err
	})

	sc.Step(`^(\w+) sends (\w+) (\S+)$`, func(caller, method, path string) error { return send(caller, method, path, nil) })
	sc.Step(`^(\w+) sends (\w+) (\S+) with$`, func(caller, method, path string, fields *godog.Table) error {
		body := map[string]string{}
		for _, row := range fields.Rows {
			body[row.Cells[0].Value] = row.Cells[1].Value
		}
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		return send(caller, method, path, encoded)
	})

	sc.Step(`^the response is (\d+)$`, func(want int) error {
		if rec.Code != want {
			return fmt.Errorf("got %d %s, want %d", rec.Code, rec.Body, want)
		}
		return nil
	})
	sc.Step(`^the response is (\d+) "([^"]*)"$`, func(want int, message string) error {
		var body wireError
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			return err
		}
		if rec.Code != want || body.Error != message {
			return fmt.Errorf("got %d %q, want %d %q", rec.Code, body.Error, want, message)
		}
		return nil
	})
	sc.Step(`^the response doesn't mention "([^"]*)"$`, func(text string) error {
		if strings.Contains(rec.Body.String(), text) {
			return fmt.Errorf("got %s", rec.Body)
		}
		return nil
	})
	sc.Step(`^the notes are "([^"]*)"$`, func(want string) error {
		var page wireNotePage
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
			return err
		}
		titles := make([]string, len(page.Notes))
		for i, note := range page.Notes {
			titles[i] = note.Title
		}
		if got := strings.Join(titles, ", "); got != want {
			return fmt.Errorf("got %q, want %q", got, want)
		}
		return nil
	})
}
