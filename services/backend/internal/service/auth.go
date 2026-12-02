package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

const (
	authorizationHeader         = "Authorization"
	authorizationProviderHeader = "Authorization-Provider"
	bearerPrefix                = "Bearer "
	sessionCookie               = "session"
)

type authProvider string

const providerGoogle authProvider = "google"

type contextKey int

const callerContextKey contextKey = 0

// sessionToken is the ID token in the session cookie, which only Google issues.
func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func hasCredential(r *http.Request) bool {
	return r.Header.Get(authorizationHeader) != "" || sessionToken(r) != ""
}

func verifyCredential(verifier repository.TokenVerifier, w http.ResponseWriter, r *http.Request) (entity.Caller, bool) {
	authorization := r.Header.Get(authorizationHeader)
	if authorization == "" {
		return verifyToken(verifier, w, r, sessionToken(r))
	}

	token, ok := strings.CutPrefix(authorization, bearerPrefix)
	if !ok || token == "" {
		writeError(w, http.StatusBadRequest,
			fmt.Sprintf("%s header malformed, must start with %q", authorizationHeader, bearerPrefix))
		return entity.Caller{}, false
	}

	provider := r.Header.Get(authorizationProviderHeader)
	if provider == "" {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("%s is missing", authorizationProviderHeader))
		return entity.Caller{}, false
	}
	if authProvider(provider) != providerGoogle {
		writeError(w, http.StatusNotImplemented,
			fmt.Sprintf("provider %q has not been implemented", provider))
		return entity.Caller{}, false
	}

	return verifyToken(verifier, w, r, token)
}

func verifyToken(verifier repository.TokenVerifier, w http.ResponseWriter, r *http.Request, token string) (entity.Caller, bool) {
	caller, err := verifier.Verify(r.Context(), token)
	if errors.Is(err, repository.ErrAuthNotConfigured) {
		writeError(w, http.StatusInternalServerError, "authentication is not configured")
		return entity.Caller{}, false
	}
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid token")
		return entity.Caller{}, false
	}

	return caller, true
}

func withCaller(r *http.Request, caller entity.Caller) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), callerContextKey, caller))
}

func requireAuth(verifier repository.TokenVerifier, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !hasCredential(r) {
			writeError(w, http.StatusUnauthorized, "missing credential")
			return
		}

		caller, ok := verifyCredential(verifier, w, r)
		if !ok {
			return
		}

		next(w, withCaller(r, caller))
	}
}

func optionalAuth(verifier repository.TokenVerifier, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !hasCredential(r) {
			next(w, r)
			return
		}

		caller, ok := verifyCredential(verifier, w, r)
		if !ok {
			return
		}

		next(w, withCaller(r, caller))
	}
}

func callerFromContext(ctx context.Context) entity.Caller {
	caller, _ := ctx.Value(callerContextKey).(entity.Caller)
	return caller
}

func uidFromContext(ctx context.Context) string {
	return callerFromContext(ctx).UID
}
