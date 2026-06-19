# 03 · Database schema & migrations

> 🌐 **English** · [中文](03-database-schema.zh-CN.md)

**Commit:** `feat(backend): database schema & migrations`

## What this commit does

Defines the entire database schema as a versioned **migration**, and adds the Go
code that opens a connection pool to Postgres:

- [`internal/db/migrations/0001_init.up.sql`](../../backend/internal/db/migrations/0001_init.up.sql) — creates all tables, indexes, and the full-text search column.
- [`internal/db/migrations/0001_init.down.sql`](../../backend/internal/db/migrations/0001_init.down.sql) — drops them (the exact reverse).
- [`internal/db/db.go`](../../backend/internal/db/db.go) — `Connect()` returns a `pgxpool.Pool`.

## Why now

Data modelling comes before any query or handler — everything else is built on the
shape of these tables. Doing it as a migration (rather than clicking around in a
GUI) means the schema is code: reviewable, repeatable, and recreatable on any
machine.

## How it's implemented

### Why migrations instead of editing the DB by hand

A migration is a pair of SQL files: `up` applies a change, `down` reverses it.
They're numbered so they always run in the same order. The
[`golang-migrate`](https://github.com/golang-migrate/migrate) tool records which
ones have run in a `schema_migrations` table, so:

- a teammate (or a fresh CI run, or production) gets the identical schema by
  running `make migrate-up`;
- running it twice is safe — applied migrations are skipped;
- you can roll back the last step with `make migrate-down`.

### The tables (and the ideas behind them)

```mermaid
erDiagram
    users  ||--o{ topics        : writes
    nodes  ||--o{ topics        : groups
    topics ||--o{ replies       : has
    users  ||--o{ replies       : writes
    users  ||--o{ favorites     : bookmarks
    topics ||--o{ favorites     : bookmarked
    users  ||--o{ notifications : receives
```

Decisions worth calling out (all visible in the `up.sql`):

- **Foreign keys with `ON DELETE CASCADE`** keep the data consistent — a reply
  can't reference a topic that doesn't exist, and deleting a user cleans up their
  rows.
- **Denormalized counters** (`topics.replies_count`, `nodes.topics_count`) avoid
  `COUNT(*)` on every list request; we keep them updated when rows are added.
- **Indexes** on the columns we filter/sort by (`node_id`, `author_id`, last
  activity) keep list pages fast.
- **Full-text search built into Postgres:**
  ```sql
  search_vector tsvector GENERATED ALWAYS AS (
      to_tsvector('simple', title || ' ' || content)
  ) STORED
  ```
  Postgres maintains this searchable form of each topic automatically, and a GIN
  index makes querying it fast — real search with no extra service.

### The connection pool

[`db.go`](../../backend/internal/db/db.go)'s `Connect()` opens a **pool** of
connections with `pgxpool` (max 10) and pings to fail fast if the database is
unreachable. A pool lets many concurrent HTTP requests share a bounded set of
connections instead of opening one per request.

## How to verify

```bash
cd backend
make migrate-up          # creates the tables
# inspect them:
docker compose exec db psql -U v2ex -d v2ex -c '\dt'
make migrate-down        # rolls the migration back (optional)
```

## What's next

[04 · SQL queries & sqlc-generated code](04-sqlc-queries.md) — write plain SQL and
turn it into type-safe Go.
