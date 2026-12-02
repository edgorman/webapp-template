package google

import (
	"context"
	"fmt"
	"slices"

	"google.golang.org/api/idtoken"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

var issuers = []string{"accounts.google.com", "https://accounts.google.com"}

var _ repository.TokenVerifier = (*TokenVerifier)(nil)

type TokenVerifier struct {
	clientID string
}

func NewTokenVerifier(clientID string) *TokenVerifier {
	return &TokenVerifier{clientID: clientID}
}

func (v *TokenVerifier) Verify(ctx context.Context, idToken string) (entity.Caller, error) {
	if v.clientID == "" {
		return entity.Caller{}, repository.ErrAuthNotConfigured
	}

	payload, err := idtoken.Validate(ctx, idToken, v.clientID)
	if err != nil {
		return entity.Caller{}, err
	}
	if !slices.Contains(issuers, payload.Issuer) {
		return entity.Caller{}, fmt.Errorf("unexpected issuer %q", payload.Issuer)
	}

	email, _ := payload.Claims["email"].(string)
	name, _ := payload.Claims["name"].(string)
	if name == "" {
		name = email
	}
	return entity.Caller{
		UID:           payload.Subject,
		Email:         email,
		Name:          name,
		EmailVerified: emailVerified(payload.Claims["email_verified"]),
	}, nil
}

func emailVerified(claim any) bool {
	switch value := claim.(type) {
	case bool:
		return value
	case string:
		return value == "true"
	default:
		return false
	}
}
