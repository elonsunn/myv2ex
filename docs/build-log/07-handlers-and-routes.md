# 07 · Handlers & routing

> 🌐 **English** · [中文](07-handlers-and-routes.zh-CN.md)

**Commit:** `feat(backend): handlers & routing`

## What this commit does

Implements every API endpoint and wires the URL map that connects them — this is
the commit where the backend becomes a **working API**:

- [`router.go`](../../backend/internal/api/router.go) — the chi router: middleware
  stack + every route.
- `handlers_*.go` — the logic for each feature area:
  [auth](../../backend/internal/api/handlers_auth.go),
  [nodes](../../backend/internal/api/handlers_nodes.go),
  [topics](../../backend/internal/api/handlers_topics.go),
  [replies](../../backend/internal/api/handlers_replies.go),
  [favorites](../../backend/internal/api/handlers_favorites.go),
  [notifications](../../backend/internal/api/handlers_notifications.go),
  [search](../../backend/internal/api/handlers_search.go).

## Why now

The foundation from commit 06 (Server, DTOs, middleware, helpers) is in place, so
each handler can be short and focused. The router must ship together with the
handlers it references — that's why they're one commit.

## How it's implemented

### The router: URL → handler

[`router.go`](../../backend/internal/api/router.go) uses [chi](https://github.com/go-chi/chi),
a thin layer over the standard `net/http`. First a middleware stack runs on every
request:

```go
r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger,
       middleware.Recoverer)   // logging, panic recovery, request ids
r.Use(cors.Handler(...))       // allow the frontend origin (CORS)
```

Then routes are grouped by whether they need auth:

```go
r.Route("/api", func(r chi.Router) {
    r.Post("/auth/register", s.handleRegister)   // public
    r.Get("/topics", s.handleListTopics)          // public

    r.Group(func(r chi.Router) {                  // login required
        r.Use(s.authMiddleware)
        r.Post("/topics", s.handleCreateTopic)
        r.Post("/topics/{id}/replies", s.handleCreateReply)
        // ...favorites, notifications, profile updates
    })
})
```

`{id}`/`{name}` are URL params read with `chi.URLParam`. Some read-only routes use
`optionalAuth` so they work logged-out but add personalized fields when logged in.

### Anatomy of a handler

Every handler follows the same shape, which makes them easy to read once you've
seen one:

1. **read input** — URL params, query string (`paginationParams`), and/or JSON
   body (`decodeJSON`);
2. **validate** — return `400` on bad input (e.g. username regex, password length,
   non-empty content);
3. **run the query** — call a sqlc function via `s.q`;
4. **map errors** — `isNotFound` → `404`, `isUniqueViolation` → `409`;
5. **convert + respond** — DB row → DTO → `writeJSON`.

### Highlights per area

- **auth** ([handlers_auth.go](../../backend/internal/api/handlers_auth.go)) —
  register hashes the password and returns `409` on a duplicate username/email;
  login returns the **same** error for "unknown user" and "wrong password" (so you
  can't probe which emails exist); both return `{ token, user }`.
- **topics** — creating a topic validates the title and that the node exists, then
  bumps `topics_count`.
- **replies** ([handlers_replies.go](../../backend/internal/api/handlers_replies.go))
  — uses a **transaction** to insert the reply, bump the topic's counter, and
  create a notification atomically (detailed in
  [learning guide 05](../05-feature-walkthrough.md)).
- **favorites** — returns `204 No Content` (success with nothing to return).
- **search** — requires `?q=` and calls the full-text `SearchTopics` query.

### Correct status codes are part of the design

`200` (ok), `201` (created), `204` (no content), `400` (bad input), `401`
(unauthenticated), `404` (missing), `409` (conflict). Returning the right one is
what makes the API predictable to a frontend.

## How to verify

```bash
cd backend && go build ./...        # whole module compiles now
# once the server runs (commit 08):
curl localhost:8080/api/topics
curl localhost:8080/api/search?q=postgres
```

## What's next

[08 · Entrypoint & data seeder](08-entrypoint-and-seed.md) — `main()` to actually
start the server, and a seeder for sample data.
