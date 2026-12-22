package e2e

import (
	"net/http"
	"strings"
	"testing"

	"react-golang/internal/config"
)

func TestRequestIDIsEchoedAndQuotedInErrors(t *testing.T) {
	a := newApp(t)
	r := a.do("GET", "/api/auth/me", nil, request{header: map[string]string{"X-Request-Id": "edge-123"}})
	if r.header.Get("X-Request-Id") != "edge-123" || r.str("requestId") != "edge-123" {
		t.Fatalf("request id not propagated: %v %s", r.header, r.raw)
	}
	// An unsafe incoming id is replaced, never logged as is.
	r = a.do("GET", "/api/health", nil, request{header: map[string]string{"X-Request-Id": "bad id\twith spaces"}})
	if got := r.header.Get("X-Request-Id"); got == "" || strings.Contains(got, " ") {
		t.Fatalf("unsafe id kept: %q", got)
	}
}

func TestLoginIsRateLimitedPerClient(t *testing.T) {
	a := newApp(t)
	for range 5 {
		a.login(uniqueEmail("rl"), password)
	}
	r := a.login(uniqueEmail("rl"), password)
	expectStatus(t, r, http.StatusTooManyRequests)
	if r.header.Get("Retry-After") == "" {
		t.Fatal("no Retry-After")
	}
}

func TestMetricsNeedTheTokenWhenConfigured(t *testing.T) {
	a := newApp(t, func(c *config.Config) { c.MetricsToken = "metrics-token-metrics-token" })
	a.do("GET", "/api/health", nil)
	expectStatus(t, a.do("GET", "/api/metrics", nil), http.StatusUnauthorized)
	r := a.do("GET", "/api/metrics", nil, request{header: map[string]string{"Authorization": "Bearer metrics-token-metrics-token"}})
	expectStatus(t, r, http.StatusOK)
	// Latency is recorded by route template, never by raw URL.
	a.do("DELETE", "/api/users/0193f0c2-4e9b-7d4c-8f53-1b7f3c2d9e10", nil)
	r = a.do("GET", "/api/metrics", nil, request{header: map[string]string{"Authorization": "Bearer metrics-token-metrics-token"}})
	body := string(r.raw)
	if !strings.Contains(body, `route="/api/users/{id}"`) || strings.Contains(body, "0193f0c2") {
		t.Fatal("metrics must use route templates")
	}
}

func TestReadinessFailsWhileDraining(t *testing.T) {
	a := newApp(t)
	expectStatus(t, a.do("GET", "/api/health/ready", nil), http.StatusOK)
	a.Lifecycle.BeginDraining()
	r := a.do("GET", "/api/health/ready", nil)
	expectStatus(t, r, http.StatusServiceUnavailable)
	if r.str("status") != "draining" {
		t.Fatalf("draining response: %v %s", r.header, r.raw)
	}
	expectStatus(t, a.do("GET", "/api/health", nil), http.StatusOK)
}

func TestUnknownRoutesUseTheErrorShape(t *testing.T) {
	a := newApp(t)
	r := a.do("GET", "/api/nope", nil)
	expectStatus(t, r, http.StatusNotFound)
	if r.str("requestId") == "" || r.str("message") == "" {
		t.Fatalf("404 body: %s", r.raw)
	}
}

// Text Postgres cannot store (NUL, invalid UTF-8) is bad input: 400, not a
// logged 500, and a crafted User-Agent header must not break login.
func TestUnstorableTextIsABadRequest(t *testing.T) {
	a := newApp(t)
	r := a.do("POST", "/api/auth/register", map[string]string{"email": uniqueEmail("nul"), "password": password, "name": "a\x00b"})
	expectStatus(t, r, http.StatusBadRequest)
	expectStatus(t, a.do("GET", "/api/users?search=a%00b", nil, request{token: a.admin().token}), http.StatusBadRequest)

	s := a.register("ua")
	r = a.do("POST", "/api/auth/login", map[string]string{"email": s.email, "password": password},
		request{header: map[string]string{"User-Agent": "agent \xff\xfe"}})
	expectStatus(t, r, http.StatusOK)
}
