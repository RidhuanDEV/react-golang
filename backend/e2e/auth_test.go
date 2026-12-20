package e2e

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"react-golang/internal/config"
)

func TestRegisterStartsSessionAndQueuesVerification(t *testing.T) {
	a := newApp(t)
	s := a.register("reg")
	if s.token == "" || s.refresh == "" {
		t.Fatal("register must return an access token and set the refresh cookie")
	}
	me := a.do("GET", "/api/auth/me", nil, request{token: s.token})
	expectStatus(t, me, http.StatusOK)
	if me.str("email") != s.email || me.get("emailVerifiedAt") != nil || me.get("password") != nil {
		t.Fatalf("unexpected profile: %s", me.raw)
	}
	if lastEmailToken(t, s.email, subjectVerify) == "" {
		t.Fatal("verification email not queued")
	}
}

func TestEmailIsUniqueCaseInsensitively(t *testing.T) {
	a := newApp(t)
	s := a.register("dup")
	r := a.do("POST", "/api/auth/register", map[string]string{"email": "  " + strings.ToUpper(s.email), "password": password, "name": "Dup"})
	expectStatus(t, r, http.StatusConflict)
}

func TestLoginDoesNotRevealWhetherAnAccountExists(t *testing.T) {
	a := newApp(t)
	s := a.register("enum")
	wrong := a.login(s.email, "WrongPassword1!")
	unknown := a.login(uniqueEmail("nobody"), password)
	expectStatus(t, wrong, http.StatusUnauthorized)
	expectStatus(t, unknown, http.StatusUnauthorized)
	if wrong.str("message") != unknown.str("message") {
		t.Fatalf("different messages: %q vs %q", wrong.str("message"), unknown.str("message"))
	}
}

func TestValidationErrorsAreListedPerField(t *testing.T) {
	a := newApp(t)
	r := a.do("POST", "/api/auth/register", map[string]any{
		"email": "not-an-email", "password": strings.Repeat("é", 40), "name": "   ", "role": "ADMIN",
	})
	expectStatus(t, r, http.StatusBadRequest)
	messages := strings.Join(toStrings(r.list("message")), " | ")
	for _, want := range []string{"email:", "password: maksimal 72 byte", "name: tidak boleh kosong", "role: properti tidak dikenal"} {
		if !strings.Contains(messages, want) {
			t.Errorf("missing %q in %q", want, messages)
		}
	}
	if r.str("requestId") == "" || r.str("error") != "Bad Request" {
		t.Errorf("error body shape: %s", r.raw)
	}
}

func TestProtectedRoutesNeedAValidToken(t *testing.T) {
	a := newApp(t)
	expectStatus(t, a.do("GET", "/api/auth/me", nil), http.StatusUnauthorized)
	expectStatus(t, a.do("GET", "/api/auth/me", nil, request{token: "not.a.jwt"}), http.StatusUnauthorized)

	// A token signed with another secret is rejected.
	other := newApp(t, func(c *config.Config) { c.JWTSecret = "another-secret-another-secret-another" })
	s := other.register("forged")
	expectStatus(t, a.do("GET", "/api/auth/me", nil, request{token: s.token}), http.StatusUnauthorized)
}

func TestRefreshRotatesTheCookie(t *testing.T) {
	a := newApp(t)
	s := a.register("rotate")
	r := a.do("POST", "/api/auth/refresh", nil, request{refresh: s.refresh})
	expectStatus(t, r, http.StatusOK)
	next := r.refreshCookie()
	if next == "" || next == s.refresh || r.str("accessToken") == "" {
		t.Fatalf("refresh did not rotate: %s", r.raw)
	}
	// Two tabs refreshing at once: the old token inside the grace window is
	// refused but does not revoke the family.
	expectStatus(t, a.do("POST", "/api/auth/refresh", nil, request{refresh: s.refresh}), http.StatusUnauthorized)
	expectStatus(t, a.do("POST", "/api/auth/refresh", nil, request{refresh: next}), http.StatusOK)
}

func TestReusingARotatedTokenRevokesTheFamily(t *testing.T) {
	a := newApp(t)
	s := a.register("reuse")
	r := a.do("POST", "/api/auth/refresh", nil, request{refresh: s.refresh})
	expectStatus(t, r, http.StatusOK)
	stolen, current := s.refresh, r.refreshCookie()

	// The rotated token resurfaces after the grace window: treat as theft.
	ageRevocation(t, stolen, time.Minute)
	reuse := a.do("POST", "/api/auth/refresh", nil, request{refresh: stolen})
	expectStatus(t, reuse, http.StatusUnauthorized)
	if c := findCookie(reuse, "refresh_token"); c == nil || c.MaxAge >= 0 {
		t.Error("a failed refresh must clear the cookie")
	}
	expectStatus(t, a.do("POST", "/api/auth/refresh", nil, request{refresh: current}), http.StatusUnauthorized)
}

func TestLogoutRevokesTheSession(t *testing.T) {
	a := newApp(t)
	s := a.register("logout")
	expectStatus(t, a.do("POST", "/api/auth/logout", nil, request{refresh: s.refresh}), http.StatusOK)
	expectStatus(t, a.do("POST", "/api/auth/refresh", nil, request{refresh: s.refresh}), http.StatusUnauthorized)
}

func TestExpiredSessionCannotRefresh(t *testing.T) {
	a := newApp(t)
	s := a.register("expired")
	if _, err := pool.Exec(context.Background(),
		`UPDATE refresh_tokens SET expires_at = now() - interval '1 second' WHERE user_id = $1`, s.id); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, a.do("POST", "/api/auth/refresh", nil, request{refresh: s.refresh}), http.StatusUnauthorized)
}

func ageRevocation(t *testing.T, token string, by time.Duration) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`UPDATE refresh_tokens SET revoked_at = revoked_at - make_interval(secs => $2) WHERE token_hash = encode(sha256($1::bytea), 'hex')`,
		token, by.Seconds())
	if err != nil {
		t.Fatal(err)
	}
}

func findCookie(r response, name string) *http.Cookie {
	for _, c := range r.cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func toStrings(values []any) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		s, _ := v.(string)
		out = append(out, s)
	}
	return out
}
