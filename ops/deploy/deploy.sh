#!/bin/sh
# Deploys one version on the server. The pipeline runs it over SSH; by hand:
#   REGISTRY_IMAGE=registry.gitlab.com/group/app IMAGE_TAG=<commit sha> sh ops/deploy/deploy.sh
# Order: check settings, pull, back up, migrate, replace the containers, wait
# until healthy. A failed pull, backup or migration leaves the old version running.
# Rollback = the same command with an older IMAGE_TAG (migrations are not undone).
set -eu
cd "$(dirname "$0")/../.."

: "${REGISTRY_IMAGE:?}" "${IMAGE_TAG:?}"
export REGISTRY_IMAGE IMAGE_TAG COMPOSE_FILE=compose.prod.yaml

if [ ! -f .env ]; then
  echo "No .env in $(pwd): copy .env.production.example to .env and fill it in." >&2
  exit 1
fi

docker compose config --quiet
# App tags are commit SHAs, so "missing" is enough; public images are not checked on
# every deploy (a Docker Hub rate limit must not block a release).
docker compose --profile migrate pull --quiet --policy missing
docker compose run --rm db-backup once
docker compose run --rm migrate
if ! docker compose up --detach --remove-orphans --wait --wait-timeout 180; then
  docker compose ps --all
  docker compose logs --tail 50 api
  echo "Deploy of $IMAGE_TAG FAILED." >&2
  exit 1
fi
# Picks up Caddyfile changes without dropping connections.
docker compose exec -T caddy caddy reload --config /etc/caddy/Caddyfile 2>/dev/null

# Remember the version, so `docker compose ...` by hand uses the same images.
grep -vE '^(REGISTRY_IMAGE|IMAGE_TAG)=' .env > .env.tmp || true
printf 'REGISTRY_IMAGE=%s\nIMAGE_TAG=%s\n' "$REGISTRY_IMAGE" "$IMAGE_TAG" >> .env.tmp
chmod 600 .env.tmp
mv .env.tmp .env

# Old images of this app only; a rollback pulls them again.
docker image ls --format '{{.Repository}}:{{.Tag}}' \
  | grep "^$REGISTRY_IMAGE/" | grep -v ":$IMAGE_TAG\$" \
  | xargs -r docker image rm >/dev/null 2>&1 || true
echo "Deployed $IMAGE_TAG."
