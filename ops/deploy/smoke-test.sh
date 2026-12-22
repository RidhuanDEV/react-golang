#!/bin/sh
# Runs the images just built (tag $CI_COMMIT_SHA) against an empty Postgres:
# migrations must apply and the API must become healthy (readiness checks the
# database). Used by .gitlab-ci.yml before the images are pushed.
set -eu
: "${CI_REGISTRY_IMAGE:?}" "${CI_COMMIT_SHA:?}"
net=smoke-$$
db="postgresql://postgres:smoke@$net-db:5432/postgres"
cleanup() {
  docker rm -f "$net-db" "$net-api" >/dev/null 2>&1 || true
  docker network rm "$net" >/dev/null 2>&1 || true
}
trap cleanup EXIT

# Prints nothing until the container is healthy; fails after 60 seconds.
wait_healthy() {
  i=0
  until [ "$(docker inspect --format '{{.State.Health.Status}}' "$1")" = healthy ]; do
    i=$((i + 1))
    if [ "$i" -gt 60 ]; then
      docker logs --tail 50 "$1"
      echo "$1 did not become healthy" >&2
      exit 1
    fi
    sleep 1
  done
}

docker network create "$net" >/dev/null
docker run -d --name "$net-db" --network "$net" -e POSTGRES_PASSWORD=smoke \
  --health-cmd 'pg_isready -h 127.0.0.1 -U postgres' --health-interval 1s postgres:19-alpine >/dev/null
wait_healthy "$net-db"
docker run --rm --network "$net" -e DATABASE_URL="$db" "$CI_REGISTRY_IMAGE/migrate:$CI_COMMIT_SHA"
docker run -d --name "$net-api" --network "$net" -e DATABASE_URL="$db" \
  -e JWT_SECRET=smoke-test-only-0123456789-0123456789 -e METRICS_ENABLED=false \
  -e APP_URL=http://localhost -e SMTP_URL=smtp://localhost:1025 \
  "$CI_REGISTRY_IMAGE/api:$CI_COMMIT_SHA" >/dev/null
wait_healthy "$net-api"
echo "smoke test ok"
