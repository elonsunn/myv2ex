# 00 · Overview & architecture

> 🌐 **English** · [中文](00-overview.zh-CN.md)

This guide gives you the mental model for the whole project. Read it once, then
refer back to it as you go through the others.

## What is a "fullstack" app?

Our app has three independent pieces that run as separate processes:

```mermaid
flowchart LR
    Browser["🧑 Browser<br/>(React app)"] -- "HTTP + JSON" --> API["⚙️ Go API server<br/>:8080"]
    API -- "SQL" --> DB[("🐘 PostgreSQL<br/>:5432")]
```

1. **The database (PostgreSQL)** stores all the data: users, topics, replies, etc.
   It knows nothing about HTTP or React.
2. **The backend (Go API)** is the only thing that talks to the database. It
   exposes a **REST API**: URLs like `GET /api/topics` that return JSON. It also
   enforces the rules (you must be logged in to post, passwords are hashed, etc.).
3. **The frontend (React)** runs in the user's browser. It never touches the
   database directly — it only calls the backend's API and renders the results.

This separation is the single most important idea in fullstack development. Each
layer has one job and a clear boundary with its neighbours.

## Why this split?

- **The browser can't be trusted.** Anyone can open dev tools and change the
  JavaScript. So all security and validation must happen on the backend.
- **Different languages for different jobs.** Go is great for fast, concurrent
  servers. React is great for interactive UIs. Each layer uses the best tool.
- **You can change one without rewriting the others.** You could replace the
  React app with a mobile app and the backend wouldn't change.

## The request lifecycle (the most important flow)

When you click a topic in the UI, here's what happens:

```mermaid
sequenceDiagram
    participant U as Browser (React)
    participant A as Go API
    participant D as PostgreSQL
    U->>A: GET /api/topics/1   (with auth token if logged in)
    A->>A: middleware: logging, CORS, parse token
    A->>D: SELECT ... FROM topics JOIN users JOIN nodes WHERE id=1
    D-->>A: one row
    A->>A: convert DB row → clean JSON "DTO"
    A-->>U: 200 OK  { "id":1, "title":"…", "author":{…} }
    U->>U: React renders the topic
```

Every feature in the app is a variation of this flow. Once you understand it
once (guide 05 traces it in detail), the rest is repetition.

## The technology choices, briefly

| Layer | Choice | Why for learning |
|-------|--------|------------------|
| DB | PostgreSQL | The most popular open-source relational DB; teaches SQL, indexes, full-text search |
| DB access | **sqlc** | You write plain SQL; it generates type-safe Go. You learn SQL *and* get safety, without hiding what's happening (unlike a heavy ORM) |
| Router | **chi** | Tiny, idiomatic, uses Go's standard `net/http`. You learn the real standard library, not a framework that hides it |
| Auth | **JWT** | Stateless tokens — the most common API auth pattern |
| Frontend build | **Vite** | Instant dev server with hot reload |
| Frontend | **React + TypeScript** | The most in-demand UI stack; TypeScript catches mistakes before you run |
| Routing | **React Router** | The standard client-side router |

## Where data "lives" at each layer

The same topic exists in three shapes — this is normal and intentional:

- **In Postgres**: a row in the `topics` table with `author_id` (a number) and a
  `search_vector` column.
- **In Go**: first a generated struct that matches the table, then a hand-written
  **DTO** (Data Transfer Object) that shapes the clean JSON (nested `author`
  object, no internal columns like `search_vector`).
- **In React**: a TypeScript `interface` that matches that JSON exactly.

Keeping these as separate types (instead of leaking the database shape all the
way to the UI) is what keeps each layer changeable.

➡️ Next: [01 · Getting started](01-getting-started.md)
