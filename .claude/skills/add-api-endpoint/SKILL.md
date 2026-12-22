---
name: add-api-endpoint
description: Step-by-step checklist for adding or changing a REST endpoint or a database table in this repo's Go backend (huma operation, validation, guard, soft delete, OpenAPI docs, goose migration, API-call testing). Use for any backend/internal module, backend/migrations or route change.
---

# Add or change an API endpoint (react-golang)

Follow `/AGENTS.md` first. This is the concrete checklist;
`backend/internal/users/` is the reference module to copy from (soft delete,
restore, audit).

## 1. Schema (only if it changes)

- New file `backend/migrations/000NN_<what_changed>.sql` with `-- +goose Up`
  (and an empty `-- +goose Down`: migrations only move forward). Never edit an
  applied migration.
- New business table: `id uuid PRIMARY KEY DEFAULT uuidv7()`,
  `created_at`/`updated_at timestamptz(3) NOT NULL DEFAULT now()`,
  `deleted_at timestamptz(3)`, the `set_updated_at` and `forbid_delete`
  triggers (copy them from `00001_init.sql`), foreign keys
  `REFERENCES … ON DELETE RESTRICT`, an index for every filter/sort the list
  uses (starting with `deleted_at` when it filters on it).
- Closed value sets: `text` + `CHECK (x IN (…))`. Adding a NOT NULL column to a
  table with rows: nullable or with a default first, backfill later.
- Apply with `go run ./cmd/migrate` against the compose Postgres.

## 2. Types (request/response structs)

- Request body struct named `<Thing>Request` with huma tags on every field:
  `maxLength` on every string, `minLength:"1"` for required text,
  `format:"email"|"uuid"`, `enum`, `minimum`/`maximum`. Optional fields are
  pointers with `json:",omitempty"`.
- Trimmed non-empty, byte limits and cross-field rules: a
  `Resolve(huma.Context) []error` method on the input struct returning
  `&huma.ErrorDetail{Location: "body.field", Message: "…"}` (Bahasa Indonesia).
- Path ids: `ID string \`path:"id" format:"uuid"\``. Lists embed
  `pagination.Params` and return `pagination.Paginated[T]`.
- Response struct `<Thing>Response`; nullable fields are pointers with
  `nullable:"true"`. Never expose password/token hashes or another user's email.

## 3. Service (rules + SQL)

- Reads and updates filter `deleted_at IS NULL`. Delete = `UPDATE … SET
  deleted_at = $now WHERE id = $1 AND deleted_at IS NULL`; restore = set it
  back to NULL, ADMIN only, `WHERE deleted_at IS NOT NULL`. No rows → 404.
- Ownership checks in the service (`authorID != user.ID && !user.IsAdmin()` →
  `httpx.Forbidden`).
- Multi-step writes in `database.WithTx`; admin/security actions add
  `audit.Record(ctx, tx, …)` in the same transaction (new action: constant +
  `allActions` + migration extending `audit_logs_action_check`).
- Emails or slow side effects: `mail.Queue.EnqueueTx` / a River job inside the
  transaction.
- Unique races: let the insert fail and map `database.IsUniqueViolation` to
  `httpx.Conflict` (a pre-check alone is racy).

## 4. Route (huma.Register)

- `OperationID` (camelCase, unique), `Summary`, `Tags`, `Errors` listing every
  status the route can return (validation 400 is added automatically), and a
  `Description` that lists the edge cases and the status each one returns (see
  `users.go`).
- Auth: `Security: auth.Security` + `Middlewares: guard.Authenticated()`, or
  `guard.AdminOnly()`; public-with-optional-token routes use
  `auth.OptionalSecurity` + `guard.MaybeAuthenticated()`. Read the caller with
  `auth.UserFrom(ctx)`.
- Stricter rate limit for credential/email/expensive routes:
  `h.Limiter.Route(api, ratelimit.Rule{…})` in `Middlewares` and 429 in
  `Errors`.
- `DefaultStatus: http.StatusCreated` for creates.
- Register the module in `internal/app/app.go` (`registerRoutes`).

## 5. Refresh the docs and the contract

Do this for every endpoint you add or change, before testing (CI fails if the
files are stale):

```bash
cd backend && go run ./cmd/openapi        # commit openapi.json
cd ../frontend && npm run api:types       # commit src/types/api.gen.ts
```

Update the API table in `README.md`. If the UI uses the endpoint, add a type
alias in `frontend/src/types` and a service function in `frontend/src/services`
(use `authFetch`, `readErrorMessage`).

## 6. Test by calling the API

No unit or e2e test files. Follow "Testing" in `/AGENTS.md`: start the dev
server, read the endpoint with `jq '.paths["/api/…"]' backend/openapi.json`, then
`curl` the happy path and each edge case its description lists. Always include:
- who may call it (anon 401, USER 403, owner vs other user, ADMIN);
- soft-deleted rows are invisible and restorable;
- blank, too long, wrong type, unknown field, `limit=101` → 400;
- the conflict the feature exists for.

If the answer and the docs differ, fix whichever is wrong. A 500 is a bug.

## 7. Checks before done

```bash
cd backend && golangci-lint run ./... && go vet ./... && go build ./...
cd ../frontend && npm run lint && npm test && npm run build   # if you touched it
```

Report the commands, each API call with its status code, and what you could
not verify.
