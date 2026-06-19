# 01 · Getting started

> 🌐 **English** · [中文](01-getting-started.zh-CN.md)

This guide gets the whole stack running on your machine. Take it slowly the first
time — understanding *why* each command exists is the point.

## Prerequisites

You need three tools installed:

| Tool | Check it's installed | Notes |
|------|----------------------|-------|
| **Go 1.26+** | `go version` | The backend language |
| **Node 22+** | `node -v` | Runs the frontend tooling |
| **Docker** | `docker --version` | We run Postgres in a container so you don't have to install it system-wide |

You do **not** need to install PostgreSQL, `sqlc`, or `migrate` manually — the
steps below handle those.

---

## Part 1 — The backend

All backend commands run from the `backend/` folder.

### 1. Configuration

```bash
cd backend
cp .env.example .env
```

`.env` holds settings the server reads at startup (database URL, JWT secret,
port). Open it and look — it's short. The defaults match the Docker database, so
you don't need to change anything to run locally.

> 🔒 `.env` is git-ignored because real deployments put secrets here. `.env.example`
> is the committed template.

### 2. Install the two Go CLI tools

```bash
make tools
```

This installs:
- **`sqlc`** — turns your SQL files into type-safe Go code.
- **`migrate`** — applies database migrations (versioned schema changes).

They install into `$(go env GOPATH)/bin`. If `make migrate-up` later says
"command not found", add that folder to your `PATH`:

```bash
fish_add_path (go env GOPATH)/bin     # fish
# or for bash/zsh:
export PATH="$PATH:$(go env GOPATH)/bin"
```

### 3. Start PostgreSQL

```bash
make db-up
```

This runs `docker compose up -d`, starting a Postgres 17 container named
`myv2ex_db` on port `5432` (see [`docker-compose.yml`](../backend/docker-compose.yml)).
Data is stored in a Docker volume so it survives restarts.

Check it's healthy: `docker compose ps`.

### 4. Create the tables (migrate)

```bash
make migrate-up
```

This runs the SQL in [`internal/db/migrations`](../backend/internal/db/migrations)
to create all the tables. Guide 02 explains migrations in depth.

### 5. Add sample data (seed)

```bash
make seed
```

This inserts demo nodes, three users (`demo`, `alice`, `bob`, all with password
`password123`), and a few topics with replies — so the site isn't empty.

### 6. Run the server

```bash
make run
```

You should see `listening on http://localhost:8080`. Test it:

```bash
curl http://localhost:8080/health
# {"status":"ok"}

curl http://localhost:8080/api/topics
# {"items":[...]}
```

Leave this running.

---

## Part 2 — The frontend

In a **second terminal**, from the `frontend/` folder:

```bash
cd frontend
npm install     # downloads React, Vite, etc. (first time only)
npm run dev
```

Vite prints a URL, usually http://localhost:5173. Open it.

The frontend reads `VITE_API_URL` from `frontend/.env` (default
`http://localhost:8080/api`) to know where the backend is.

### Try it out

1. You'll see the seeded topics on the home page.
2. Click **Sign in** and use `demo@v2ex.local` / `password123`.
3. Now you can create topics (**New**), reply, favorite, and see notifications.

---

## How the two servers talk (and CORS)

The browser app runs on `:5173` and calls the API on `:8080`. Because these are
different origins (different ports), the browser enforces **CORS** (Cross-Origin
Resource Sharing): the API must explicitly say "I allow requests from
`:5173`". The backend does this in [`router.go`](../backend/internal/api/router.go)
via the `cors.Handler` middleware, reading the allowed origin from `.env`
(`CORS_ORIGIN`). If you ever change the frontend's port, update that variable.

---

## Common commands cheat-sheet

From `backend/` (run `make help` to list all):

| Command | What it does |
|---------|--------------|
| `make db-up` / `make db-down` | Start / stop Postgres |
| `make migrate-up` / `make migrate-down` | Apply / roll back one migration |
| `make sqlc` | Regenerate Go code after changing SQL |
| `make seed` | Insert sample data |
| `make run` | Run the API server |

From `frontend/`:

| Command | What it does |
|---------|--------------|
| `npm run dev` | Dev server with hot reload |
| `npm run build` | Type-check + production build |

---

## Troubleshooting

- **`make migrate-up`: command not found: migrate** → add `$(go env GOPATH)/bin`
  to your PATH (see step 2).
- **Backend won't start: "ping database"** → is Docker running? Is the container
  up (`docker compose ps`)? Did you `cp .env.example .env`?
- **Frontend shows "Loading…" forever** → is the backend running on :8080? Open
  the browser dev tools → Network tab to see the failing request.
- **Reset the database** → `make db-down`, then `docker volume rm backend_pgdata`,
  then `make db-up && make migrate-up && make seed`.

➡️ Next: [02 · Backend: database & sqlc](02-backend-database.md)
