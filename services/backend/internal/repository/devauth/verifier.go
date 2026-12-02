package devauth

import (
	"context"
	"errors"
	"strings"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

const Token = "dev"

var _ repository.TokenVerifier = TokenVerifier{}

type TokenVerifier struct{}

func (TokenVerifier) Verify(_ context.Context, idToken string) (entity.Caller, error) {
	uid, ok := strings.CutPrefix(idToken, Token+":")
	if idToken == Token {
		uid, ok = Token, true
	}
	if !ok || uid == "" {
		return entity.Caller{}, errors.New("not a development token")
	}
	return entity.Caller{UID: uid, Email: uid + "@localhost", Name: uid, EmailVerified: true}, nil
}
