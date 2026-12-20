// Package ratelimit implements fixed-window per-client limits, in memory (one
// instance) or in Redis (shared by every replica, fail-open).
package ratelimit

import (
	"context"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/redis/go-redis/v9"

	"react-golang/internal/platform/httpx"
	"react-golang/internal/platform/metrics"
)

// Rule is a named limit: at most Limit requests per Window per client IP.
type Rule struct {
	Name   string
	Limit  int
	Window time.Duration
}

// Stricter per-IP limits for credential, signup and email routes (brute force,
// credential stuffing, inbox flooding). The global rule comes from config.
var (
	Login    = Rule{"login", 5, time.Minute}
	Register = Rule{"register", 3, time.Minute}
	// Normal use is one refresh per access-token lifetime per tab.
	Refresh = Rule{"refresh", 30, time.Minute}
	// Each call can send an email: protect inboxes and SMTP reputation.
	EmailSending = Rule{"email", 3, time.Minute}
	// Tokens have 256 bits of entropy; this only caps noisy clients.
	TokenRedeem = Rule{"token-redeem", 10, time.Minute}
)

// Store counts hits in the current window of a key.
type Store interface {
	// Hit adds one hit and returns the count in the current window and the
	// time until that window ends.
	Hit(ctx context.Context, key string, window time.Duration) (count int, resetIn time.Duration, err error)
}

// Limiter applies rules to clients.
type Limiter struct {
	store   Store
	metrics *metrics.Metrics
	logger  *slog.Logger

	mu          sync.Mutex
	lastErrorAt time.Time
}

func New(store Store, m *metrics.Metrics, logger *slog.Logger) *Limiter {
	return &Limiter{store: store, metrics: m, logger: logger}
}

// allow reports whether the client may proceed, and if not, when to retry.
// Fails open: when the store errors the request is allowed (and logged at
// most every 30s), so a Redis outage degrades limits instead of the API.
func (l *Limiter) allow(ctx context.Context, rule Rule, client string) (bool, time.Duration) {
	count, resetIn, err := l.store.Hit(ctx, rule.Name+":"+client, rule.Window)
	if err != nil {
		l.mu.Lock()
		if time.Since(l.lastErrorAt) > 30*time.Second {
			l.lastErrorAt = time.Now()
			l.logger.ErrorContext(ctx, "rate-limit store unavailable, allowing requests", "error", err)
		}
		l.mu.Unlock()
		return true, 0
	}
	if count > rule.Limit {
		l.metrics.RateLimited(rule.Name)
		return false, resetIn
	}
	return true, 0
}

const tooManyRequestsMessage = "Terlalu banyak permintaan. Coba lagi beberapa saat lagi."

func retryAfterSeconds(d time.Duration) string {
	return strconv.Itoa(int(math.Max(1, math.Ceil(d.Seconds()))))
}

// Global limits every route except probes and the metrics scrape.
func (l *Limiter) Global(rule Rule) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/health") || r.URL.Path == "/api/metrics" {
				next.ServeHTTP(w, r)
				return
			}
			if ok, retry := l.allow(r.Context(), rule, httpx.ClientFrom(r.Context()).IP); !ok {
				w.Header().Set("Retry-After", retryAfterSeconds(retry))
				httpx.WriteError(w, r, httpx.NewError(http.StatusTooManyRequests, tooManyRequestsMessage))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Route returns a huma middleware enforcing a stricter rule on one operation.
// Register the operation with Errors including 429.
func (l *Limiter) Route(api huma.API, rule Rule) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if ok, retry := l.allow(ctx.Context(), rule, httpx.ClientFrom(ctx.Context()).IP); !ok {
			ctx.SetHeader("Retry-After", retryAfterSeconds(retry))
			_ = huma.WriteErr(api, ctx, http.StatusTooManyRequests, tooManyRequestsMessage)
			return
		}
		next(ctx)
	}
}

// MemoryStore is correct for a single instance. Expired windows are swept
// lazily, so memory stays bounded by the clients seen in the last window.
type MemoryStore struct {
	mu        sync.Mutex
	windows   map[string]memoryWindow
	lastSweep time.Time
	now       func() time.Time
}

type memoryWindow struct {
	count   int
	resetAt time.Time
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{windows: map[string]memoryWindow{}, now: time.Now}
}

func (s *MemoryStore) Hit(_ context.Context, key string, window time.Duration) (int, time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if now.Sub(s.lastSweep) > time.Minute {
		for k, w := range s.windows {
			if !now.Before(w.resetAt) {
				delete(s.windows, k)
			}
		}
		s.lastSweep = now
	}
	w, ok := s.windows[key]
	if !ok || !now.Before(w.resetAt) {
		w = memoryWindow{resetAt: now.Add(window)}
	}
	w.count++
	s.windows[key] = w
	return w.count, w.resetAt.Sub(now), nil
}

// RedisStore shares windows across replicas. INCR and PEXPIRE run as one
// script, so a crash between them can never leave a key without expiry.
type RedisStore struct{ client *redis.Client }

func NewRedisStore(client *redis.Client) *RedisStore { return &RedisStore{client: client} }

var hitScript = redis.NewScript(`
local hits = redis.call('INCR', KEYS[1])
if hits == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return { hits, redis.call('PTTL', KEYS[1]) }
`)

func (s *RedisStore) Hit(ctx context.Context, key string, window time.Duration) (int, time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	res, err := hitScript.Run(ctx, s.client, []string{"ratelimit:" + key}, window.Milliseconds()).Int64Slice()
	if err != nil {
		return 0, 0, err
	}
	return int(res[0]), time.Duration(res[1]) * time.Millisecond, nil
}
