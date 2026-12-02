package devauth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

const Token = "dev"

// lifetime matches a Google ID token's, so a local session behaves like a real one.
const lifetime = time.Hour

var _ repository.TokenVerifier = TokenVerifier{}

type TokenVerifier struct {
	Next repository.TokenVerifier
}

func (v TokenVerifier) Verify(ctx context.Context, idToken string) (entity.Caller, error) {
	uid, ok := strings.CutPrefix(idToken, Token+":")
	if idToken == Token {
		uid, ok = Token, true
	}
	if ok && uid != "" {
		return entity.Caller{UID: uid, ExpiresAt: time.Now().Add(lifetime)}, nil
	}
	if v.Next != nil {
		return v.Next.Verify(ctx, idToken)
	}
	return entity.Caller{}, errors.New("not a development token")
}
