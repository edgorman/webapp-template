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
