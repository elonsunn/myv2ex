# 08 · Entrypoint & data seeder

> 🌐 **English** · [中文](08-entrypoint-and-seed.zh-CN.md)

**Commit:** `feat(backend): entrypoint & data seeder`

## What this commit does

Adds the two executables that make the backend usable, plus the backend README:

- [`cmd/api/main.go`](../../backend/cmd/api/main.go) — the program that wires
  everything together and starts the HTTP server.
- [`cmd/seed/main.go`](../../backend/cmd/seed/main.go) — inserts sample data so the
  app isn't empty.
- [`backend/README.md`](../../backend/README.md) — how to run the backend + an API
  cheat-sheet.

With this commit the backend is **complete and runnable end-to-end**.

## Why now

Up to here we built libraries (config, db, auth, api). A Go program needs a
`main()` to become an executable. We add it last, once everything it depends on
exists.

## How it's implemented

### Why `cmd/`

Go convention: each runnable program lives under `cmd/<name>/`. Here `cmd/api`
(the server) and `cmd/seed` (a one-off script) are two binaries that share the
same internal packages. `go run ./cmd/api` runs the server; `go run ./cmd/seed`
runs the seeder.

### The composition root: `cmd/api/main.go`

`main()` is where all the pieces are assembled (the "composition root"):

```go
cfg := config.Load()                  // 1. read env/.env
pool := db.Connect(ctx, cfg.DatabaseURL)   // 2. connect to Postgres
srv  := api.NewServer(cfg, pool)      // 3. build the Server (handlers)
http.ListenAndServe(addr, srv.Router())    // 4. serve
```

It also configures **timeouts** (read/write/idle) so a slow client can't hold a
connection forever, and does **graceful shutdown**: on Ctrl-C
(`signal.NotifyContext`) it stops accepting new requests and lets in-flight ones
finish before exiting. That's the difference between a toy server and one that
won't drop requests on deploy.

### The seeder: `cmd/seed/main.go`

A fresh database is empty, which makes the UI hard to explore. The seeder inserts:

- 6 nodes (tech, programming, jobs, qna, share, play),
- 3 users (`demo`, `alice`, `bob`) — all with password `password123`,
- a few topics with replies.

It's **idempotent**: it only inserts topics if none exist, so running
`make seed` repeatedly is safe. It reuses the same `internal` packages (config,
db, auth for hashing) as the server — no duplicated logic.

## How to verify

```bash
cd backend
go build ./...           # both binaries compile
make migrate-up          # schema (if not already applied)
make seed                # sample data
make run                 # starts http://localhost:8080

# in another terminal:
curl localhost:8080/health
curl localhost:8080/api/topics
curl -s -X POST localhost:8080/api/auth/login \
  -H 'content-type: application/json' \
  -d '{"email":"demo@v2ex.local","password":"password123"}'
```

The backend is now a working REST API. 🎉

## What's next

[09 · Frontend scaffold & API layer](09-frontend-scaffold.md) — start the React app
and the typed client that talks to this API.
