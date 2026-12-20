// Package metrics holds the Prometheus collectors and the /api/metrics handler.
package metrics

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Auth events. A refresh_reuse_detected spike can mean stolen tokens.
const (
	LoginSuccess         = "login_success"
	LoginFailure         = "login_failure"
	AccountLocked        = "account_locked"
	RefreshReuseDetected = "refresh_reuse_detected"
)

// UnmatchedRoute labels requests that matched no route (404 scans, bots).
const UnmatchedRoute = "unmatched"

// Metrics owns a private registry (not the global one), so tests and several
// app instances in one process never clash on metric names. Labels stay
// low-cardinality: never ids, emails or raw URLs.
type Metrics struct {
	Registry      *prometheus.Registry
	httpDuration  *prometheus.HistogramVec
	authEvents    *prometheus.CounterVec
	mailDelivery  *prometheus.CounterVec
	rateLimitHits *prometheus.CounterVec
}

func New() *Metrics {
	m := &Metrics{
		Registry: prometheus.NewRegistry(),
		httpDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds, by route template.",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		}, []string{"method", "route", "status_code"}),
		authEvents: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "auth_events_total",
			Help: "Authentication events. A refresh_reuse_detected spike can mean stolen tokens.",
		}, []string{"event"}),
		mailDelivery: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "mail_delivery_total",
			Help: "Transactional emails by final result; failed = given up after all retries.",
		}, []string{"result"}),
		rateLimitHits: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "rate_limited_requests_total",
			Help: "Requests refused with 429, by limit name.",
		}, []string{"limit"}),
	}
	m.Registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m.httpDuration, m.authEvents, m.mailDelivery, m.rateLimitHits,
	)
	return m
}

// ObserveHTTP records one request. route must be a template (/api/users/{id}).
func (m *Metrics) ObserveHTTP(method, route string, status int, elapsed time.Duration) {
	m.httpDuration.WithLabelValues(method, route, strconv.Itoa(status)).Observe(elapsed.Seconds())
}

func (m *Metrics) AuthEvent(event string) { m.authEvents.WithLabelValues(event).Inc() }

// MailDelivery records "sent" or "failed" (given up after every retry).
func (m *Metrics) MailDelivery(result string) { m.mailDelivery.WithLabelValues(result).Inc() }

func (m *Metrics) RateLimited(limit string) { m.rateLimitHits.WithLabelValues(limit).Inc() }

// Handler serves the scrape endpoint. With a token, the scraper must send
// "Authorization: Bearer <token>" (compared in constant time).
func (m *Metrics) Handler(token string) http.Handler {
	scrape := promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{})
	expected := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token != "" {
			bearer, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				bearer = ""
			}
			presented := sha256.Sum256([]byte(bearer))
			if subtle.ConstantTimeCompare(presented[:], expected[:]) != 1 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		scrape.ServeHTTP(w, r)
	})
}
