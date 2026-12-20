// Package e2e tests the API end to end: real HTTP handler, real Postgres
// (TEST_DATABASE_URL, a database whose name ends in _test; its public schema
// is dropped and migrated once per run). All endpoint rules live here, in one
// package, so runs never race on the shared database.
package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"react-golang/internal/app"
	"react-golang/internal/auth"
	"react-golang/internal/config"
	"react-golang/internal/platform/database"
	"react-golang/migrations"
)

const defaultTestDatabaseURL = "postgresql://postgres:postgres@localhost:5432/react_golang_test"

var pool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx := context.Background()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = defaultTestDatabaseURL
	}
	if err := resetDatabase(ctx, dbURL); err != nil {
		fmt.Fprintln(os.Stderr, "e2e setup:", err)
		return 1
	}
	var err error
	pool, err = database.Connect(ctx, dbURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e setup:", err)
		return 1
	}
	defer pool.Close()
	if err := migrations.Up(ctx, pool); err != nil {
		fmt.Fprintln(os.Stderr, "e2e setup:", err)
		return 1
	}
	auth.BcryptCost = bcrypt.MinCost
	return m.Run()
}

// resetDatabase creates the test database if needed and empties it. It
// refuses any database whose name does not end in _test.
func resetDatabase(ctx context.Context, dbURL string) error {
	u, err := url.Parse(dbURL)
	if err != nil {
		return err
	}
	name := strings.TrimPrefix(u.Path, "/")
	if !strings.HasSuffix(name, "_test") {
		return fmt.Errorf("refusing to reset %q: TEST_DATABASE_URL must point at a database whose name ends in _test", name)
	}
	admin := *u
	admin.Path = "/postgres"
	conn, err := pgx.Connect(ctx, admin.String())
	if err != nil {
		return err
	}
	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		if _, err := conn.Exec(ctx, `CREATE DATABASE `+pgx.Identifier{name}.Sanitize()); err != nil {
			return err
		}
	}
	_ = conn.Close(ctx)

	conn, err = pgx.Connect(ctx, dbURL)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(ctx) }()
	_, err = conn.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`)
	return err
}

// testConfig is a valid development config; override fields per test.
func testConfig(t *testing.T) config.Config {
	t.Helper()
	cfg, err := config.Parse(func(key string) string {
		return map[string]string{
			"DATABASE_URL":   "postgresql://unused:unused@localhost:5432/unused",
			"JWT_SECRET":     "e2e-secret-e2e-secret-e2e-secret-e2e",
			"RATE_LIMIT_MAX": "100000",
			"APP_URL":        "http://app.test",
		}[key]
	})
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// testApp is one app instance (fresh rate limits, metrics and lifecycle).
type testApp struct {
	*app.App
	server *httptest.Server
	t      *testing.T
}

func newApp(t *testing.T, configure ...func(*config.Config)) *testApp {
	t.Helper()
	cfg := testConfig(t)
	for _, f := range configure {
		f(&cfg)
	}
	a, err := app.New(cfg, slog.New(slog.DiscardHandler), pool, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(a.Handler)
	t.Cleanup(server.Close)
	return &testApp{App: a, server: server, t: t}
}

type response struct {
	status  int
	header  http.Header
	body    map[string]any
	raw     []byte
	cookies []*http.Cookie
}

func (r response) str(path ...string) string {
	v := r.get(path...)
	s, _ := v.(string)
	return s
}

func (r response) get(path ...string) any {
	var v any = r.body
	for _, key := range path {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[key]
	}
	return v
}

func (r response) list(key string) []any {
	l, _ := r.body[key].([]any)
	return l
}

func (r response) refreshCookie() string {
	for _, c := range r.cookies {
		if c.Name == auth.CookieName {
			return c.Value
		}
	}
	return ""
}

type request struct {
	token   string
	refresh string
	header  map[string]string
}

func (a *testApp) do(method, path string, body any, opts ...request) response {
	a.t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			a.t.Fatal(err)
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, a.server.URL+path, reader)
	if err != nil {
		a.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, o := range opts {
		if o.token != "" {
			req.Header.Set("Authorization", "Bearer "+o.token)
		}
		if o.refresh != "" {
			req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: o.refresh})
		}
		for k, v := range o.header {
			req.Header.Set(k, v)
		}
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	out := response{status: res.StatusCode, header: res.Header, raw: raw, cookies: res.Cookies()}
	_ = json.Unmarshal(raw, &out.body)
	return out
}

func expectStatus(t *testing.T, r response, want int) {
	t.Helper()
	if r.status != want {
		t.Fatalf("status %d, want %d: %s", r.status, want, r.raw)
	}
}

var emailCounter atomic.Int64

// uniqueEmail keeps tests independent without cleaning the database.
func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s-%d-%d@example.com", prefix, time.Now().UnixNano(), emailCounter.Add(1))
}

type session struct {
	id, email, token, refresh string
}

const password = "Password123!"

func (a *testApp) register(prefix string) session {
	a.t.Helper()
	email := uniqueEmail(prefix)
	r := a.do("POST", "/api/auth/register", map[string]string{"email": email, "password": password, "name": "Test " + prefix})
	expectStatus(a.t, r, http.StatusCreated)
	return session{id: r.str("user", "id"), email: email, token: r.str("accessToken"), refresh: r.refreshCookie()}
}

func (a *testApp) admin() session {
	a.t.Helper()
	s := a.register("admin")
	if _, err := pool.Exec(context.Background(), `UPDATE users SET role = 'ADMIN' WHERE id = $1`, s.id); err != nil {
		a.t.Fatal(err)
	}
	return s
}

func (a *testApp) login(email, pw string) response {
	return a.do("POST", "/api/auth/login", map[string]string{"email": email, "password": pw})
}

var ipCounter atomic.Int64

// loginFromNewIP logs in from a fresh client address (the app must trust one
// proxy hop), so per-IP rate limits do not interfere with per-account rules.
func (a *testApp) loginFromNewIP(email, pw string) response {
	n := ipCounter.Add(1)
	ip := fmt.Sprintf("10.%d.%d.%d", n>>16&255, n>>8&255, n&255)
	return a.do("POST", "/api/auth/login", map[string]string{"email": email, "password": pw},
		request{header: map[string]string{"X-Forwarded-For": ip}})
}

func trustOneProxy(c *config.Config) { c.TrustProxyHops = 1 }

var tokenInLink = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)

// lastEmailToken reads the newest queued email to `to` (the job queue is a
// Postgres table) and returns the token in its link, or "" if none.
func lastEmailToken(t *testing.T, to, subject string) string {
	t.Helper()
	var text string
	err := pool.QueryRow(context.Background(), `
		SELECT args->>'text' FROM river_job
		WHERE kind = 'send_email' AND args->>'to' = $1 AND args->>'subject' = $2
		ORDER BY id DESC LIMIT 1`, to, subject).Scan(&text)
	if errors.Is(err, pgx.ErrNoRows) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	m := tokenInLink.FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("no token link in email: %q", text)
	}
	return m[1]
}

const (
	subjectReset  = "Reset password akun Anda"
	subjectVerify = "Verifikasi email Anda"
)
