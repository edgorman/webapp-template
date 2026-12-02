package google

import (
	"context"
	"errors"
	"testing"

	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

func TestTokenVerifier_UnconfiguredClientID(t *testing.T) {
	caller, err := NewTokenVerifier("").Verify(context.Background(), "any-token")

	if !errors.Is(err, repository.ErrAuthNotConfigured) {
		t.Fatalf("Verify = %v, want ErrAuthNotConfigured", err)
	}
	if caller.UID != "" {
		t.Errorf("caller = %+v, want the zero value", caller)
	}
}

func TestEmailVerified(t *testing.T) {
	for _, tt := range []struct {
		name  string
		claim any
		want  bool
	}{
		{"boolean true", true, true},
		{"boolean false", false, false},
		{"string true", "true", true},
		{"string false", "false", false},
		{"absent", nil, false},
		{"unexpected type", 1, false},
		{"unexpected string", "yes", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := emailVerified(tt.claim); got != tt.want {
				t.Errorf("emailVerified(%#v) = %v, want %v", tt.claim, got, tt.want)
			}
		})
	}
}
