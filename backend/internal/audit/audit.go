// Package audit is the append-only record of admin and security actions. A
// change and its audit entry are written in the same transaction, so they
// commit (or roll back) together. The table refuses UPDATE and DELETE.
package audit

import (
	"context"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"react-golang/internal/platform/database"
	"react-golang/internal/platform/pagination"
)

// Action names what happened. Adding one needs a migration that extends the
// audit_logs_action_check constraint.
type Action string

const (
	// template-example:start
	BeritaDeleted  Action = "BERITA_DELETED"
	BeritaRestored Action = "BERITA_RESTORED"
	// template-example:end
	UserDeleted   Action = "USER_DELETED"
	UserRestored  Action = "USER_RESTORED"
	PasswordReset Action = "PASSWORD_RESET"
)

var allActions = []Action{
	// template-example:start
	BeritaDeleted, BeritaRestored,
	// template-example:end
	UserDeleted, UserRestored, PasswordReset,
}

// Schema documents (and validates) Action as an enum of allActions.
func (Action) Schema(huma.Registry) *huma.Schema {
	enum := make([]any, len(allActions))
	for i, a := range allActions {
		enum[i] = string(a)
	}
	return &huma.Schema{Type: huma.TypeString, Enum: enum}
}

// Entry is one audit record. Metadata is small, non-secret context (a title,
// an email at that moment): never tokens or passwords.
type Entry struct {
	Action   Action
	ActorID  string
	TargetID string
	Metadata map[string]string
}

// Record appends e using the transaction of the change it describes.
func Record(ctx context.Context, tx pgx.Tx, e Entry) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (action, actor_id, target_id, metadata) VALUES ($1, $2, $3, $4)`,
		string(e.Action), e.ActorID, e.TargetID, e.Metadata)
	if err != nil {
		return fmt.Errorf("record audit %s: %w", e.Action, err)
	}
	return nil
}

type AuditActorResponse struct {
	ID    string `json:"id" format:"uuid"`
	Name  string `json:"name" example:"Jane Admin"`
	Email string `json:"email" example:"admin@example.com"`
}

type AuditLogResponse struct {
	ID        string             `json:"id" format:"uuid"`
	Action    Action             `json:"action"`
	TargetID  string             `json:"targetId" format:"uuid" doc:"Id of the affected row, e.g. a user id"`
	Metadata  map[string]string  `json:"metadata" nullable:"true" example:"{\"email\":\"user@example.com\"}"`
	CreatedAt time.Time          `json:"createdAt"`
	Actor     AuditActorResponse `json:"actor"`
}

type listInput struct {
	pagination.Params
	Action   Action `query:"action"`
	TargetID string `query:"targetId" format:"uuid" doc:"Id of the affected row, e.g. a user id"`
	ActorID  string `query:"actorId" format:"uuid" doc:"Id of the user who did it"`
}

type listOutput struct {
	Body pagination.Paginated[AuditLogResponse]
}

// Register adds GET /api/audit-logs (ADMIN).
func Register(api huma.API, pool *pgxpool.Pool, adminOnly huma.Middlewares, security []map[string][]string) {
	huma.Register(api, huma.Operation{
		OperationID: "listAuditLogs",
		Method:      "GET",
		Path:        "/audit-logs",
		Summary:     "Who deleted, restored or reset what, newest first (ADMIN)",
		Description: "Edge cases:\n- an unknown `action`, or a `targetId`/`actorId` that is not a UUID, is 400\n- filters that match nothing are 200 with empty `data`",
		Tags:        []string{"audit"},
		Security:    security,
		Middlewares: adminOnly,
		Errors:      []int{400, 401, 403},
	}, func(ctx context.Context, in *listInput) (*listOutput, error) {
		page, err := list(ctx, pool, in)
		if err != nil {
			return nil, err
		}
		return &listOutput{Body: page}, nil
	})
}

func list(ctx context.Context, db database.DBTX, in *listInput) (pagination.Paginated[AuditLogResponse], error) {
	const where = `
		WHERE ($1 = '' OR a.action = $1)
		  AND ($2 = '' OR a.target_id = NULLIF($2, '')::uuid)
		  AND ($3 = '' OR a.actor_id = NULLIF($3, '')::uuid)`
	args := []any{in.Action, in.TargetID, in.ActorID}

	var total int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM audit_logs a`+where, args...).Scan(&total); err != nil {
		return pagination.Paginated[AuditLogResponse]{}, fmt.Errorf("count audit logs: %w", err)
	}
	rows, err := db.Query(ctx, `
		SELECT a.id, a.action, a.target_id, a.metadata, a.created_at, u.id, u.name, u.email
		FROM audit_logs a JOIN users u ON u.id = a.actor_id`+where+`
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $4 OFFSET $5`, append(args, in.Limit, in.Offset())...)
	if err != nil {
		return pagination.Paginated[AuditLogResponse]{}, fmt.Errorf("list audit logs: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (AuditLogResponse, error) {
		var l AuditLogResponse
		err := row.Scan(&l.ID, &l.Action, &l.TargetID, &l.Metadata, &l.CreatedAt, &l.Actor.ID, &l.Actor.Name, &l.Actor.Email)
		return l, err
	})
	if err != nil {
		return pagination.Paginated[AuditLogResponse]{}, fmt.Errorf("scan audit logs: %w", err)
	}
	return pagination.NewPage(items, total, in.Params), nil
}
