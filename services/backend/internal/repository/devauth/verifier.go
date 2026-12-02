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

type TokenVerifier struct {
	Next repository.TokenVerifier
}

func (v TokenVerifier) Verify(ctx context.Context, idToken string) (entity.Caller, error) {
	uid, ok := strings.CutPrefix(idToken, Token+":")
	if idToken == Token {
		uid, ok = Token, true
	}
	if ok && uid != "" {
		return entity.Caller{UID: uid}, nil
	}
	if v.Next != nil {
		return v.Next.Verify(ctx, idToken)
	}
	return entity.Caller{}, errors.New("not a development token")
}
