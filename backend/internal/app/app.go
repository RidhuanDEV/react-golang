// Package app wires the modules into one HTTP handler and runs it with the
// background workers and graceful shutdown.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"react-golang/internal/audit"
	"react-golang/internal/auth"
	"react-golang/internal/config"
	"react-golang/internal/platform/httpx"
	"react-golang/internal/platform/mail"
	"react-golang/internal/platform/metrics"
	"react-golang/internal/platform/ratelimit"
	"react-golang/internal/users"

	// template-example:start
	"react-golang/internal/berita"
	// template-example:end
)

// Title and Version appear in the OpenAPI document.
const (
	Title   = "React Golang API"
	Version = "1.0.0"
)

// Description opens the API docs: everything needed to call any endpoint.
const Description = `Every error body is ` + "`{ statusCode, message, error, requestId }`" + `; ` + "`message`" + ` is Bahasa Indonesia and shown to users.

**Try it on localhost:** run the seed, log in with ` + "`POST /api/auth/login`" + ` (` + "`admin@example.com`" + ` / ` + "`Password123!`" + `, ADMIN) and send ` + "`Authorization: Bearer <accessToken>`" + `. ` + "`POST /api/auth/register`" + ` gives a USER. The refresh token only travels as an httpOnly cookie.

**Any route can also answer:** 400 for text with a NUL character or invalid UTF-8, 413 for a body over 256 KB, 415 when the body is not ` + "`application/json`" + `, 429 (` + "`Retry-After`" + ` header) over the global per-IP limit, 500 for an unexpected error. An unknown path or method is a 404.`

// App is a configured instance. Build it with New, start it with Run.
type App struct {
	Config    config.Config
	Logger    *slog.Logger
	Pool      *pgxpool.Pool
	Redis     *redis.Client
	Queue     *river.Client[pgx.Tx]
	Metrics   *metrics.Metrics
	Lifecycle *httpx.Lifecycle
	API       huma.API
	Handler   http.Handler
}

// New builds the app on an open pool. redisClient may be nil (in-memory rate
// limits). The job queue is created but its workers only start in Run.
func New(cfg config.Config, logger *slog.Logger, pool *pgxpool.Pool, redisClient *redis.Client) (*App, error) {
	a := &App{
		Config: cfg, Logger: logger, Pool: pool, Redis: redisClient,
		Metrics: metrics.New(), Lifecycle: &httpx.Lifecycle{},
	}

	sender, err := mail.NewSender(cfg.SMTPURL, cfg.MailFrom, logger)
	if err != nil {
		return nil, err
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, mail.NewWorker(sender, a.Metrics, logger))
	river.AddWorker(workers, auth.NewCleanupWorker(pool, logger))
	a.Queue, err = river.NewClient(riverpgxv5.New(pool), &river.Config{
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 5}},
		Workers: workers,
		// Email jobs carry single-use links: keep finished jobs only briefly.
		CompletedJobRetentionPeriod: 10 * time.Minute,
		CancelledJobRetentionPeriod: 24 * time.Hour,
		DiscardedJobRetentionPeriod: 24 * time.Hour,
		PeriodicJobs:                []*river.PeriodicJob{auth.CleanupJob()},
	})
	if err != nil {
		return nil, fmt.Errorf("create job queue: %w", err)
	}

	var store ratelimit.Store = ratelimit.NewMemoryStore()
	if redisClient != nil {
		store = ratelimit.NewRedisStore(redisClient)
	}
	limiter := ratelimit.New(store, a.Metrics, logger)

	mux := http.NewServeMux()
	a.API, err = registerRoutes(mux, cfg, a, mail.NewQueue(a.Queue), limiter)
	if err != nil {
		return nil, err
	}
	if cfg.MetricsEnabled {
		mux.Handle("GET /api/metrics", a.Metrics.Handler(cfg.MetricsToken))
	}
	// Anything unmatched answers with the standard error body, not text/plain.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, httpx.NotFound("Rute tidak ditemukan"))
	})

	a.Handler = httpx.Chain(mux,
		httpx.RequestContext(cfg.TrustProxyHops),
		httpx.Observe(logger, a.Metrics),
		httpx.Recover(logger),
		httpx.SecurityHeaders,
		httpx.CORS(cfg.CORSOrigins),
		a.Lifecycle.CloseWhenDraining,
		httpx.LimitBody(httpx.MaxBodyBytes),
		limiter.Global(ratelimit.Rule{Name: "global", Limit: cfg.RateLimitMax, Window: cfg.RateLimitWindow}),
	)
	return a, nil
}

func registerRoutes(mux *http.ServeMux, cfg config.Config, a *App, queue *mail.Queue, limiter *ratelimit.Limiter) (huma.API, error) {
	api := httpx.NewAPI(mux, Title, Version, Description, cfg.DocsEnabled)
	group := httpx.Group(api)

	jwt := auth.NewJWT(cfg.JWTSecret, cfg.AccessTokenTTL)
	guard := auth.NewGuard(api, jwt, a.Pool)
	authService, err := auth.NewService(a.Pool, jwt, queue, a.Metrics, a.Logger, cfg.AppURL)
	if err != nil {
		return nil, err
	}

	registerHealth(group, a)
	(&auth.Handlers{
		Service:  authService,
		Sessions: auth.NewSessions(a.Pool, cfg.RefreshTokenTTL, a.Metrics, a.Logger),
		Cookie:   auth.CookieConfig{Secure: cfg.CookieSecure, SameSite: cfg.CookieSameSite},
		Guard:    guard,
		Limiter:  limiter,
	}).Register(group)
	users.Register(group, users.NewService(a.Pool), guard)
	audit.Register(group, a.Pool, guard.AdminOnly(), auth.Security)
	// template-example:start
	berita.Register(group, berita.NewService(a.Pool), guard)
	// template-example:end

	httpx.FinalizeSpec(api)
	return api, nil
}

// OpenAPI returns the API contract without connecting to anything (used by
// `go run ./cmd/openapi` to write openapi.json).
func OpenAPI(cfg config.Config) (*huma.OpenAPI, error) {
	cfg.DocsEnabled = false
	a := &App{Config: cfg, Logger: slog.New(slog.DiscardHandler), Metrics: metrics.New(), Lifecycle: &httpx.Lifecycle{}}
	limiter := ratelimit.New(ratelimit.NewMemoryStore(), a.Metrics, a.Logger)
	api, err := registerRoutes(http.NewServeMux(), cfg, a, nil, limiter)
	if err != nil {
		return nil, err
	}
	return api.OpenAPI(), nil
}

// Ping checks the database (readiness).
func (a *App) ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return a.Pool.Ping(ctx)
}
