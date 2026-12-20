# AGENTS.md

Rules for AI coding agents (Claude Code, Codex, Cursor, Copilot…) and humans
working in this repo. Read it before changing code. If a rule blocks the task,
say so instead of working around it.

## What this repo is

A production-ready **template**: Go API + React 19 SPA. Keep it small,
correct and boring: it is copied into new projects, so every pattern here gets
multiplied.

The sample "Berita" (news) domain shows public visibility, ownership, drafts
and slugs; `backend/internal/berita` is its reference module.
This repository is the template itself. Code that belongs only to the sample is
fenced by comment lines holding just `template-example:start` /
`template-example:end` (`template-only:…` for template-repo-only parts; `//`,
`#`, `--`, `<!-- -->` and `{/* */}` comments all work);
`node scripts/init-template.mjs --remove-example` deletes it. Fence new example
code the same way and keep shared code (auth, users, audit, platform) free of it.
CI runs the init script and every check on the result.

| Area | Stack |
| --- | --- |
| Backend | Go 1.27 (`backend/go.mod`), `net/http` ServeMux + [huma v2](https://huma.rocks) (typed handlers, validation, OpenAPI 3.1 from code), pgx v5 (plain SQL, no ORM), goose (SQL migrations, embedded), River (Postgres job queue: email + periodic cleanup), golang-jwt v5, bcrypt, go-redis v9 (optional), log/slog, prometheus/client_golang |
| Database | PostgreSQL 19 (ids are `uuidv7()`, timestamps `timestamptz(3)`) |
| Frontend | React 19, Vite 8, Tailwind CSS 4, plain `fetch` services (no state library), Node 24 (`.nvmrc`) |
| Tests | `go test` (unit tests next to the code; e2e in `backend/e2e` with `httptest` against real Postgres); Vitest 5 + Testing Library + happy-dom for the frontend |
| Lint/format | golangci-lint v2 (`backend/.golangci.yml`, gofmt + goimports), ESLint (frontend) |

## Commands

```bash
docker compose up -d                 # Postgres + Redis + Mailpit (:8025) for local dev (repo root)
docker compose --profile full up -d --build  # + migrate job, API, web, Prometheus, Alertmanager, Grafana, backups
npm install                          # repo root, once: pre-commit hook (lint-staged)

cd backend
cp .env.example .env                 # loaded automatically by go run ./cmd/...
go run ./cmd/migrate                 # apply migrations (also what production runs); `status` lists them
go run ./cmd/seed                    # demo data (refuses APP_ENV=production)
go run ./cmd/api                     # API on :3000, Swagger UI on /api/docs
go run ./cmd/openapi                 # rebuild backend/openapi.json (commit it with API changes)
golangci-lint run ./... && go vet ./... && go test ./...   # e2e needs the compose Postgres

cd frontend
npm run dev                          # :5173, proxies /api to :3000
npm run api:types                    # regenerate src/types/api.gen.ts from ../backend/openapi.json
npm run lint && npm test && npm run build
```

Run the checks for every package you touched before saying you are done, and
report what you ran. e2e uses `TEST_DATABASE_URL` (default
`…/react_golang_test`); `e2e/harness_test.go` drops and re-migrates its public
schema once per run and refuses any database whose name does not end in
`_test`. It never touches `react_golang`.

## Non-negotiable rules

1. **Soft delete only.** Every business table has `deleted_at`; every query
   filters `deleted_at IS NULL` unless it is explicitly about deleted rows;
   foreign keys are `ON DELETE RESTRICT`; deleting = setting `deleted_at`,
   restoring = ADMIN-only endpoint. Never write `DELETE` on business data:
   business tables also have a `forbid_delete` trigger, so it fails anyway.
   Unique values (email, slug) of deleted rows stay reserved. Exceptions:
   `refresh_tokens` uses `revoked_at` and `user_tokens` uses `used_at` as their
   marker, and `auth.PurgeExpired` deletes their rows 30 days after expiry
   (dead credentials, the only hard delete); `audit_logs` is append-only (a
   trigger refuses UPDATE and DELETE).
2. **Authorize on the server.** `auth.Guard` middleware (`Authenticated`,
   `MaybeAuthenticated`, `AdminOnly`) decides who can call a route; the service
   checks ownership. Hiding a button in React is UX, not security.
3. **Validate every input** with huma struct tags (`minLength`, `maxLength`,
   `format`, `enum`, `minimum`/`maximum`). Unknown JSON properties are
   rejected. Bound every string (`maxLength`) and every page size
   (`pagination.Params`). Rules tags cannot express (trimmed non-empty, bytes
   vs characters) go in a `Resolve(huma.Context) []error` method on the input.
4. **Never leak secrets or private data.** No secrets in code or logs; config
   comes from env and is validated in `internal/config/config.go` (fail fast,
   add new variables there + `.env.example` + the README table). Responses
   never include password hashes, token hashes or other users' emails.
5. **Schema changes only through migrations** in `backend/migrations`
   (goose SQL, `-- +goose Up`). Never edit an applied migration. Never DROP or
   reset a database you did not create for this task.
6. **Sessions:** access token is a short-lived JWT kept in frontend memory only
   (never localStorage); refresh token is an opaque, rotated, httpOnly cookie
   with reuse detection. Don't change this model casually.
7. **Every endpoint is documented** in OpenAPI: register it with
   `huma.Register` (`OperationID`, `Summary`, `Tags`, `Security`, `Errors`).
   The spec at `/api/openapi.json` (and committed `backend/openapi.json`) is the
   API contract. Only `/api/metrics` is plain `net/http` (internal).

## How to write Go here

- **Smallest correct change.** Follow the nearest existing pattern
  (`backend/internal/users` is the reference module for admin CRUD, soft
  delete, restore and audit). Don't refactor or restyle unrelated code.
- **Layout:** one package per module under `internal/` (`users.go` holds
  types, `Register(api, …)` for routes and a `Service` with the rules and SQL;
  split into `handlers.go` / `service.go` only when a file grows past ~400
  lines). Shared building blocks live in `internal/platform/*`. `cmd/*` are
  thin `main` packages. No `pkg/`, no repository/usecase/interface layers
  for a single implementation.
- **Idiomatic Go:** accept `context.Context` first and pass it down; return
  errors, wrap them with `fmt.Errorf("doing x: %w", err)`, never `panic` for
  control flow; small interfaces defined where they are used; no global
  mutable state (tests may lower `auth.BcryptCost`); `errors.Is/As`, not `==`.
- **SQL:** plain SQL with pgx, always parameters (`$1`), never string-built
  values. `database.WithTx` for multi-step writes. Conditional `UPDATE … WHERE
  … RETURNING` for check-then-act races (see `consumeToken`, `Rotate`). Lists
  run `count(*)` + the page query with the same `WHERE`. Search with
  `ILIKE` + `database.EscapeLike`. Unique races → `database.IsUniqueViolation`
  → 409.
- **Errors:** return `httpx.NotFound/BadRequest/Forbidden/Conflict/…` with a
  Bahasa Indonesia message (the UI shows it). Anything else becomes a generic
  500 that is logged with its cause. Every error body is
  `{ statusCode, message, error, requestId }`; validation errors list one
  message per field.
- **Audit:** admin and security actions (delete/restore, password reset) call
  `audit.Record(ctx, tx, …)` inside the same transaction as the change. A new
  action needs a constant, an `allActions` entry and a migration extending
  `audit_logs_action_check`.
- **Email / background work:** enqueue with `mail.Queue.EnqueueTx(ctx, tx, …)`
  in the transaction that causes it (River, Postgres-backed, 5 tries with
  backoff). Reuse River for any slow or flaky side effect and for periodic jobs
  (they run on the elected leader only, so no extra locking). Links are built
  from `APP_URL`; one-time tokens are stored as SHA-256 hashes only.
- **Logging:** `slog` with the request context (`logger.InfoContext(ctx, …)`)
  so lines carry `reqId`. Log events and ids, never bodies, tokens or passwords.
- **Metrics:** HTTP latency/status per route template is automatic. Add a
  counter in `platform/metrics` only for a business/security signal someone
  will alert on (labels low-cardinality: never ids, emails or URLs).
- **Rate limits:** the global per-IP limit applies everywhere; add a stricter
  `ratelimit.Rule` for credential, signup, email-sending or expensive routes.
- **Frontend:** services in `src/services` own all HTTP (use `authFetch`),
  hooks own state, components render. Types for API payloads live in
  `src/types`, as aliases of the generated `components['schemas']`
  (`src/types/api.gen.ts`, never edited by hand). Keep Tailwind utilities;
  never add unlayered global CSS resets.
- **API contract:** after any request/response type or route change run
  `go run ./cmd/openapi` (backend) then `npm run api:types` (frontend) and
  commit both generated files; CI fails when either is stale. Go type names
  become schema names (`Paginated[T]` → `PaginatedXxx`).
- **Deploy:** migrations run as the separate `migrate` image target, never at
  API start. Images are static binaries on distroless (`/api healthcheck` is
  the container probe).
- **Dependencies:** latest *stable* only. Justify every new module; prefer the
  standard library and what is already here. Run `go mod tidy`.

## Testing philosophy

Tests protect **business rules and contracts**, not implementation details.

Write a test when the code encodes a rule someone could break: who may do
what, visibility (anon/author/admin), soft delete and restore, token
rotation/reuse, lockout, rate limits, validation boundaries that matter,
money/time math, fallback behaviour.

Don't write tests that: assert a mock was called with what you just passed it,
snapshot markup, check that a struct has a tag, test library behaviour, or
duplicate a case already covered. One clear test per rule beats ten shallow
ones. A test must fail if the rule is broken; check that it does (break the
rule, watch it fail, restore).

- Backend: prefer e2e tests (`backend/e2e`, real Postgres, `newApp(t)`) for
  endpoint rules; unit tests for pure logic (`*_test.go` next to the code).
  Read queued emails from the `river_job` table (`lastEmailToken`). Use unique
  emails per test instead of cleaning tables. No mocking libraries.
- Frontend: Vitest + Testing Library for service logic and UI rules
  (`*.test.ts(x)` next to the code). No browser e2e (Playwright) on purpose.
- Re-run only the failing tests while fixing (`go test ./e2e -run TestName`);
  run the whole suite before done.

## System design defaults (right-sized)

- Monolith with modules. No microservices, CQRS or caches until a measured
  need exists; say what metric would justify one. The one queue is River in
  Postgres: reuse it instead of adding another system.
- Postgres is the source of truth. Transactions for multi-step writes; indexes
  for every filter/sort a list endpoint uses; offset pagination is fine at this
  scale (switch to cursor pagination for large or infinite lists).
- Stateless API: sessions and jobs in Postgres, rate limits in Redis when
  `REDIS_URL` is set (fail-open), so it scales horizontally behind a load
  balancer (`TRUST_PROXY` = number of proxy hops).
- Observability: JSON logs with `reqId`, Prometheus metrics at `/api/metrics`
  (token-protected in production), liveness `/api/health`, readiness
  `/api/health/ready`. Alerts in `monitoring/alerts.yml`.
- Shutdown: `internal/app/run.go` handles SIGTERM (readiness 503, drain,
  `http.Server.Shutdown` finishes requests in flight, then workers, Redis and
  the pool close). Keep that order.

## Agent skills in this repo

`.claude/skills/` holds skills. Claude Code loads them automatically; other
agents should open the matching `SKILL.md` when the task fits.

| Skill | Use for | Origin |
| --- | --- | --- |
| `add-api-endpoint` | any backend endpoint / table change | this repo |
| `supabase-postgres-best-practices` | schema, indexes, queries, migrations | supabase/agent-skills (MIT) |
| `react-best-practices` | React components, data fetching, bundle size | vercel-labs/agent-skills (MIT) |

Vendored skills are general advice: **this file wins on conflict** (no Next.js
or RSC here, no Supabase RLS here; goose migrations own the schema).

## Git

- Small, focused commits with Conventional Commit messages
  (`feat(backend): …`, `fix(frontend): …`, `chore: …`).
- Never commit `.env`, secrets, `dist`, binaries or local databases.
