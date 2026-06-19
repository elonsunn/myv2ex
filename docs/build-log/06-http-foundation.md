# 06 · HTTP foundation

> 🌐 **English** · [中文](06-http-foundation.zh-CN.md)

**Commit:** `feat(backend): HTTP foundation`

## What this commit does

Adds the shared plumbing every HTTP handler will rely on — but *not* the handlers
or routes themselves yet:

- [`server.go`](../../backend/internal/api/server.go) — the `Server` struct that
  bundles dependencies.
- [`response.go`](../../backend/internal/api/response.go) — JSON read/write
  helpers and pagination parsing.
- [`dto.go`](../../backend/internal/api/dto.go) — the API's JSON shapes (DTOs) and
  the converters from DB rows.
- [`middleware.go`](../../backend/internal/api/middleware.go) — auth middleware
  and request-context helpers.
- [`helpers.go`](../../backend/internal/api/helpers.go) — small utilities (URL
  param parsing, error classification).

## Why now

Handlers are repetitive: parse input → run a query → shape JSON → handle errors.
Building these shared pieces first means each handler in the next commit stays
short and consistent, and we don't copy-paste boilerplate.

## How it's implemented

### Dependencies in one place: the `Server` struct

```go
type Server struct {
    cfg    config.Config
    pool   *pgxpool.Pool
    q      *sqlc.Queries
    tokens *auth.TokenManager
}
```

Every handler is a **method on `*Server`**, so it reaches config, the DB, queries,
and the token manager through `s.` instead of globals. This is idiomatic Go
dependency injection — easy to test, easy to follow.

### Consistent responses

[`response.go`](../../backend/internal/api/response.go) centralizes:

- `writeJSON(w, status, v)` and `writeError(w, status, msg)` — every endpoint
  returns the same JSON envelope and consistent error shape `{"error": "..."}`.
- `decodeJSON(r, &dst)` — parses request bodies and **rejects unknown fields**, so
  typos in client payloads are caught instead of silently ignored.
- `paginationParams(r)` — reads `?page=` / `?limit=` with sane defaults and a cap.

### The DTO pattern (important)

sqlc structs mirror the *database* (flat `author_id`, `pgtype` null-wrappers,
internal columns like `search_vector`). We don't want to leak that to the
frontend. So [`dto.go`](../../backend/internal/api/dto.go) defines **DTOs** — clean
structs describing exactly the JSON we want — plus converter functions:

```
sqlc row (DB shape) ──converter──▶ DTO (API shape) ──JSON──▶ frontend
```

For example a topic row's `author_id` / `author_username` / `author_avatar_url`
columns become a nested `author: { username, avatar }` object. Helpers like
`tsTime` and `int8Ptr` turn pgx null-wrappers into plain values / pointers. The
frontend's TypeScript types will mirror these DTOs one-to-one.

### Authentication middleware

[`middleware.go`](../../backend/internal/api/middleware.go) plugs in the auth
package from commit 05:

- `authMiddleware` — reads the `Authorization: Bearer <token>` header, validates
  the JWT, and stores the user id in the request **context**. No/invalid token →
  `401`, and the handler never runs. Use on routes that *require* login.
- `optionalAuth` — same parsing, but lets anonymous users through (for pages that
  show extra info when logged in, e.g. "have I favorited this?").
- `userIDFromContext` — how a handler later retrieves the authenticated id.

Context is Go's standard mechanism for passing request-scoped values down the call
chain without threading them through every function signature.

### Small helpers

[`helpers.go`](../../backend/internal/api/helpers.go) has `pathInt64` (parse a
numeric URL param), `isNotFound` (detect "no rows"), and `isUniqueViolation`
(detect Postgres error `23505`). Handlers use these to map errors to correct HTTP
status codes (`404`, `409`, …).

## How to verify

The package compiles, but there are no routes wired yet — that's the next commit.

```bash
cd backend && go build ./internal/api/...
```

## What's next

[07 · Handlers & routing](07-handlers-and-routes.md) — the actual endpoints, wired
together with chi.
