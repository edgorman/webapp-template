package service

import (
	"fmt"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	requestsPerIP     = rateLimit{burst: 60, every: time.Second}
	requestsPerCaller = rateLimit{burst: 20, every: 3 * time.Second}
)

const rateLimitSweepInterval = time.Minute

type rateLimit struct {
	burst int
	every time.Duration
}

type tokenBucket struct {
	tokens float64
	at     time.Time
}

func (b *tokenBucket) refill(limit rateLimit, now time.Time) {
	elapsed := now.Sub(b.at)
	if elapsed <= 0 {
		return
	}
	b.at = now
	b.tokens = min(float64(limit.burst), b.tokens+float64(elapsed)/float64(limit.every))
}

type rateLimiter struct {
	limit rateLimit
	now   func() time.Time

	mu      sync.Mutex
	buckets map[string]*tokenBucket
	sweptAt time.Time
}

func newRateLimiter(limit rateLimit) *rateLimiter {
	return &rateLimiter{
		limit:   limit,
		now:     time.Now,
		buckets: make(map[string]*tokenBucket),
	}
}

func (l *rateLimiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	bucket, ok := l.buckets[key]
	if !ok {
		bucket = &tokenBucket{tokens: float64(l.limit.burst), at: now}
		l.buckets[key] = bucket
	}
	bucket.refill(l.limit, now)

	if bucket.tokens < 1 {
		return false, time.Duration((1 - bucket.tokens) * float64(l.limit.every))
	}
	bucket.tokens--
	return true, 0
}

func (l *rateLimiter) sweep(now time.Time) {
	if now.Sub(l.sweptAt) < rateLimitSweepInterval {
		return
	}
	l.sweptAt = now

	for key, bucket := range l.buckets {
		bucket.refill(l.limit, now)
		if bucket.tokens >= float64(l.limit.burst) {
			delete(l.buckets, key)
		}
	}
}

func rateLimited(limiter *rateLimiter, key func(*http.Request) string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if allowed, wait := limiter.allow(key(r)); !allowed {
			seconds := max(1, int(math.Ceil(wait.Seconds())))
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			writeError(w, http.StatusTooManyRequests,
				fmt.Sprintf("too many requests, try again in %ds", seconds))
			return
		}
		next(w, r)
	}
}

func callerKey(r *http.Request) string {
	return uidFromContext(r.Context())
}

// The rightmost X-Forwarded-For entry is the one Cloud Run appended; clients control the rest.
func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		if comma := strings.LastIndex(forwarded, ","); comma >= 0 {
			forwarded = forwarded[comma+1:]
		}
		if address := strings.TrimSpace(forwarded); address != "" {
			return address
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
