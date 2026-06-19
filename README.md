# myv2ex — A V2EX clone for learning fullstack development

> 🌐 **English** · [中文](README.zh-CN.md)

This is a small but complete community forum (inspired by [V2EX](https://www.v2ex.com))
built to **learn how a real fullstack web app fits together**:

- **Backend** — Go (standard library + [chi](https://github.com/go-chi/chi) router + [sqlc](https://sqlc.dev) for type-safe SQL) talking to **PostgreSQL**.
- **Frontend** — **React + TypeScript** built with [Vite](https://vite.dev), talking to the backend over a JSON REST API.

It implements the core of V2EX: users & auth, nodes (categories), topics, replies,
favorites, notifications, and full-text search.

---

## 📚 Learning path

Read these in order. Each one explains both *what* the code does and *why* it's
structured that way.

| #  | Guide | What you'll learn |
|----|-------|-------------------|
| 00 | [Overview & architecture](docs/00-overview.md) | How the frontend, backend and database talk to each other |
| 01 | [Getting started](docs/01-getting-started.md) | Install tools, run the database, backend and frontend |
| 02 | [Backend: database & sqlc](docs/02-backend-database.md) | Schema design, migrations, and generating type-safe Go from SQL |
| 03 | [Backend: the HTTP API](docs/03-backend-api.md) | Routing, middleware, JSON handlers, JWT auth, transactions |
| 04 | [Frontend: React app](docs/04-frontend.md) | Routing, the API client, auth context, data fetching, pages |
| 05 | [Feature walkthrough](docs/05-feature-walkthrough.md) | Trace "posting a reply" through every layer end-to-end |
| 06 | [Next steps & exercises](docs/06-next-steps.md) | Ideas to extend the project and deepen your understanding |

---

## 🗂 Project layout

```
myv2ex/
├── docs/             # the learning guides above
├── backend/          # Go API server
│   ├── cmd/
│   │   ├── api/       # main entrypoint (the HTTP server)
│   │   └── seed/      # inserts sample data
│   ├── internal/
│   │   ├── api/       # HTTP layer: router, middleware, handlers, DTOs
│   │   ├── auth/      # password hashing + JWT
│   │   ├── config/    # env-based configuration
│   │   └── db/        # connection pool, SQL migrations, queries, generated code
│   ├── docker-compose.yml   # local Postgres
│   ├── Makefile             # common commands
│   └── sqlc.yaml            # sqlc configuration
└── frontend/         # React + TypeScript (Vite) app
    └── src/
        ├── api/       # typed API client + shared types
        ├── auth/      # auth context (login state)
        ├── components/# reusable UI (Layout, TopicList, Avatar, …)
        ├── lib/       # small helpers (useAsync hook, formatting)
        └── pages/     # one component per route
```

---

## 🚀 Quick start (TL;DR)

You need **Go 1.26+**, **Node 22+**, and **Docker**. Then:

```bash
# 1. Backend: start Postgres, create tables, add sample data
cd backend
cp .env.example .env
make tools          # installs sqlc + golang-migrate (one-time)
make db-up          # starts Postgres in Docker
make migrate-up     # creates the tables
make seed           # adds demo users + topics
make run            # starts the API on http://localhost:8080

# 2. Frontend (in a second terminal)
cd frontend
npm install
npm run dev         # opens http://localhost:5173
```

Open http://localhost:5173 and sign in with **`demo@v2ex.local` / `password123`**.

Full details are in [docs/01-getting-started.md](docs/01-getting-started.md).

---

## 🐳 Run with Docker (no Go/Node needed)

If you just want the whole thing running with **one command**, the repo ships a
[`docker-compose.yml`](docker-compose.yml) that builds and runs all three pieces —
PostgreSQL, the Go API, and the React app served by nginx:

```bash
docker compose up --build        # build images + start everything
```

Then open **http://localhost:5173** and sign in with `demo@v2ex.local` / `password123`.

On first start the backend container automatically **runs migrations and seeds**
the sample data, so there are no extra steps. The frontend's nginx proxies
`/api` to the backend, so everything is same-origin (no CORS to configure).

| What | Command |
|------|---------|
| Start (rebuild if code changed) | `docker compose up --build` |
| Start in the background | `docker compose up -d` |
| **Stop everything** (no PID hunting) | `docker compose down` |
| Stop **and wipe the database** | `docker compose down -v` |
| Follow logs | `docker compose logs -f` |
| List container status | `docker compose ps` |

> 💡 **No more orphan processes.** Because every service is a container,
> `docker compose down` cleanly stops all of them — you never need to find a
> PID with `lsof` or `kill` a stray `go run` / `npm run dev` again.

You can override the Postgres credentials, `JWT_SECRET`, etc. by copying
[`.env.example`](.env.example) to `.env` (compose reads it automatically).
