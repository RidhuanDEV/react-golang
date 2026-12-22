// Package users is user administration (ADMIN only): list, soft delete and
// restore. It is the reference module for admin CRUD, soft delete, restore
// and audit.
package users

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"react-golang/internal/audit"
	"react-golang/internal/auth"
	"react-golang/internal/platform/database"
	"react-golang/internal/platform/httpx"
	"react-golang/internal/platform/pagination"
)

// AdminUserResponse is a profile plus its soft-delete marker.
type AdminUserResponse struct {
	auth.UserProfileResponse
	DeletedAt *time.Time `json:"deletedAt" nullable:"true"`
}

const adminColumns = auth.ProfileColumns + `, deleted_at`

func scanAdmin(row pgx.Row) (AdminUserResponse, error) {
	var u AdminUserResponse
	err := auth.ScanProfile(row, &u.UserProfileResponse, &u.DeletedAt)
	return u, err
}

type listInput struct {
	pagination.Params
	Search string `query:"search" maxLength:"100" doc:"Case-insensitive match on email or name"`
	Status string `query:"status" enum:"active,deleted,all" default:"active"`
}

type idInput struct {
	ID string `path:"id" format:"uuid"`
}

type listOutput struct {
	Body pagination.Paginated[AdminUserResponse]
}

type userOutput struct{ Body AdminUserResponse }

// Service holds the rules.
type Service struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool, now: time.Now} }

// Register adds /api/users/* (every route requires an ADMIN token).
func Register(api huma.API, svc *Service, guard *auth.Guard) {
	op := func(id, method, path, summary string, errs ...int) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: path, Summary: summary, Tags: []string{"users"},
			Security: auth.Security, Middlewares: guard.AdminOnly(), Errors: append([]int{401, 403}, errs...),
		}
	}

	listOp := op("listUsers", http.MethodGet, "/users", "List users (active, deleted or all)", 400)
	listOp.Description = "Edge cases:\n- a page past the end is 200 with empty `data`\n- `limit` over 100 or an unknown `status` is 400"
	huma.Register(api, listOp,
		func(ctx context.Context, in *listInput) (*listOutput, error) {
			page, err := svc.List(ctx, in)
			if err != nil {
				return nil, err
			}
			return &listOutput{Body: page}, nil
		})

	deleteOp := op("deleteUser", http.MethodDelete, "/users/{id}", "Soft delete a user and revoke all their sessions", 400, 404)
	deleteOp.Description = "Edge cases:\n- your own id is 400 (an admin cannot lock themselves out)\n- an id that is not a UUID is 400\n- an already deleted user is 404\n- the user's access tokens stop working at once (401)"
	huma.Register(api, deleteOp, func(ctx context.Context, in *idInput) (*userOutput, error) {
		actor, _ := auth.UserFrom(ctx)
		u, err := svc.SoftDelete(ctx, in.ID, actor)
		if err != nil {
			return nil, err
		}
		return &userOutput{Body: u}, nil
	})

	restoreOp := op("restoreUser", http.MethodPatch, "/users/{id}/restore", "Restore a soft-deleted user", 400, 404)
	restoreOp.Description = "Edge cases:\n- a user that is not deleted is 404\n- revoked sessions stay revoked: the user logs in again"
	huma.Register(api, restoreOp,
		func(ctx context.Context, in *idInput) (*userOutput, error) {
			actor, _ := auth.UserFrom(ctx)
			u, err := svc.Restore(ctx, in.ID, actor)
			if err != nil {
				return nil, err
			}
			return &userOutput{Body: u}, nil
		})
}

func (s *Service) List(ctx context.Context, in *listInput) (pagination.Paginated[AdminUserResponse], error) {
	const where = `
		WHERE ($1 = 'all' OR ($1 = 'active' AND deleted_at IS NULL) OR ($1 = 'deleted' AND deleted_at IS NOT NULL))
		  AND ($2 = '' OR email ILIKE '%' || $2 || '%' OR name ILIKE '%' || $2 || '%')`
	args := []any{in.Status, database.EscapeLike(in.Search)}

	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM users`+where, args...).Scan(&total); err != nil {
		return pagination.Paginated[AdminUserResponse]{}, fmt.Errorf("count users: %w", err)
	}
	rows, err := s.pool.Query(ctx, `SELECT `+adminColumns+` FROM users`+where+`
		ORDER BY created_at DESC, id DESC LIMIT $3 OFFSET $4`, append(args, in.Limit, in.Offset())...)
	if err != nil {
		return pagination.Paginated[AdminUserResponse]{}, fmt.Errorf("list users: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (AdminUserResponse, error) { return scanAdmin(row) })
	if err != nil {
		return pagination.Paginated[AdminUserResponse]{}, fmt.Errorf("scan users: %w", err)
	}
	return pagination.NewPage(items, total, in.Params), nil
}

// SoftDelete: the account can no longer log in, its access tokens stop working
// at once (the guard checks the database) and every refresh session is
// revoked, all in one transaction. Content and audit history are kept.
func (s *Service) SoftDelete(ctx context.Context, id string, actor auth.User) (AdminUserResponse, error) {
	if id == actor.ID {
		// Prevents an admin from locking themselves (possibly the last admin) out.
		return AdminUserResponse{}, httpx.BadRequest("Tidak dapat menghapus akun Anda sendiri")
	}
	now := s.now()
	var deleted AdminUserResponse
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		deleted, err = scanAdmin(tx.QueryRow(ctx,
			`UPDATE users SET deleted_at = $2 WHERE id = $1 AND deleted_at IS NULL RETURNING `+adminColumns, id, now))
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.NotFound(fmt.Sprintf("Pengguna dengan ID '%s' tidak ditemukan", id))
		}
		if err != nil {
			return fmt.Errorf("soft delete user: %w", err)
		}
		if err := auth.RevokeAllForUser(ctx, tx, id, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: audit.UserDeleted, ActorID: actor.ID, TargetID: id,
			Metadata: map[string]string{"email": deleted.Email},
		})
	})
	return deleted, err
}

// Restore brings a soft-deleted user back. Revoked sessions stay revoked:
// the user logs in again.
func (s *Service) Restore(ctx context.Context, id string, actor auth.User) (AdminUserResponse, error) {
	var restored AdminUserResponse
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		restored, err = scanAdmin(tx.QueryRow(ctx,
			`UPDATE users SET deleted_at = NULL WHERE id = $1 AND deleted_at IS NOT NULL RETURNING `+adminColumns, id))
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.NotFound(fmt.Sprintf("Pengguna terhapus dengan ID '%s' tidak ditemukan", id))
		}
		if err != nil {
			return fmt.Errorf("restore user: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: audit.UserRestored, ActorID: actor.ID, TargetID: id,
			Metadata: map[string]string{"email": restored.Email},
		})
	})
	return restored, err
}
