package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const testOrigin = "https://app.example.com"

func TestWithCORS_NoOriginConfigured(t *testing.T) {
	called := false
	handler := withCORS("", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if !called {
		t.Fatal("next handler was not called")
	}
	if got := rec.Result().Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want empty", got)
	}
}

func TestWithCORS_OriginConfigured(t *testing.T) {
	handler := withCORS(testOrigin, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if got := rec.Result().Header.Get("Access-Control-Allow-Origin"); got != testOrigin {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, testOrigin)
	}
}

func TestWithCORS_Preflight(t *testing.T) {
	called := false
	handler := withCORS(testOrigin, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/health", nil))

	if called {
		t.Fatal("next handler should not be called for OPTIONS preflight")
	}
	if rec.Result().StatusCode != http.StatusNoContent {
		t.Errorf("status = %d, want %d", rec.Result().StatusCode, http.StatusNoContent)
	}
}

func TestHandler_PreflightAgainstMethodSpecificMux(t *testing.T) {
	s := New(Config{AllowedOrigin: testOrigin}, newFakeNoteRepository(), newFakeUserRepository(), fakeVerifier{uid: "caller"})

	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/notes", nil))

	if rec.Result().StatusCode != http.StatusNoContent {
		t.Errorf("status = %d, want %d (preflight must not reach the method-specific mux)", rec.Result().StatusCode, http.StatusNoContent)
	}
}
