package service

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/edgorman/webapp-template/services/backend/internal/entity"
)

func newTestLimiter(limit rateLimit, clock *time.Time) *rateLimiter {
	limiter := newRateLimiter(limit)
	limiter.now = func() time.Time { return *clock }
	return limiter
}

func freezeLimiters(s *Service) {
	at := time.Now()
	for _, limiter := range []*rateLimiter{s.ipLimiter, s.callerLimiter} {
		limiter.now = func() time.Time { return at }
	}
}

func TestRateLimiter_AdmitsBurstThenRefuses(t *testing.T) {
	now := time.Now()
	limiter := newTestLimiter(rateLimit{burst: 3, every: time.Second}, &now)

	for i := range 3 {
		if allowed, _ := limiter.allow("caller"); !allowed {
			t.Fatalf("request %d refused, want the whole burst admitted", i+1)
		}
	}

	allowed, wait := limiter.allow("caller")
	if allowed {
		t.Fatal("request past the burst was admitted")
	}
	if wait != time.Second {
		t.Errorf("wait = %v, want %v (one refill interval)", wait, time.Second)
	}
}

func TestRateLimiter_RefillsOverTime(t *testing.T) {
	now := time.Now()
	limiter := newTestLimiter(rateLimit{burst: 1, every: 10 * time.Second}, &now)

	limiter.allow("caller")
	if allowed, _ := limiter.allow("caller"); allowed {
		t.Fatal("second request admitted from a one-token budget")
	}

	now = now.Add(4 * time.Second)
	allowed, wait := limiter.allow("caller")
	if allowed {
		t.Fatal("request admitted before a token had refilled")
	}
	if wait != 6*time.Second {
		t.Errorf("wait = %v, want 6s (the remainder of the interval)", wait)
	}

	now = now.Add(6 * time.Second)
	if allowed, _ := limiter.allow("caller"); !allowed {
		t.Error("request refused after a token had refilled")
	}
}

func TestRateLimiter_RefillIsCappedAtBurst(t *testing.T) {
	now := time.Now()
	limiter := newTestLimiter(rateLimit{burst: 2, every: time.Second}, &now)

	limiter.allow("caller")
	now = now.Add(time.Hour)

	for i := range 2 {
		if allowed, _ := limiter.allow("caller"); !allowed {
			t.Fatalf("request %d refused, want a full burst after a long idle", i+1)
		}
	}
	if allowed, _ := limiter.allow("caller"); allowed {
		t.Error("a long idle credited more than one burst")
	}
}

func TestRateLimiter_KeysAreMeteredSeparately(t *testing.T) {
	now := time.Now()
	limiter := newTestLimiter(rateLimit{burst: 1, every: time.Second}, &now)

	limiter.allow("one")
	if allowed, _ := limiter.allow("one"); allowed {
		t.Fatal("first key was not exhausted")
	}
	if allowed, _ := limiter.allow("two"); !allowed {
		t.Error("second key was refused a budget of its own")
	}
}

func TestRateLimiter_SweepDropsFullBuckets(t *testing.T) {
	now := time.Now()
	limiter := newTestLimiter(rateLimit{burst: 2, every: time.Second}, &now)

	limiter.allow("gone-quiet")
	now = now.Add(rateLimitSweepInterval)
	limiter.allow("still-here")

	if _, kept := limiter.buckets["gone-quiet"]; kept {
		t.Error("a fully refilled bucket was kept")
	}
	if _, kept := limiter.buckets["still-here"]; !kept {
		t.Error("the bucket being spent was dropped")
	}
}

func TestRateLimiter_SweepKeepsSpentBuckets(t *testing.T) {
	now := time.Now()
	limiter := newTestLimiter(rateLimit{burst: 2, every: time.Hour}, &now)

	limiter.allow("busy")
	limiter.allow("busy")
	now = now.Add(rateLimitSweepInterval)
	limiter.allow("other")

	if _, kept := limiter.buckets["busy"]; !kept {
		t.Fatal("a bucket that had not refilled was dropped, handing its key a fresh burst")
	}
	if allowed, _ := limiter.allow("busy"); allowed {
		t.Error("an exhausted key was admitted after a sweep")
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		forwarded  string
		want       string
	}{
		{
			name:       "falls back to the direct peer without its port",
			remoteAddr: "203.0.113.7:54321",
			want:       "203.0.113.7",
		},
		{
			name:       "a peer address with no port is used as-is",
			remoteAddr: "203.0.113.7",
			want:       "203.0.113.7",
		},
		{
			name:       "a single forwarded entry is the client",
			remoteAddr: "10.0.0.1:1234",
			forwarded:  "203.0.113.7",
			want:       "203.0.113.7",
		},
		{
			name:       "a spoofed prefix is ignored in favour of the rightmost entry",
			remoteAddr: "10.0.0.1:1234",
			forwarded:  "1.1.1.1, 2.2.2.2, 203.0.113.7",
			want:       "203.0.113.7",
		},
		{
			name:       "a blank rightmost entry falls back to the peer",
			remoteAddr: "203.0.113.7:54321",
			forwarded:  "1.1.1.1,   ",
			want:       "203.0.113.7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			req.RemoteAddr = tt.remoteAddr
			if tt.forwarded != "" {
				req.Header.Set("X-Forwarded-For", tt.forwarded)
			}

			if got := clientIP(req); got != tt.want {
				t.Errorf("clientIP = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRateLimited_RefusesWithRetryAfter(t *testing.T) {
	now := time.Now()
	limiter := newTestLimiter(rateLimit{burst: 1, every: 30 * time.Second}, &now)

	calls := 0
	handler := rateLimited(limiter, func(*http.Request) string { return "key" }, func(http.ResponseWriter, *http.Request) {
		calls++
	})

	handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))

	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if calls != 1 {
		t.Errorf("handler ran %d times, want 1 - a refused request must not reach it", calls)
	}
	if rec.Result().StatusCode != http.StatusTooManyRequests {
		t.Errorf("status = %d, want %d", rec.Result().StatusCode, http.StatusTooManyRequests)
	}
	if got := rec.Result().Header.Get("Retry-After"); got != "30" {
		t.Errorf("Retry-After = %q, want %q", got, "30")
	}
	decodeAPIError(t, rec)
}

func TestRateLimited_RetryAfterIsNeverZero(t *testing.T) {
	now := time.Now()
	limiter := newTestLimiter(rateLimit{burst: 1, every: 100 * time.Millisecond}, &now)

	handler := rateLimited(limiter, func(*http.Request) string { return "key" }, func(http.ResponseWriter, *http.Request) {})
	handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))

	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	seconds, err := strconv.Atoi(rec.Result().Header.Get("Retry-After"))
	if err != nil {
		t.Fatalf("Retry-After is not an integer: %v", err)
	}
	if seconds < 1 {
		t.Errorf("Retry-After = %d, want at least 1", seconds)
	}
}

func TestHandler_LimitsAnonymousRequestsPerIP(t *testing.T) {
	s := newTestService(nil, nil)
	freezeLimiters(s)
	handler := s.Handler()

	request := func(address string) int {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.RemoteAddr = address + ":1234"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Result().StatusCode
	}

	for i := range requestsPerIP.burst {
		if status := request("203.0.113.7"); status != http.StatusOK {
			t.Fatalf("request %d: status = %d, want %d", i+1, status, http.StatusOK)
		}
	}
	if status := request("203.0.113.7"); status != http.StatusTooManyRequests {
		t.Errorf("status past the burst = %d, want %d", status, http.StatusTooManyRequests)
	}
	if status := request("198.51.100.9"); status != http.StatusOK {
		t.Errorf("status for a second address = %d, want %d - one client must not exhaust another", status, http.StatusOK)
	}
}

func TestHandler_PreflightIsNotRateLimited(t *testing.T) {
	s := New(Config{AllowedOrigin: testOrigin}, newFakeNoteRepository(), newFakeUserRepository(), fakeVerifier{uid: "caller"})
	freezeLimiters(s)
	handler := s.Handler()

	for range requestsPerIP.burst + 10 {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/notes", nil))
		if rec.Result().StatusCode != http.StatusNoContent {
			t.Fatalf("preflight status = %d, want %d", rec.Result().StatusCode, http.StatusNoContent)
		}
	}
}

func TestHandler_LimitsAuthenticatedRequestsPerCaller(t *testing.T) {
	users := newFakeUserRepository()
	users.seed(entity.User{ID: "caller", Username: "calm-smiling-kestrel"})
	s := newTestService(nil, users)
	freezeLimiters(s)
	handler := s.Handler()

	request := func(address string) int {
		req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
		req.RemoteAddr = address + ":1234"
		req.Header.Set(authorizationHeader, bearerPrefix+"token")
		req.Header.Set(authorizationProviderHeader, string(providerGoogle))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Result().StatusCode
	}

	for i := range requestsPerCaller.burst {
		if status := request(fmt.Sprintf("203.0.113.%d", i+1)); status != http.StatusOK {
			t.Fatalf("request %d: status = %d, want %d", i+1, status, http.StatusOK)
		}
	}
	if status := request("198.51.100.9"); status != http.StatusTooManyRequests {
		t.Errorf("status past the burst = %d, want %d (a new address must not reset an account's budget)",
			status, http.StatusTooManyRequests)
	}
}
