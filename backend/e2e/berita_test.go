package e2e

import (
	"net/http"
	"net/url"
	"testing"
)

func (a *testApp) createBerita(s session, title string, published bool) response {
	a.t.Helper()
	r := a.do("POST", "/api/berita", map[string]any{
		"title": title, "content": "Isi berita", "category": "Teknologi", "isPublished": published,
	}, request{token: s.token})
	expectStatus(a.t, r, http.StatusCreated)
	return r
}

func ids(r response) map[string]bool {
	out := map[string]bool{}
	for _, item := range r.list("data") {
		out[item.(map[string]any)["id"].(string)] = true
	}
	return out
}

func TestBeritaVisibility(t *testing.T) {
	a := newApp(t)
	author, other, admin := a.register("author"), a.register("other"), a.admin()
	title := "Draf " + uniqueEmail("v")
	draft := a.createBerita(author, title, false)
	id := draft.str("id")
	search := "/api/berita?limit=100&search=" + url.QueryEscape(title)

	// Anonymous and other users: drafts are invisible, by list, id and slug.
	for _, opts := range [][]request{nil, {{token: other.token}}} {
		if ids(a.do("GET", search, nil, opts...))[id] {
			t.Fatal("draft listed to a non-author")
		}
		expectStatus(t, a.do("GET", "/api/berita/"+id, nil, opts...), http.StatusNotFound)
		expectStatus(t, a.do("GET", "/api/berita/slug/"+draft.str("slug"), nil, opts...), http.StatusNotFound)
	}
	// The author and ADMIN see it.
	for _, s := range []session{author, admin} {
		if !ids(a.do("GET", search, nil, request{token: s.token}))[id] {
			t.Fatal("draft hidden from its author or an admin")
		}
		expectStatus(t, a.do("GET", "/api/berita/"+id, nil, request{token: s.token}), http.StatusOK)
	}
	// Public responses never include the author's email.
	if draft.get("author", "email") != nil {
		t.Fatal("author email leaked")
	}
	// An invalid token on a public route is still rejected.
	expectStatus(t, a.do("GET", search, nil, request{token: "bad"}), http.StatusUnauthorized)
}

func TestOnlyTheAuthorOrAdminCanChangeABerita(t *testing.T) {
	a := newApp(t)
	author, other, admin := a.register("owner"), a.register("intruder"), a.admin()
	id := a.createBerita(author, "Milik "+uniqueEmail("o"), true).str("id")

	expectStatus(t, a.do("PATCH", "/api/berita/"+id, map[string]any{"title": "Diretas"}, request{token: other.token}), http.StatusForbidden)
	expectStatus(t, a.do("DELETE", "/api/berita/"+id, nil, request{token: other.token}), http.StatusForbidden)
	expectStatus(t, a.do("PATCH", "/api/berita/"+id, map[string]any{"isPublished": false}, request{token: author.token}), http.StatusOK)
	expectStatus(t, a.do("PATCH", "/api/berita/"+id, map[string]any{"category": "Sains"}, request{token: admin.token}), http.StatusOK)
	expectStatus(t, a.do("PATCH", "/api/berita/"+id, map[string]any{"title": "   "}, request{token: author.token}), http.StatusBadRequest)
}

func TestDeletedBeritaGoesToTrashAndCanBeRestored(t *testing.T) {
	a := newApp(t)
	author, admin := a.register("trash"), a.admin()
	title := "Sampah " + uniqueEmail("t")
	created := a.createBerita(author, title, true)
	id, slug := created.str("id"), created.str("slug")

	expectStatus(t, a.do("DELETE", "/api/berita/"+id, nil, request{token: author.token}), http.StatusOK)
	expectStatus(t, a.do("GET", "/api/berita/"+id, nil, request{token: admin.token}), http.StatusNotFound)
	expectStatus(t, a.do("DELETE", "/api/berita/"+id, nil, request{token: author.token}), http.StatusNotFound)

	// The slug stays reserved: a new berita with the same title gets a suffix.
	if again := a.createBerita(author, title, true).str("slug"); again != slug+"-1" {
		t.Fatalf("slug reused: %q (deleted had %q)", again, slug)
	}

	expectStatus(t, a.do("GET", "/api/berita/deleted", nil, request{token: author.token}), http.StatusForbidden)
	trash := a.do("GET", "/api/berita/deleted?limit=100", nil, request{token: admin.token})
	expectStatus(t, trash, http.StatusOK)
	if !ids(trash)[id] {
		t.Fatal("deleted berita missing from the trash")
	}

	expectStatus(t, a.do("PATCH", "/api/berita/"+id+"/restore", nil, request{token: author.token}), http.StatusForbidden)
	restored := a.do("PATCH", "/api/berita/"+id+"/restore", nil, request{token: admin.token})
	expectStatus(t, restored, http.StatusOK)
	if restored.str("slug") != slug {
		t.Fatal("restore changed the slug")
	}
	expectStatus(t, a.do("GET", "/api/berita/"+id, nil), http.StatusOK)
	if auditCount(t, "BERITA_DELETED", id) != 1 || auditCount(t, "BERITA_RESTORED", id) != 1 {
		t.Fatal("delete/restore not audited")
	}
}

func TestSlugsAreAsciiAndUnique(t *testing.T) {
	a := newApp(t)
	s := a.register("slug")
	base := uniqueEmail("x")
	first := a.createBerita(s, "Café Über "+base, true).str("slug")
	second := a.createBerita(s, "Café Über "+base, true).str("slug")
	if first == second || second != first+"-1" {
		t.Fatalf("slugs %q, %q", first, second)
	}
	if first[:10] != "cafe-uber-" {
		t.Fatalf("accents not stripped: %q", first)
	}
}
