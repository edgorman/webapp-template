package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

func sessionService(verifier repository.TokenVerifier, environment string) *Service {
	s := newTestService(nil, nil)
	s.verifier = verifier
	s.cfg.Environment = environment
	return s
}

func postSession(s *Service, body string) *httptest.ResponseRecorder {
	return postSessionAs(s, "application/json", body)
}

func postSessionAs(s *Service, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/session", strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestCreateSession_SetsAnHttpOnlyCookieForTheTokensLifetime(t *testing.T) {
	rec := postSession(sessionService(fakeVerifier{uid: "caller"}, "prod"), `{"idToken":"good-token"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	c := cookies[0]
	if c.Name != sessionCookie || c.Value != "good-token" || !c.HttpOnly || !c.Secure ||
		c.SameSite != http.SameSiteStrictMode || c.Path != "/" {
		t.Errorf("cookie = %+v, want an HttpOnly, Secure, SameSite=Strict session cookie on /", c)
	}
	if c.MaxAge <= 3500 || c.MaxAge > 3600 {
		t.Errorf("MaxAge = %d, want the token's remaining hour", c.MaxAge)
	}
	if !strings.Contains(rec.Body.String(), `"expiresAt"`) {
		t.Errorf("body = %s, want expiresAt", rec.Body)
	}
}

func TestCreateSession_LocalCookieIsNotSecure(t *testing.T) {
	rec := postSession(sessionService(fakeVerifier{uid: "caller"}, "local"), `{"idToken":"dev"}`)

	if c := rec.Result().Cookies(); len(c) != 1 || c[0].Secure {
		t.Errorf("cookies = %+v, want one cookie without Secure, since local runs on http", c)
	}
}

func TestCreateSession_RefusesBadTokens(t *testing.T) {
	expired := expiringVerifier{expiresAt: time.Now().Add(-time.Minute)}
	for _, tt := range []struct {
		name     string
		verifier repository.TokenVerifier
		body     string
		want     int
	}{
		{"invalid token", fakeVerifier{err: errors.New("bad")}, `{"idToken":"x"}`, http.StatusUnauthorized},
		{"expired token", expired, `{"idToken":"x"}`, http.StatusUnauthorized},
		{"not configured", fakeVerifier{err: repository.ErrAuthNotConfigured}, `{"idToken":"x"}`, http.StatusInternalServerError},
		{"malformed body", fakeVerifier{uid: "caller"}, `{`, http.StatusBadRequest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := postSession(sessionService(tt.verifier, "prod"), tt.body)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
			if len(rec.Result().Cookies()) != 0 {
				t.Error("a refused session must not set a cookie")
			}
		})
	}
}

func TestCreateSession_RefusesWhatAnotherSitesFormCanSend(t *testing.T) {
	for contentType, want := range map[string]int{
		"application/json; charset=utf-8":   http.StatusOK,
		"text/plain":                        http.StatusUnsupportedMediaType,
		"application/x-www-form-urlencoded": http.StatusUnsupportedMediaType,
		"":                                  http.StatusUnsupportedMediaType,
	} {
		rec := postSessionAs(sessionService(fakeVerifier{uid: "attacker"}, "prod"), contentType, `{"idToken":"x"}`)
		if rec.Code != want {
			t.Errorf("Content-Type %q: status = %d, want %d", contentType, rec.Code, want)
		}
		if got := len(rec.Result().Cookies()); (got == 1) != (want == http.StatusOK) {
			t.Errorf("Content-Type %q: got %d cookies", contentType, got)
		}
	}
}

func TestDeleteSession_ExpiresTheCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	sessionService(fakeVerifier{uid: "caller"}, "prod").Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/session", nil))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if c := rec.Result().Cookies(); len(c) != 1 || c[0].Name != sessionCookie || c[0].MaxAge >= 0 {
		t.Errorf("cookies = %+v, want the session cookie expired", c)
	}
}

func TestSessionCookie_AuthenticatesLikeABearerToken(t *testing.T) {
	s := sessionService(fakeVerifier{uid: "caller"}, "prod")
	s.users.(*fakeUserRepository).seed(entity.User{ID: "caller", Username: "sly-dancing-monkey"})

	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "good-token"})
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
}

func TestSessionCookie_BadTokenIsUnauthorized(t *testing.T) {
	s := sessionService(fakeVerifier{err: errors.New("expired")}, "prod")

	req := httptest.NewRequest(http.MethodGet, "/notes", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "stale"})
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401 so the client knows to sign in again", rec.Code)
	}
}

type expiringVerifier struct{ expiresAt time.Time }

func (v expiringVerifier) Verify(_ context.Context, _ string) (entity.Caller, error) {
	return entity.Caller{UID: "caller", ExpiresAt: v.expiresAt}, nil
}
