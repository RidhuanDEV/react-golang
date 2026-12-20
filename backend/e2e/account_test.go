package e2e

import (
	"context"
	"net/http"
	"testing"
	"time"

	"react-golang/internal/auth"
)

func TestRepeatedFailedLoginsLockTheAccount(t *testing.T) {
	a := newApp(t, trustOneProxy)
	s := a.register("lock")
	for range 5 {
		expectStatus(t, a.loginFromNewIP(s.email, "WrongPassword1!"), http.StatusUnauthorized)
	}
	// Locked (each guess came from another IP, so this is the per-account
	// rule, not the per-IP limit): even the right password fails, with the same message.
	locked := a.loginFromNewIP(s.email, password)
	expectStatus(t, locked, http.StatusUnauthorized)
	if locked.str("message") != "Email atau password tidak valid" {
		t.Fatalf("lock must not be revealed: %s", locked.raw)
	}
	// The lock expires.
	if _, err := pool.Exec(context.Background(), `UPDATE users SET locked_until = now() - interval '1 second' WHERE id = $1`, s.id); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, a.loginFromNewIP(s.email, password), http.StatusOK)
}

func TestSuccessfulLoginResetsTheFailureCount(t *testing.T) {
	a := newApp(t, trustOneProxy)
	s := a.register("reset-count")
	for range 4 {
		a.loginFromNewIP(s.email, "WrongPassword1!")
	}
	expectStatus(t, a.loginFromNewIP(s.email, password), http.StatusOK)
	for range 4 {
		a.loginFromNewIP(s.email, "WrongPassword1!")
	}
	expectStatus(t, a.loginFromNewIP(s.email, password), http.StatusOK)
}

func TestPasswordResetFlow(t *testing.T) {
	a := newApp(t, trustOneProxy)
	s := a.register("pwreset")
	for range 5 {
		a.loginFromNewIP(s.email, "WrongPassword1!") // locked
	}

	r := a.do("POST", "/api/auth/password/forgot", map[string]string{"email": s.email})
	expectStatus(t, r, http.StatusAccepted)
	token := lastEmailToken(t, s.email, subjectReset)
	if token == "" {
		t.Fatal("reset email not queued")
	}

	const newPassword = "NewPassword456!"
	expectStatus(t, a.do("POST", "/api/auth/password/reset", map[string]string{"token": token, "password": newPassword}), http.StatusOK)

	// Single use.
	again := a.do("POST", "/api/auth/password/reset", map[string]string{"token": token, "password": "Another789!"})
	expectStatus(t, again, http.StatusBadRequest)

	// Every old session is signed out; the account is unlocked and verified.
	expectStatus(t, a.do("POST", "/api/auth/refresh", nil, request{refresh: s.refresh}), http.StatusUnauthorized)
	expectStatus(t, a.loginFromNewIP(s.email, password), http.StatusUnauthorized)
	login := a.loginFromNewIP(s.email, newPassword)
	expectStatus(t, login, http.StatusOK)
	if login.get("user", "emailVerifiedAt") == nil {
		t.Error("opening the reset link proves the address: it must be verified")
	}
	if n := auditCount(t, "PASSWORD_RESET", s.id); n != 1 {
		t.Errorf("audit entries: %d", n)
	}
}

func TestForgotPasswordAnswersTheSameForUnknownEmails(t *testing.T) {
	a := newApp(t)
	s := a.register("forgot")
	known := a.do("POST", "/api/auth/password/forgot", map[string]string{"email": s.email})
	unknownEmail := uniqueEmail("ghost")
	unknown := a.do("POST", "/api/auth/password/forgot", map[string]string{"email": unknownEmail})
	expectStatus(t, known, http.StatusAccepted)
	expectStatus(t, unknown, http.StatusAccepted)
	if known.str("message") != unknown.str("message") {
		t.Fatal("answers differ")
	}
	if lastEmailToken(t, unknownEmail, subjectReset) != "" {
		t.Fatal("no email may be sent to an unknown address")
	}
}

func TestOnlyTheNewestResetLinkWorks(t *testing.T) {
	a := newApp(t)
	s := a.register("newest")
	a.do("POST", "/api/auth/password/forgot", map[string]string{"email": s.email})
	first := lastEmailToken(t, s.email, subjectReset)
	a.do("POST", "/api/auth/password/forgot", map[string]string{"email": s.email})
	second := lastEmailToken(t, s.email, subjectReset)
	expectStatus(t, a.do("POST", "/api/auth/password/reset", map[string]string{"token": first, "password": "NewPassword456!"}), http.StatusBadRequest)
	expectStatus(t, a.do("POST", "/api/auth/password/reset", map[string]string{"token": second, "password": "NewPassword456!"}), http.StatusOK)
}

func TestExpiredResetLinkIsRefused(t *testing.T) {
	a := newApp(t)
	s := a.register("expiredlink")
	a.do("POST", "/api/auth/password/forgot", map[string]string{"email": s.email})
	token := lastEmailToken(t, s.email, subjectReset)
	if _, err := pool.Exec(context.Background(),
		`UPDATE user_tokens SET expires_at = now() - interval '1 second' WHERE token_hash = $1`, auth.HashToken(token)); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, a.do("POST", "/api/auth/password/reset", map[string]string{"token": token, "password": "NewPassword456!"}), http.StatusBadRequest)
}

func TestEmailVerification(t *testing.T) {
	a := newApp(t)
	s := a.register("verify")
	token := lastEmailToken(t, s.email, subjectVerify)
	expectStatus(t, a.do("POST", "/api/auth/email/verify", map[string]string{"token": token}), http.StatusOK)
	me := a.do("GET", "/api/auth/me", nil, request{token: s.token})
	if me.get("emailVerifiedAt") == nil {
		t.Fatal("not verified")
	}
	expectStatus(t, a.do("POST", "/api/auth/email/verify", map[string]string{"token": token}), http.StatusBadRequest)
	resend := a.do("POST", "/api/auth/email/verify/resend", nil, request{token: s.token})
	expectStatus(t, resend, http.StatusBadRequest)
}

func TestTokenCleanupPurgesOnlyLongExpiredCredentials(t *testing.T) {
	a := newApp(t)
	s := a.register("cleanup")
	ctx := context.Background()
	// One session expired 31 days ago, one still valid.
	old := a.login(s.email, password).refreshCookie()
	if _, err := pool.Exec(ctx, `UPDATE refresh_tokens SET expires_at = now() - interval '31 days' WHERE token_hash = $1`, auth.HashToken(old)); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.PurgeExpired(ctx, pool, time.Now()); err != nil {
		t.Fatal(err)
	}
	var oldLeft, currentLeft bool
	_ = pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM refresh_tokens WHERE token_hash = $1)`, auth.HashToken(old)).Scan(&oldLeft)
	_ = pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM refresh_tokens WHERE token_hash = $1)`, auth.HashToken(s.refresh)).Scan(&currentLeft)
	if oldLeft || !currentLeft {
		t.Fatalf("old purged: %v, current kept: %v", !oldLeft, currentLeft)
	}
	var userLeft bool
	_ = pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, s.id).Scan(&userLeft)
	if !userLeft {
		t.Fatal("cleanup must never touch users")
	}
}

func auditCount(t *testing.T, action, targetID string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM audit_logs WHERE action = $1 AND target_id = $2`, action, targetID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
