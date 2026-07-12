# Build context is the repo root (see docker-compose.yml) so we can bake the
# built SPA and the shared Caddyfile into one image.
FROM oven/bun:1 AS build
WORKDIR /app
COPY web/package.json web/bun.lock* ./
RUN bun install --frozen-lockfile
COPY web/ .
RUN bun run build

FROM caddy:2-alpine
COPY --from=build /app/dist /srv
COPY Caddyfile /etc/caddy/Caddyfile
