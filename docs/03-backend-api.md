# 03 · Backend: the HTTP API

> 🌐 **English** · [中文](03-backend-api.zh-CN.md)

This is the heart of the backend: the layer that turns HTTP requests into
database queries and JSON responses. We'll build up the mental model from the
outside in.

## The layers of a request

Every request flows through the same layers. Here's the file responsible for each:

```
HTTP request
   │
   ▼  router.go      — match the URL+method to a handler
   ▼  middleware      — logging, CORS, recover from panics, parse the auth token
   ▼  handlers_*.go   — the actual logic for this endpoint
   ▼  sqlc queries    — run SQL (from guide 02)
   ▼  dto.go          — convert DB rows into clean JSON
   ▼  response.go     — write the JSON + status code
HTTP response
```

## The `Server` struct — shared dependencies

[`internal/api/server.go`](../backend/internal/api/server.go) defines a `Server`
struct that holds everything the handlers need: the config, the database pool,
the sqlc `Queries`, and the JWT token manager.

```go
type Server struct {
    cfg    config.Config
    pool   *pgxpool.Pool
    q      *sqlc.Queries
    tokens *auth.TokenManager
}
```

Every handler is a **method on `*Server`** (e.g. `func (s *Server) handleGetTopic`).
This is the idiomatic Go way to do "dependency injection" — handlers reach their
dependencies through `s.` instead of using globals. It makes the code easy to
test and reason about.

## Routing with chi

[`internal/api/router.go`](../backend/internal/api/router.go) maps URLs to
handlers. chi is a thin layer over Go's standard `net/http`, so this is close to
"raw" Go:

```go
r.Route("/api", func(r chi.Router) {
    r.Post("/auth/register", s.handleRegister)
    r.Get("/nodes", s.handleListNodes)

    r.Group(func(r chi.Router) {          // these require login
        r.Use(s.authMiddleware)
        r.Post("/topics", s.handleCreateTopic)
    })
})
```

Two things to notice:
- **URL parameters** like `/topics/{id}` are read inside the handler with
  `chi.URLParam(r, "id")`.
- **Route groups** let us apply middleware (like "must be logged in") to a set of
  routes at once.

## Middleware — cross-cutting concerns

Middleware wraps every handler to do work that's common to many routes.
[`router.go`](../backend/internal/api/router.go) registers standard ones
(`RequestID`, `RealIP`, `Logger`, `Recoverer`, `cors`), and
[`middleware.go`](../backend/internal/api/middleware.go) defines our auth ones:

- **`authMiddleware`** — reads the `Authorization: Bearer <token>` header,
  validates the JWT, and if valid stores the user's ID in the request
  *context*. If there's no valid token it returns `401 Unauthorized` and the
  handler never runs. Use this for routes that *require* login.
- **`optionalAuth`** — same, but doesn't reject anonymous users. Used for routes
  that work logged-out but show extra info when logged in (e.g. whether you've
  favorited a topic).

Inside a handler, `s.userIDFromContext(r)` retrieves the authenticated user's ID
that the middleware stashed.

> **Context** is Go's standard way to pass request-scoped values (and cancellation)
> down a call chain without adding parameters everywhere.

## Authentication: passwords & JWT

Two files in [`internal/auth`](../backend/internal/auth/):

- **`password.go`** — `HashPassword` / `CheckPassword` using **bcrypt**. We never
  store raw passwords; we store a one-way hash. bcrypt is deliberately slow to
  resist brute-forcing.
- **`jwt.go`** — `TokenManager.Generate` / `Parse`. On login we create a **JWT**
  (JSON Web Token) signed with our secret, with the user's ID as the subject and
  an expiry. The client stores it and sends it on future requests. Because it's
  signed, the server can trust it without storing sessions in the database — this
  is **stateless auth**.

The flow:

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Server
    C->>S: POST /api/auth/login {email, password}
    S->>S: look up user, bcrypt-compare password
    S->>S: generate signed JWT (sub = user id)
    S-->>C: { token, user }
    Note over C: stores token in localStorage
    C->>S: GET /api/me  (Authorization: Bearer <token>)
    S->>S: authMiddleware verifies signature + expiry
    S-->>C: { ...user }
```

See [`handlers_auth.go`](../backend/internal/api/handlers_auth.go).

## Writing JSON responses

[`response.go`](../backend/internal/api/response.go) has small helpers used by
every handler:
- `writeJSON(w, status, data)` — marshal and write JSON with a status code.
- `writeError(w, status, message)` — consistent error shape `{"error": "..."}`.
- `decodeJSON(r, &dst)` — parse the request body, rejecting unknown fields.
- `paginationParams(r)` — read `?page=` and `?limit=`, with sane defaults/caps.

Centralizing these means every endpoint behaves consistently.

## DTOs — shaping the JSON

This is a pattern worth understanding well. The sqlc structs match the *database*.
But we don't want to leak database shapes (internal columns, NULL wrappers, flat
`author_id`) to the frontend. So [`dto.go`](../backend/internal/api/dto.go)
defines **DTOs** (Data Transfer Objects): clean structs that describe exactly the
JSON we want, plus converter functions that map a DB row → DTO.

For example, the DB row has `author_id`, `author_username`, `author_avatar_url`
as flat columns; the DTO nests them into an `author: { username, avatar }`
object. The frontend's TypeScript types (guide 04) mirror these DTOs one-to-one.

```
sqlc row (DB shape)  ──converter──▶  DTO (API shape)  ──JSON──▶  TS interface (frontend)
```

## Transactions — all-or-nothing changes

Some operations must change several rows together or not at all. Posting a reply
([`handlers_replies.go`](../backend/internal/api/handlers_replies.go)) does three
things:
1. insert the reply,
2. bump the topic's `replies_count` and `last_replied_at`,
3. create a notification for the topic's author.

If step 3 failed after step 1 succeeded, the counts would be wrong. A
**transaction** makes them atomic:

```go
tx, _ := s.pool.Begin(ctx)
defer tx.Rollback(ctx)      // safety net if we return early
qtx := s.q.WithTx(tx)       // run queries inside the transaction
// ... the three queries via qtx ...
tx.Commit(ctx)              // all succeed together, or none do
```

If anything fails before `Commit`, the deferred `Rollback` undoes everything.

## Error handling conventions

[`helpers.go`](../backend/internal/api/helpers.go) has helpers like `isNotFound`
(detects "no rows") and `isUniqueViolation` (detects a duplicate, Postgres error
`23505`). Handlers use these to return the right HTTP status — `404` for missing
data, `409` for "username already taken", `400` for bad input, etc. Returning
correct status codes is part of designing a good API.

## A tour of the handlers

| File | Endpoints |
|------|-----------|
| [`handlers_auth.go`](../backend/internal/api/handlers_auth.go) | register, login, get/update own profile, view a user |
| [`handlers_nodes.go`](../backend/internal/api/handlers_nodes.go) | list nodes, node detail, topics in a node |
| [`handlers_topics.go`](../backend/internal/api/handlers_topics.go) | list topics, topic detail, create topic |
| [`handlers_replies.go`](../backend/internal/api/handlers_replies.go) | list replies, post a reply (transaction) |
| [`handlers_favorites.go`](../backend/internal/api/handlers_favorites.go) | favorite/unfavorite, list favorites |
| [`handlers_notifications.go`](../backend/internal/api/handlers_notifications.go) | list, unread count, mark read |
| [`handlers_search.go`](../backend/internal/api/handlers_search.go) | full-text search |

They all follow the same shape: read input → validate → run query → convert to
DTO → write JSON. Once you've read two of them, the rest are familiar.

## The entrypoint

[`cmd/api/main.go`](../backend/cmd/api/main.go) wires it all together: load
config, connect to the database, build the `Server`, and start an `http.Server`
with sensible timeouts and **graceful shutdown** (on Ctrl-C it stops accepting
new requests and lets in-flight ones finish).

➡️ Next: [04 · Frontend: React app](04-frontend.md)
