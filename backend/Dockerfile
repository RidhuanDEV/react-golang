# syntax=docker/dockerfile:1
# Two images from one Dockerfile:
#   docker build -t react-golang-api .                           # API (default, last stage)
#   docker build --target migrate -t react-golang-api-migrate .  # one-off migration job
# Run the migrate image once per release, before starting the new API version.
ARG GO_VERSION=1.27

FROM golang:${GO_VERSION}-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
# Static binaries (no cgo): they run on distroless/static without libc.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

# Migration job: applies pending migrations (embedded in the binary), never
# resets or drops; a Postgres lock makes concurrent runs safe.
FROM gcr.io/distroless/static-debian12:nonroot AS migrate
COPY --from=build /out/migrate /migrate
ENTRYPOINT ["/migrate"]

# No shell, no package manager, non-root: only the binary and CA certificates.
FROM gcr.io/distroless/static-debian12:nonroot AS runtime
ENV APP_ENV=production \
    PORT=3000
COPY --from=build /out/api /api
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/api", "healthcheck"]
# exec form: the binary is PID 1 and receives SIGTERM for graceful shutdown.
ENTRYPOINT ["/api"]
