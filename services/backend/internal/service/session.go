package service

import (
	"errors"
	"mime"
	"net/http"
	"time"

	"github.com/edgorman/webapp-template/services/backend/internal/api"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

// CreateSession puts a verified ID token in an HttpOnly cookie, so page scripts never hold it.
func (s *Service) CreateSession(w http.ResponseWriter, r *http.Request) {
	// SameSite can't stop another site's form from setting a cookie, but a form can't send JSON.
	if mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return
	}

	var body api.SessionRequest
	if !readJSON(w, r, &body) {
		return
	}

	caller, err := s.verifier.Verify(r.Context(), body.IdToken)
	if errors.Is(err, repository.ErrAuthNotConfigured) {
		writeError(w, http.StatusInternalServerError, "authentication is not configured")
		return
	}
	lifetime := time.Until(caller.ExpiresAt)
	if err != nil || lifetime <= 0 {
		writeError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	http.SetCookie(w, s.sessionCookie(body.IdToken, int(lifetime.Seconds())))
	writeJSON(w, http.StatusOK, api.Session{ExpiresAt: caller.ExpiresAt.UTC()})
}

func (s *Service) DeleteSession(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, s.sessionCookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		// SameSite=Strict keeps the cookie off every cross-site request, which is the CSRF defence.
		SameSite: http.SameSiteStrictMode,
		// Local development is plain http.
		Secure: s.cfg.Environment != "local",
	}
}
