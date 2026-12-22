# Backend (Go)

See the root [README](../README.md) for setup and [AGENTS.md](../AGENTS.md) for the rules.

```
cmd/api        HTTP server + job workers (and `api healthcheck` for the container probe)
cmd/migrate    applies migrations (goose + River's queue tables), then exits
cmd/seed       demo data (refuses APP_ENV=production)
cmd/openapi    writes openapi.json, the API contract
migrations/    SQL migrations, embedded into the binaries
internal/
  app/         wiring, health probes, graceful shutdown
  auth/        register, login + lockout, refresh sessions, reset/verify email, guards, token cleanup
  users/       admin: list, soft delete, restore (reference module)
  audit/       append-only audit log + admin list
  berita/      sample domain (removable)
  config/      env parsing and validation (fail fast)
  platform/    database, httpx (errors, middleware, huma setup), logging, mail (SMTP + River worker),
               metrics, pagination, ratelimit
```

```bash
go run ./cmd/migrate && go run ./cmd/seed && go run ./cmd/api
golangci-lint run ./... && go vet ./... && go build ./...
```

Testing is done by calling the running API: see "Testing" in [AGENTS.md](../AGENTS.md).
