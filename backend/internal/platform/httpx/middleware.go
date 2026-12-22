package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"uuid"

	"react-golang/internal/platform/logging"
	"react-golang/internal/platform/metrics"
)

// RequestIDHeader carries the request id end to end (nginx → API → error body).
const RequestIDHeader = "X-Request-Id"

// Accept a caller-supplied id (e.g. from the load balancer) only if it is safe to log.
var safeRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// Probes and scrapes run every few seconds: logging them only adds noise.
var quietPaths = []string{"/api/health", "/api/metrics"}

type clientKey struct{}

// Client is who sent the request, as far as the API can tell.
type Client struct {
	IP        string
	UserAgent string
}

// ClientFrom returns the client stored by the RequestContext middleware.
func ClientFrom(ctx context.Context) Client {
	c, _ := ctx.Value(clientKey{}).(Client)
	return c
}

// RequestContext assigns the request id and resolves the client IP. With
// trustProxyHops > 0 the IP is taken from X-Forwarded-For, counting that many
// proxies from the right (the entries they appended); anything further left
// was written by the client and is ignored. 0 uses the TCP peer address.
func RequestContext(trustProxyHops int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(RequestIDHeader)
			if !safeRequestID.MatchString(id) {
				id = uuid.NewV7().String()
			}
			w.Header().Set(RequestIDHeader, id)
			ctx := logging.WithRequestID(r.Context(), id)
			// Header bytes are not guaranteed UTF-8; Postgres text columns refuse
			// invalid UTF-8, so a crafted header must not break login.
			ctx = context.WithValue(ctx, clientKey{}, Client{
				IP:        strings.ToValidUTF8(clientIP(r, trustProxyHops), "\uFFFD"),
				UserAgent: strings.ToValidUTF8(r.UserAgent(), "\uFFFD"),
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func clientIP(r *http.Request, hops int) string {
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		peer = r.RemoteAddr
	}
	if hops == 0 {
		return peer
	}
	var forwarded []string
	for _, header := range r.Header.Values("X-Forwarded-For") {
		for part := range strings.SplitSeq(header, ",") {
			if part = strings.TrimSpace(part); part != "" {
				forwarded = append(forwarded, part)
			}
		}
	}
	// The peer is the last proxy; it appended the address it saw, and so on.
	chain := append(forwarded, peer)
	if hops >= len(chain) {
		return chain[0]
	}
	return chain[len(chain)-1-hops]
}

// statusRecorder remembers the status code for the access log and metrics.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the real writer.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// Observe logs one line per request (method, route, status, duration, reqId)
// and records the latency histogram by route template. Headers and bodies are
// never logged, so tokens, cookies and passwords stay out of the logs.
// It must wrap the router without anything in between that replaces the
// request (r.WithContext), or the matched route pattern is lost.
func Observe(logger *slog.Logger, m *metrics.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)
			elapsed := time.Since(start)
			if rec.status == 0 {
				rec.status = http.StatusOK
			}

			// "/" is the catch-all 404 handler: scans and bots share one label.
			route := metrics.UnmatchedRoute
			if _, path, ok := strings.Cut(r.Pattern, " "); ok {
				route = path
			} else if r.Pattern != "" && r.Pattern != "/" {
				route = r.Pattern
			}
			m.ObserveHTTP(r.Method, route, rec.status, elapsed)

			if slices.ContainsFunc(quietPaths, func(p string) bool { return strings.HasPrefix(r.URL.Path, p) }) {
				return
			}
			level := slog.LevelInfo
			switch {
			case rec.status >= 500:
				level = slog.LevelError
			case rec.status >= 400:
				level = slog.LevelWarn
			}
			logger.LogAttrs(r.Context(), level, "request",
				slog.String("method", r.Method),
				slog.String("route", route),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Float64("durationMs", float64(elapsed.Microseconds())/1000),
			)
		})
	}
}

// Recover turns a panic into a logged 500 with the standard error body.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					if err, ok := v.(error); ok && errors.Is(err, http.ErrAbortHandler) {
						panic(v)
					}
					logger.ErrorContext(r.Context(), "panic", "panic", v)
					WriteError(w, r, NewError(http.StatusInternalServerError, internalErrorMessage))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// SecurityHeaders sets what helmet would for a JSON API. The docs UI needs
// scripts from a CDN, so its page gets a looser CSP (docs are off in production).
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		if r.URL.Path != "/api/docs" {
			h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		}
		next.ServeHTTP(w, r)
	})
}

// CORS allows the listed origins with credentials (the refresh cookie).
// Same-origin deployments (nginx in front) never need it.
func CORS(origins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" || !slices.Contains(origins, origin) {
				next.ServeHTTP(w, r)
				return
			}
			h := w.Header()
			h.Add("Vary", "Origin")
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Expose-Headers", RequestIDHeader)
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE")
				h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-Id")
				h.Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Lifecycle is the shared shutdown state.
type Lifecycle struct{ draining atomic.Bool }

func (l *Lifecycle) BeginDraining()   { l.draining.Store(true) }
func (l *Lifecycle) IsDraining() bool { return l.draining.Load() }

// CloseWhenDraining asks clients to drop keep-alive connections once shutdown
// starts, so they reconnect to another instance.
func (l *Lifecycle) CloseWhenDraining(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if l.IsDraining() {
			w.Header().Set("Connection", "close")
		}
		next.ServeHTTP(w, r)
	})
}

// Chain applies middleware so the first one listed runs first.
func Chain(h http.Handler, middleware ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middleware) - 1; i >= 0; i-- {
		h = middleware[i](h)
	}
	return h
}

// LimitBody refuses request bodies over maxBytes: reading past it fails and
// huma answers 413.
func LimitBody(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}
