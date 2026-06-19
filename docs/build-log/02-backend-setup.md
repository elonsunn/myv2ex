# 02 · Backend project setup & configuration

> 🌐 **English** · [中文](02-backend-setup.zh-CN.md)

**Commit:** `feat(backend): project setup & configuration`

## What this commit does

Lays the foundation of the Go backend before any feature code:

- the Go module (`go.mod` / `go.sum`),
- configuration loaded from the environment (`internal/config/config.go`),
- a Dockerized PostgreSQL for local development (`docker-compose.yml`),
- the `Makefile` that wraps every common command,
- the `sqlc.yaml` config (used in a later step),
- the `.env.example` template and `backend/.gitignore`.

## Why now

You want a runnable, configurable skeleton before writing features. With this in
place, "start the database" and "load settings" already work, so every later
commit can focus purely on behaviour.

## How it's implemented

### The Go module

```bash
cd backend
go mod init myv2ex
```

This creates [`go.mod`](../../backend/go.mod) with the module path `myv2ex`, which
is why imports look like `myv2ex/internal/config`. As we add dependencies (chi,
pgx, jwt…) `go mod tidy` records them in `go.mod` and locks exact versions +
checksums in `go.sum`.

### Configuration from the environment

[`internal/config/config.go`](../../backend/internal/config/config.go) defines a
`Config` struct and a `Load()` function. It reads settings from environment
variables (loading a `.env` file in development via `godotenv`):

- `PORT`, `DATABASE_URL`, `JWT_SECRET`, `JWT_EXPIRY_HOURS`, `CORS_ORIGIN`.

`Load()` **fails fast** if required values (`DATABASE_URL`, `JWT_SECRET`) are
missing — better to crash at startup with a clear message than to misbehave
later. This is the [12-factor](https://12factor.net/config) approach: config
lives in the environment, not in code, so the same binary runs in dev and prod
with different settings.

[`.env.example`](../../backend/.env.example) documents every variable with safe
local defaults. Developers copy it: `cp .env.example .env`.

### A throwaway database with Docker

[`docker-compose.yml`](../../backend/docker-compose.yml) runs `postgres:17-alpine`
with the dev credentials and a healthcheck. This means no one has to install
Postgres by hand, and the database state lives in a Docker volume you can wipe and
recreate at will.

### The Makefile = the project's "command palette"

[`Makefile`](../../backend/Makefile) gives short names to long commands so the
workflow is discoverable and consistent. `make help` lists them; highlights:
`db-up`, `migrate-up`, `sqlc`, `seed`, `run`. It loads `.env` with
`-include .env` so the same settings reach every target.

## How to verify

```bash
cd backend
cp .env.example .env
make db-up                # Postgres starts in Docker
docker compose ps         # shows the container healthy
go build ./...            # the module compiles
```

## What's next

[03 · Database schema & migrations](03-database-schema.md) — design the tables and
create them with versioned migration files.
