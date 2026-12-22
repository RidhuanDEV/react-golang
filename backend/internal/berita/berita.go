// Package berita is the sample news domain (removable with
// `node scripts/init-template.mjs --remove-example`). It shows public
// visibility, ownership, drafts, slugs, soft delete with an ADMIN trash and
// restore, and audit entries.
package berita

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/unicode/norm"

	"react-golang/internal/audit"
	"react-golang/internal/auth"
	"react-golang/internal/platform/database"
	"react-golang/internal/platform/httpx"
	"react-golang/internal/platform/pagination"
)

const (
	maxSlugLength = 80
	fallbackSlug  = "berita"
)

// BeritaAuthorSummary deliberately has no email: berita responses are public.
type BeritaAuthorSummary struct {
	ID   string `json:"id" format:"uuid"`
	Name string `json:"name" example:"Jane Editor"`
}

type BeritaItemResponse struct {
	ID          string              `json:"id" format:"uuid"`
	Title       string              `json:"title" example:"Judul Berita"`
	Slug        string              `json:"slug" example:"judul-berita"`
	Content     string              `json:"content"`
	Category    string              `json:"category" example:"Teknologi"`
	IsPublished bool                `json:"isPublished"`
	CreatedAt   time.Time           `json:"createdAt"`
	UpdatedAt   time.Time           `json:"updatedAt"`
	Author      BeritaAuthorSummary `json:"author"`
}

type DeletedBeritaItemResponse struct {
	BeritaItemResponse
	DeletedAt *time.Time `json:"deletedAt" nullable:"true"`
}

type BeritaActionMessageResponse struct {
	Message string `json:"message" example:"Berita berhasil dihapus"`
	ID      string `json:"id" format:"uuid"`
}

type CreateBeritaRequest struct {
	Title       string `json:"title" minLength:"1" maxLength:"200" example:"Judul Berita"`
	Content     string `json:"content" minLength:"1" maxLength:"50000"`
	Category    string `json:"category" minLength:"1" maxLength:"50" example:"Teknologi"`
	IsPublished bool   `json:"isPublished,omitempty" default:"false"`
}

type UpdateBeritaRequest struct {
	Title       *string `json:"title,omitempty" minLength:"1" maxLength:"200"`
	Content     *string `json:"content,omitempty" minLength:"1" maxLength:"50000"`
	Category    *string `json:"category,omitempty" minLength:"1" maxLength:"50"`
	IsPublished *bool   `json:"isPublished,omitempty"`
}

// blank rejects values that are only whitespace (minLength counts spaces).
func blank(location string, value *string) error {
	if value != nil && strings.TrimSpace(*value) == "" {
		return &huma.ErrorDetail{Location: location, Message: "tidak boleh kosong"}
	}
	return nil
}

type createInput struct{ Body CreateBeritaRequest }

func (in *createInput) Resolve(huma.Context) []error {
	return nonNil(blank("body.title", &in.Body.Title), blank("body.category", &in.Body.Category), blank("body.content", &in.Body.Content))
}

type updateInput struct {
	ID   string `path:"id" format:"uuid"`
	Body UpdateBeritaRequest
}

func (in *updateInput) Resolve(huma.Context) []error {
	return nonNil(blank("body.title", in.Body.Title), blank("body.category", in.Body.Category), blank("body.content", in.Body.Content))
}

func nonNil(errs ...error) []error {
	var out []error
	for _, err := range errs {
		if err != nil {
			out = append(out, err)
		}
	}
	return out
}

type listInput struct {
	pagination.Params
	Search      string `query:"search" maxLength:"100" doc:"Case-insensitive match on title or content"`
	Category    string `query:"category" maxLength:"50" example:"Teknologi"`
	IsPublished string `query:"isPublished" enum:"true,false"`
}

type idInput struct {
	ID string `path:"id" format:"uuid"`
}

type itemOutput struct{ Body BeritaItemResponse }

// Service holds the rules.
type Service struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool, now: time.Now} }

// Register adds /api/berita/*.
func Register(api huma.API, svc *Service, guard *auth.Guard) {
	tags := []string{"berita"}

	huma.Register(api, huma.Operation{
		OperationID: "createBerita", Method: http.MethodPost, Path: "/berita", Tags: tags,
		Summary:       "Create a berita (author = caller)",
		Description:   "Edge cases:\n- a title, category or content of only spaces is 400\n- a repeated title gets a numbered slug (`judul-1`); two at the same moment can be 409, retry",
		DefaultStatus: http.StatusCreated,
		Security:      auth.Security, Middlewares: guard.Authenticated(), Errors: []int{400, 401, 409},
	}, func(ctx context.Context, in *createInput) (*itemOutput, error) {
		user, _ := auth.UserFrom(ctx)
		item, err := svc.Create(ctx, in.Body, user.ID)
		return wrap(item, err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "listBerita", Method: http.MethodGet, Path: "/berita", Tags: tags,
		Summary:     "List berita",
		Description: "Anonymous: published only. With a token: plus own drafts. ADMIN: everything not deleted.\n\nEdge cases:\n- an invalid or expired token is 401, not anonymous\n- a page past the end is 200 with empty `data`",
		Security:    auth.OptionalSecurity, Middlewares: guard.MaybeAuthenticated(), Errors: []int{400, 401},
	}, func(ctx context.Context, in *listInput) (*struct {
		Body pagination.Paginated[BeritaItemResponse]
	}, error) {
		page, err := svc.List(ctx, in, viewer(ctx))
		if err != nil {
			return nil, err
		}
		return &struct {
			Body pagination.Paginated[BeritaItemResponse]
		}{page}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "listDeletedBerita", Method: http.MethodGet, Path: "/berita/deleted", Tags: tags,
		Summary:  "List soft-deleted berita (trash), ADMIN only",
		Security: auth.Security, Middlewares: guard.AdminOnly(), Errors: []int{400, 401, 403},
	}, func(ctx context.Context, in *struct{ pagination.Params }) (*struct {
		Body pagination.Paginated[DeletedBeritaItemResponse]
	}, error) {
		page, err := svc.ListDeleted(ctx, in.Params)
		if err != nil {
			return nil, err
		}
		return &struct {
			Body pagination.Paginated[DeletedBeritaItemResponse]
		}{page}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "getBeritaBySlug", Method: http.MethodGet, Path: "/berita/slug/{slug}", Tags: tags,
		Summary:     "Get a berita by slug (same visibility as the list)",
		Description: "Edge cases:\n- someone else's draft is 404, so its existence does not leak\n- an invalid or expired token is 401, not anonymous",
		Security:    auth.OptionalSecurity, Middlewares: guard.MaybeAuthenticated(), Errors: []int{400, 401, 404},
	}, func(ctx context.Context, in *struct {
		Slug string `path:"slug" maxLength:"200"`
	}) (*itemOutput, error) {
		item, err := svc.Get(ctx, "slug", in.Slug, viewer(ctx))
		return wrap(item, err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "getBerita", Method: http.MethodGet, Path: "/berita/{id}", Tags: tags,
		Summary:     "Get a berita by id (same visibility as the list)",
		Description: "Edge cases:\n- someone else's draft is 404, so its existence does not leak\n- an id that is not a UUID is 400\n- an invalid or expired token is 401, not anonymous",
		Security:    auth.OptionalSecurity, Middlewares: guard.MaybeAuthenticated(), Errors: []int{400, 401, 404},
	}, func(ctx context.Context, in *idInput) (*itemOutput, error) {
		item, err := svc.Get(ctx, "id", in.ID, viewer(ctx))
		return wrap(item, err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "updateBerita", Method: http.MethodPatch, Path: "/berita/{id}", Tags: tags,
		Summary:     "Update a berita (author or ADMIN)",
		Description: "Edge cases:\n- a field that is omitted or null keeps its value\n- a new title also changes the slug\n- someone else's berita is 403, a deleted one 404",
		Security:    auth.Security, Middlewares: guard.Authenticated(), Errors: []int{400, 401, 403, 404, 409},
	}, func(ctx context.Context, in *updateInput) (*itemOutput, error) {
		user, _ := auth.UserFrom(ctx)
		item, err := svc.Update(ctx, in.ID, in.Body, user)
		return wrap(item, err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "restoreBerita", Method: http.MethodPatch, Path: "/berita/{id}/restore", Tags: tags,
		Summary:     "Restore a soft-deleted berita, ADMIN only",
		Description: "Edge case: a berita that is not deleted is 404.",
		Security:    auth.Security, Middlewares: guard.AdminOnly(), Errors: []int{400, 401, 403, 404},
	}, func(ctx context.Context, in *idInput) (*itemOutput, error) {
		user, _ := auth.UserFrom(ctx)
		item, err := svc.Restore(ctx, in.ID, user)
		return wrap(item, err)
	})

	huma.Register(api, huma.Operation{
		OperationID: "deleteBerita", Method: http.MethodDelete, Path: "/berita/{id}", Tags: tags,
		Summary:     "Soft delete a berita (author or ADMIN)",
		Description: "Edge cases:\n- someone else's berita is 403\n- deleting it twice is 404",
		Security:    auth.Security, Middlewares: guard.Authenticated(), Errors: []int{400, 401, 403, 404},
	}, func(ctx context.Context, in *idInput) (*struct{ Body BeritaActionMessageResponse }, error) {
		user, _ := auth.UserFrom(ctx)
		if err := svc.SoftDelete(ctx, in.ID, user); err != nil {
			return nil, err
		}
		return &struct{ Body BeritaActionMessageResponse }{BeritaActionMessageResponse{Message: "Berita berhasil dihapus", ID: in.ID}}, nil
	})
}

func wrap(item BeritaItemResponse, err error) (*itemOutput, error) {
	if err != nil {
		return nil, err
	}
	return &itemOutput{Body: item}, nil
}

func viewer(ctx context.Context) *auth.User {
	if u, ok := auth.UserFrom(ctx); ok {
		return &u
	}
	return nil
}

const itemColumns = `b.id, b.title, b.slug, b.content, b.category, b.is_published, b.created_at, b.updated_at, u.id, u.name`
const fromBerita = ` FROM berita b JOIN users u ON u.id = b.author_id `

func scanItem(row pgx.Row, extra ...any) (BeritaItemResponse, error) {
	var b BeritaItemResponse
	err := row.Scan(append([]any{&b.ID, &b.Title, &b.Slug, &b.Content, &b.Category, &b.IsPublished,
		&b.CreatedAt, &b.UpdatedAt, &b.Author.ID, &b.Author.Name}, extra...)...)
	return b, err
}

// visibleTo is the visibility rule as SQL, with its two parameters starting
// at $first: anonymous sees published only, an author also their own drafts,
// ADMIN everything. Soft-deleted rows are always excluded.
func visibleTo(first int, v *auth.User) (string, []any) {
	isAdmin, viewerID := false, ""
	if v != nil {
		isAdmin, viewerID = v.IsAdmin(), v.ID
	}
	clause := fmt.Sprintf(`b.deleted_at IS NULL AND ($%d OR b.is_published OR b.author_id = NULLIF($%d, '')::uuid)`, first, first+1)
	return clause, []any{isAdmin, viewerID}
}

func (s *Service) Create(ctx context.Context, req CreateBeritaRequest, authorID string) (BeritaItemResponse, error) {
	title := strings.TrimSpace(req.Title)
	slug, err := s.uniqueSlug(ctx, title, "")
	if err != nil {
		return BeritaItemResponse{}, err
	}
	var id string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO berita (title, slug, content, category, is_published, author_id)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		title, slug, req.Content, strings.TrimSpace(req.Category), req.IsPublished, authorID,
	).Scan(&id)
	if database.IsUniqueViolation(err) {
		// A concurrent insert took the same slug.
		return BeritaItemResponse{}, httpx.Conflict("Data sudah ada (duplikat), coba lagi")
	}
	if err != nil {
		return BeritaItemResponse{}, fmt.Errorf("insert berita: %w", err)
	}
	return s.byID(ctx, s.pool, id)
}

func (s *Service) List(ctx context.Context, in *listInput, v *auth.User) (pagination.Paginated[BeritaItemResponse], error) {
	visible, args := visibleTo(1, v)
	where := ` WHERE ` + visible + `
		AND ($3 = '' OR b.category = $3)
		AND ($4 = '' OR b.is_published = ($4 = 'true'))
		AND ($5 = '' OR b.title ILIKE '%' || $5 || '%' OR b.content ILIKE '%' || $5 || '%')`
	args = append(args, in.Category, in.IsPublished, database.EscapeLike(strings.TrimSpace(in.Search)))

	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*)`+fromBerita+where, args...).Scan(&total); err != nil {
		return pagination.Paginated[BeritaItemResponse]{}, fmt.Errorf("count berita: %w", err)
	}
	rows, err := s.pool.Query(ctx, `SELECT `+itemColumns+fromBerita+where+`
		ORDER BY b.created_at DESC, b.id DESC LIMIT $6 OFFSET $7`, append(args, in.Limit, in.Offset())...)
	if err != nil {
		return pagination.Paginated[BeritaItemResponse]{}, fmt.Errorf("list berita: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (BeritaItemResponse, error) { return scanItem(row) })
	if err != nil {
		return pagination.Paginated[BeritaItemResponse]{}, fmt.Errorf("scan berita: %w", err)
	}
	return pagination.NewPage(items, total, in.Params), nil
}

// ListDeleted is the ADMIN trash, most recently deleted first.
func (s *Service) ListDeleted(ctx context.Context, p pagination.Params) (pagination.Paginated[DeletedBeritaItemResponse], error) {
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM berita WHERE deleted_at IS NOT NULL`).Scan(&total); err != nil {
		return pagination.Paginated[DeletedBeritaItemResponse]{}, fmt.Errorf("count deleted berita: %w", err)
	}
	rows, err := s.pool.Query(ctx, `SELECT `+itemColumns+`, b.deleted_at`+fromBerita+`
		WHERE b.deleted_at IS NOT NULL ORDER BY b.deleted_at DESC, b.id DESC LIMIT $1 OFFSET $2`, p.Limit, p.Offset())
	if err != nil {
		return pagination.Paginated[DeletedBeritaItemResponse]{}, fmt.Errorf("list deleted berita: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (DeletedBeritaItemResponse, error) {
		var d DeletedBeritaItemResponse
		item, err := scanItem(row, &d.DeletedAt)
		d.BeritaItemResponse = item
		return d, err
	})
	if err != nil {
		return pagination.Paginated[DeletedBeritaItemResponse]{}, fmt.Errorf("scan deleted berita: %w", err)
	}
	return pagination.NewPage(items, total, p), nil
}

// Get finds one visible berita by "id" or "slug".
func (s *Service) Get(ctx context.Context, by, value string, v *auth.User) (BeritaItemResponse, error) {
	visible, args := visibleTo(2, v)
	column := map[string]string{"id": "b.id", "slug": "b.slug"}[by]
	item, err := scanItem(s.pool.QueryRow(ctx,
		`SELECT `+itemColumns+fromBerita+` WHERE `+column+` = $1 AND `+visible, append([]any{value}, args...)...))
	if errors.Is(err, pgx.ErrNoRows) {
		return item, httpx.NotFound(fmt.Sprintf("Berita dengan %s '%s' tidak ditemukan", map[string]string{"id": "ID", "slug": "slug"}[by], value))
	}
	if err != nil {
		return item, fmt.Errorf("get berita: %w", err)
	}
	return item, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateBeritaRequest, user auth.User) (BeritaItemResponse, error) {
	existing, err := s.ownedOrFail(ctx, id, user, "memperbarui")
	if err != nil {
		return BeritaItemResponse{}, err
	}
	title, slug := existing.title, ""
	if req.Title != nil {
		if t := strings.TrimSpace(*req.Title); t != existing.title {
			title = t
			if slug, err = s.uniqueSlug(ctx, t, id); err != nil {
				return BeritaItemResponse{}, err
			}
		}
	}
	var category *string
	if req.Category != nil {
		c := strings.TrimSpace(*req.Category)
		category = &c
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE berita SET
		  title = $2,
		  slug = COALESCE(NULLIF($3, ''), slug),
		  content = COALESCE($4, content),
		  category = COALESCE($5, category),
		  is_published = COALESCE($6, is_published)
		WHERE id = $1 AND deleted_at IS NULL`, id, title, slug, req.Content, category, req.IsPublished)
	if database.IsUniqueViolation(err) {
		return BeritaItemResponse{}, httpx.Conflict("Data sudah ada (duplikat), coba lagi")
	}
	if err != nil {
		return BeritaItemResponse{}, fmt.Errorf("update berita: %w", err)
	}
	return s.byID(ctx, s.pool, id)
}

// SoftDelete keeps the row with deleted_at set; it disappears from every query.
func (s *Service) SoftDelete(ctx context.Context, id string, user auth.User) error {
	existing, err := s.ownedOrFail(ctx, id, user, "menghapus")
	if err != nil {
		return err
	}
	return database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE berita SET deleted_at = $2 WHERE id = $1 AND deleted_at IS NULL`, id, s.now())
		if err != nil {
			return fmt.Errorf("soft delete berita: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return httpx.NotFound(fmt.Sprintf("Berita dengan ID '%s' tidak ditemukan", id))
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: audit.BeritaDeleted, ActorID: user.ID, TargetID: id,
			Metadata: map[string]string{"title": existing.title},
		})
	})
}

// Restore (ADMIN) brings a soft-deleted berita back. Its slug is still
// reserved, so it cannot conflict.
func (s *Service) Restore(ctx context.Context, id string, actor auth.User) (BeritaItemResponse, error) {
	var item BeritaItemResponse
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		var title string
		err := tx.QueryRow(ctx,
			`UPDATE berita SET deleted_at = NULL WHERE id = $1 AND deleted_at IS NOT NULL RETURNING title`, id).Scan(&title)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.NotFound(fmt.Sprintf("Berita terhapus dengan ID '%s' tidak ditemukan", id))
		}
		if err != nil {
			return fmt.Errorf("restore berita: %w", err)
		}
		if err := audit.Record(ctx, tx, audit.Entry{
			Action: audit.BeritaRestored, ActorID: actor.ID, TargetID: id,
			Metadata: map[string]string{"title": title},
		}); err != nil {
			return err
		}
		item, err = s.byID(ctx, tx, id)
		return err
	})
	return item, err
}

func (s *Service) byID(ctx context.Context, db database.DBTX, id string) (BeritaItemResponse, error) {
	item, err := scanItem(db.QueryRow(ctx, `SELECT `+itemColumns+fromBerita+` WHERE b.id = $1`, id))
	if err != nil {
		return item, fmt.Errorf("load berita: %w", err)
	}
	return item, nil
}

type owned struct {
	authorID, title string
}

func (s *Service) ownedOrFail(ctx context.Context, id string, user auth.User, action string) (owned, error) {
	var o owned
	err := s.pool.QueryRow(ctx,
		`SELECT author_id, title FROM berita WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&o.authorID, &o.title)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, httpx.NotFound(fmt.Sprintf("Berita dengan ID '%s' tidak ditemukan", id))
	}
	if err != nil {
		return o, fmt.Errorf("load berita: %w", err)
	}
	if o.authorID != user.ID && !user.IsAdmin() {
		return o, httpx.Forbidden(fmt.Sprintf("Anda tidak memiliki hak akses untuk %s berita ini", action))
	}
	return o, nil
}

var (
	slugInvalid   = regexp.MustCompile(`[^a-z0-9\s-]`)
	slugSeparator = regexp.MustCompile(`[\s-]+`)
)

// Slugify turns a title into a URL slug: accents stripped, ASCII only.
func Slugify(title string) string {
	var b strings.Builder
	for _, r := range norm.NFKD.String(title) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	slug := slugInvalid.ReplaceAllString(strings.ToLower(b.String()), "")
	slug = strings.Trim(slugSeparator.ReplaceAllString(strings.TrimSpace(slug), "-"), "-")
	if len(slug) > maxSlugLength {
		slug = strings.TrimRight(slug[:maxSlugLength], "-")
	}
	if slug == "" {
		return fallbackSlug
	}
	return slug
}

// uniqueSlug: slugs stay unique across soft-deleted rows too (the unique
// index covers every row), so a deleted article's slug is never reused. One
// query fetches every taken candidate instead of one query per suffix.
func (s *Service) uniqueSlug(ctx context.Context, title, excludeID string) (string, error) {
	base := Slugify(title)
	rows, err := s.pool.Query(ctx, `
		SELECT slug FROM berita
		WHERE (slug = $1 OR slug LIKE $2) AND ($3 = '' OR id <> NULLIF($3, '')::uuid)`,
		base, database.EscapeLike(base)+"-%", excludeID)
	if err != nil {
		return "", fmt.Errorf("check slugs: %w", err)
	}
	taken, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", fmt.Errorf("check slugs: %w", err)
	}
	set := make(map[string]bool, len(taken))
	for _, t := range taken {
		set[t] = true
	}
	if !set[base] {
		return base, nil
	}
	for n := 1; ; n++ {
		if candidate := fmt.Sprintf("%s-%d", base, n); !set[candidate] {
			return candidate, nil
		}
	}
}
