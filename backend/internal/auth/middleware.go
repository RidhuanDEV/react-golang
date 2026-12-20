package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"react-golang/internal/platform/httpx"
)

// Roles. A role change takes effect on the next request (the guard reads it
// from the database), not when the access token expires.
const (
	RoleUser  = "USER"
	RoleAdmin = "ADMIN"
)

// User is the authenticated caller.
type User struct {
	ID    string
	Email string
	Role  string
}

func (u User) IsAdmin() bool { return u.Role == RoleAdmin }

type userKey struct{}

// UserFrom returns the caller set by Require or Optional.
func UserFrom(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userKey{}).(User)
	return u, ok
}

// Guard authenticates requests. Hiding a button in React is UX; this is the security.
type Guard struct {
	api  huma.API
	jwt  *JWT
	pool *pgxpool.Pool
}

func NewGuard(api huma.API, jwt *JWT, pool *pgxpool.Pool) *Guard {
	return &Guard{api: api, jwt: jwt, pool: pool}
}

// Require needs a valid Bearer token whose user still exists and is not soft
// deleted, so deleting an account cuts it off at once.
func (g *Guard) Require(ctx huma.Context, next func(huma.Context)) {
	g.authenticate(ctx, next, true)
}

// Optional attaches the user when a valid token is sent and lets anonymous
// requests through. An invalid or expired token is still rejected with 401.
func (g *Guard) Optional(ctx huma.Context, next func(huma.Context)) {
	g.authenticate(ctx, next, false)
}

// Admin must run after Require.
func (g *Guard) Admin(ctx huma.Context, next func(huma.Context)) {
	if u, ok := UserFrom(ctx.Context()); !ok || !u.IsAdmin() {
		_ = huma.WriteErr(g.api, ctx, http.StatusForbidden, "Anda tidak memiliki hak akses untuk aksi ini")
		return
	}
	next(ctx)
}

// Authenticated and AdminOnly are the middleware lists for huma.Operation.
func (g *Guard) Authenticated() huma.Middlewares { return huma.Middlewares{g.Require} }
func (g *Guard) AdminOnly() huma.Middlewares     { return huma.Middlewares{g.Require, g.Admin} }
func (g *Guard) MaybeAuthenticated() huma.Middlewares {
	return huma.Middlewares{g.Optional}
}

func (g *Guard) authenticate(ctx huma.Context, next func(huma.Context), required bool) {
	scheme, token, found := strings.Cut(ctx.Header("Authorization"), " ")
	if !found || scheme != "Bearer" || token == "" {
		if required {
			_ = huma.WriteErr(g.api, ctx, http.StatusUnauthorized, "Token autentikasi tidak ditemukan")
			return
		}
		next(ctx)
		return
	}
	userID, err := g.jwt.Verify(token)
	if err != nil {
		_ = huma.WriteErr(g.api, ctx, http.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa")
		return
	}
	var u User
	err = g.pool.QueryRow(ctx.Context(),
		`SELECT id, email, role FROM users WHERE id = $1 AND deleted_at IS NULL`, userID,
	).Scan(&u.ID, &u.Email, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = huma.WriteErr(g.api, ctx, http.StatusUnauthorized, "Akun tidak ditemukan atau sudah dinonaktifkan")
		return
	}
	if err != nil {
		_ = huma.WriteErr(g.api, ctx, http.StatusInternalServerError, "load user", err)
		return
	}
	next(huma.WithValue(ctx, userKey{}, u))
}

// Security documents the bearer requirement on an operation.
var Security = []map[string][]string{{httpx.BearerAuth: {}}}

// OptionalSecurity documents "token optional" (anonymous or bearer).
var OptionalSecurity = []map[string][]string{{}, {httpx.BearerAuth: {}}}
