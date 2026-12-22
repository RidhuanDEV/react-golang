# syntax=docker/dockerfile:1
# Static SPA served by unprivileged nginx (port 8080), proxying /api to the API
# on the same origin, so the refresh cookie stays SameSite=Strict and no CORS
# is needed.  docker build -t react-golang-web .
ARG NODE_VERSION=24

FROM node:${NODE_VERSION}-bookworm-slim AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM nginxinc/nginx-unprivileged:1.30-alpine AS runtime
# Where nginx forwards /api (scheme://host:port, no path). Rendered by the
# image's envsubst step from templates/ into conf.d/ at start. The host must be
# an IP or a full DNS name (Kubernetes: api.<namespace>.svc.cluster.local).
ENV API_UPSTREAM=http://api:3000 \
    NGINX_ENTRYPOINT_LOCAL_RESOLVERS=1
COPY nginx/security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY nginx/default.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
