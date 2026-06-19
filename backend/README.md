# Backend — myv2ex API

> 🌐 **English** · [中文](README.zh-CN.md)

Go API server (standard library + [chi](https://github.com/go-chi/chi) +
[sqlc](https://sqlc.dev)) backed by PostgreSQL.

> 📖 **New here? Read the learning guides first**, they explain everything below
> in depth:
> [database & sqlc](../docs/02-backend-database.md) ·
> [the HTTP API](../docs/03-backend-api.md) ·
> [feature walkthrough](../docs/05-feature-walkthrough.md).

## Run it

```bash
cp .env.example .env
make tools         # one-time: install sqlc + migrate
make db-up         # start Postgres (Docker)
make migrate-up    # create tables
make seed          # sample data
make run           # http://localhost:8080
```

Demo login: `demo@v2ex.local` / `password123`.

## Layout

```
cmd/api/      HTTP server entrypoint (graceful shutdown)
cmd/seed/     inserts sample nodes/users/topics
internal/
  api/        router, middleware, handlers, DTOs, response helpers
  auth/       bcrypt passwords + JWT
  config/     env-based config (godotenv)
  db/
    migrations/  versioned schema (golang-migrate)
    queries/     hand-written SQL (input to sqlc)
    sqlc/        generated, type-safe Go — DO NOT EDIT
    db.go        pgxpool connection
sqlc.yaml     sqlc configuration
docker-compose.yml   local Postgres 17
Makefile      common commands (run `make help`)
```

## Common commands

| Command | Purpose |
|---------|---------|
| `make run` | Start the API |
| `make migrate-up` / `make migrate-down` | Apply / roll back a migration |
| `make migrate-create name=foo` | Scaffold a new migration pair |
| `make sqlc` | Regenerate Go after editing SQL (**don't forget this**) |
| `make seed` | Insert sample data |
| `make db-up` / `make db-down` | Start / stop Postgres |
| `make tidy` | `go mod tidy` |

## The golden rule

After changing any `.sql` file in `internal/db/queries/`, run **`make sqlc`** to
regenerate `internal/db/sqlc/`. The generated files are never edited by hand.

## API surface (quick reference)

All under `/api`. ✳ = requires `Authorization: Bearer <token>`.

```
POST   /auth/register            POST /auth/login
GET    /nodes                    GET  /nodes/{name}      GET /nodes/{name}/topics
GET    /topics                   POST /topics ✳
GET    /topics/{id}              GET  /topics/{id}/replies   POST /topics/{id}/replies ✳
PUT    /topics/{id}/favorite ✳   DELETE /topics/{id}/favorite ✳
GET    /me ✳                     PUT  /me ✳
GET    /me/favorites ✳
GET    /me/notifications ✳       GET  /me/notifications/unread-count ✳
PUT    /me/notifications/{id}/read ✳   PUT /me/notifications/read-all ✳
GET    /users/{username}         GET  /users/{username}/topics
GET    /search?q=…
GET    /health   (outside /api)
```
