package devauth

import (
	"context"
	"errors"
	"testing"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
)

type nextVerifier struct{ calls []string }

func (n *nextVerifier) Verify(_ context.Context, idToken string) (entity.Caller, error) {
	n.calls = append(n.calls, idToken)
	if idToken == "google-token" {
		return entity.Caller{UID: "google-user"}, nil
	}
	return entity.Caller{}, errors.New("rejected")
}

func TestTokenVerifier(t *testing.T) {
	for _, tt := range []struct {
		token   string
		wantUID string
	}{
		{"dev", "dev"},
		{"dev:bob", "bob"},
		{"dev:", ""},
		{"devbob", ""},
		{"", ""},
		{"eyJhbGciOiJSUzI1NiJ9.e30.sig", ""},
	} {
		caller, err := TokenVerifier{}.Verify(context.Background(), tt.token)
		if caller.UID != tt.wantUID || (err == nil) != (tt.wantUID != "") {
			t.Errorf("Verify(%q) = %+v, %v; want uid %q", tt.token, caller, err, tt.wantUID)
		}
	}
}

func TestTokenVerifier_FallsThroughToNext(t *testing.T) {
	next := &nextVerifier{}
	verifier := TokenVerifier{Next: next}

	if caller, err := verifier.Verify(context.Background(), "dev:bob"); err != nil || caller.UID != "bob" {
		t.Errorf("Verify(dev:bob) = %+v, %v; want bob without asking next", caller, err)
	}
	if caller, err := verifier.Verify(context.Background(), "google-token"); err != nil || caller.UID != "google-user" {
		t.Errorf("Verify(google-token) = %+v, %v; want next's caller", caller, err)
	}
	if _, err := verifier.Verify(context.Background(), "bad-token"); err == nil {
		t.Error("Verify(bad-token) = nil error, want next's refusal")
	}
	if want := []string{"google-token", "bad-token"}; len(next.calls) != 2 || next.calls[0] != want[0] || next.calls[1] != want[1] {
		t.Errorf("next saw %q, want %q", next.calls, want)
	}
}
