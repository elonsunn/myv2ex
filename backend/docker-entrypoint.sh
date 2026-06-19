#!/bin/sh
# Entrypoint for the API container.
# Runs database migrations (and optionally seeds sample data) before starting
# the server, so a fresh database is ready to use after `docker compose up`.
set -e

: "${DATABASE_URL:?DATABASE_URL is required}"

echo "[entrypoint] applying migrations..."
migrate -path /app/migrations -database "$DATABASE_URL" up

if [ "${SEED_ON_START:-true}" = "true" ]; then
  echo "[entrypoint] seeding sample data (idempotent)..."
  /app/seed || echo "[entrypoint] seed step failed; continuing"
fi

echo "[entrypoint] starting API on :${PORT:-8080}"
exec /app/api
