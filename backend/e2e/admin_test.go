package e2e

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestUserAdministrationIsAdminOnly(t *testing.T) {
	a := newApp(t)
	user := a.register("plain")
	for _, r := range []response{
		a.do("GET", "/api/users", nil, request{token: user.token}),
		a.do("DELETE", "/api/users/"+user.id, nil, request{token: user.token}),
		a.do("GET", "/api/audit-logs", nil, request{token: user.token}),
	} {
		expectStatus(t, r, http.StatusForbidden)
	}
}

func TestSoftDeletedUserIsCutOffAndCanBeRestored(t *testing.T) {
	a := newApp(t)
	admin := a.admin()
	victim := a.register("victim")

	r := a.do("DELETE", "/api/users/"+victim.id, nil, request{token: admin.token})
	expectStatus(t, r, http.StatusOK)
	if r.get("deletedAt") == nil {
		t.Fatal("deletedAt not set")
	}

	// Access token, refresh session and password all stop working at once.
	expectStatus(t, a.do("GET", "/api/auth/me", nil, request{token: victim.token}), http.StatusUnauthorized)
	expectStatus(t, a.do("POST", "/api/auth/refresh", nil, request{refresh: victim.refresh}), http.StatusUnauthorized)
	expectStatus(t, a.login(victim.email, password), http.StatusUnauthorized)
	// The email stays reserved.
	expectStatus(t, a.do("POST", "/api/auth/register", map[string]string{"email": victim.email, "password": password, "name": "Again"}), http.StatusConflict)

	// The row is kept and listed as deleted.
	deleted := a.do("GET", "/api/users?status=deleted&search="+victim.email, nil, request{token: admin.token})
	expectStatus(t, deleted, http.StatusOK)
	if len(deleted.list("data")) != 1 {
		t.Fatalf("deleted user not listed: %s", deleted.raw)
	}
	active := a.do("GET", "/api/users?search="+victim.email, nil, request{token: admin.token})
	if len(active.list("data")) != 0 {
		t.Fatal("deleted user listed as active")
	}

	expectStatus(t, a.do("PATCH", "/api/users/"+victim.id+"/restore", nil, request{token: admin.token}), http.StatusOK)
	expectStatus(t, a.login(victim.email, password), http.StatusOK)
	// Restoring twice: it is no longer deleted.
	expectStatus(t, a.do("PATCH", "/api/users/"+victim.id+"/restore", nil, request{token: admin.token}), http.StatusNotFound)

	logs := a.do("GET", "/api/audit-logs?targetId="+victim.id, nil, request{token: admin.token})
	expectStatus(t, logs, http.StatusOK)
	var actions []string
	for _, entry := range logs.list("data") {
		m := entry.(map[string]any)
		actions = append(actions, m["action"].(string))
		if m["actor"].(map[string]any)["id"] != admin.id {
			t.Error("audit actor is not the admin")
		}
	}
	if strings.Join(actions, ",") != "USER_RESTORED,USER_DELETED" {
		t.Fatalf("audit trail: %v", actions)
	}
}

func TestAdminCannotDeleteThemselves(t *testing.T) {
	a := newApp(t)
	admin := a.admin()
	expectStatus(t, a.do("DELETE", "/api/users/"+admin.id, nil, request{token: admin.token}), http.StatusBadRequest)
}

func TestUnknownOrMalformedIDs(t *testing.T) {
	a := newApp(t)
	admin := a.admin()
	expectStatus(t, a.do("DELETE", "/api/users/0193f0c2-4e9b-7d4c-8f53-1b7f3c2d9e10", nil, request{token: admin.token}), http.StatusNotFound)
	expectStatus(t, a.do("DELETE", "/api/users/not-a-uuid", nil, request{token: admin.token}), http.StatusBadRequest)
}

func TestPageSizeIsBounded(t *testing.T) {
	a := newApp(t)
	admin := a.admin()
	expectStatus(t, a.do("GET", "/api/users?limit=101", nil, request{token: admin.token}), http.StatusBadRequest)
}

// The database itself refuses hard deletes of business rows and any change to
// the audit log (defense in depth against a bug or a manual query).
func TestDatabaseRefusesHardDeletesAndAuditChanges(t *testing.T) {
	a := newApp(t)
	s := a.register("hard")
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, s.id); err == nil {
		t.Fatal("DELETE FROM users succeeded")
	}
	admin := a.admin()
	a.do("DELETE", "/api/users/"+s.id, nil, request{token: admin.token})
	if _, err := pool.Exec(ctx, `UPDATE audit_logs SET action = 'USER_RESTORED' WHERE target_id = $1`, s.id); err == nil {
		t.Fatal("audit log was modified")
	}
	if _, err := pool.Exec(ctx, `DELETE FROM audit_logs WHERE target_id = $1`, s.id); err == nil {
		t.Fatal("audit log row was deleted")
	}
}
