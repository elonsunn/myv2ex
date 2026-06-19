# 04 · SQL queries & sqlc-generated code

> 🌐 **English** · [中文](04-sqlc-queries.zh-CN.md)

**Commit:** `feat(backend): SQL queries & sqlc-generated code`

## What this commit does

Adds the hand-written SQL queries and the type-safe Go that
[sqlc](https://sqlc.dev) generates from them:

- [`internal/db/queries/`](../../backend/internal/db/queries/) — one `.sql` file
  per table (users, nodes, topics, replies, favorites, notifications). **Written
  by hand.**
- [`internal/db/sqlc/`](../../backend/internal/db/sqlc/) — `models.go`,
  `querier.go`, and a `*.sql.go` per query file. **Generated — never edited by
  hand.**

## Why now

We have tables (commit 03) but no way to read or write them from Go. sqlc gives us
that bridge before we build the HTTP layer that will call these functions.

## How it's implemented

### The core idea

> Write plain SQL. sqlc reads your schema + queries and generates Go functions
> with exactly the right parameter and return types.

You learn real SQL *and* get compile-time safety, without an ORM hiding the
queries. If a query's columns don't match how Go uses them, the build fails — the
mismatch is caught early.

### Writing a query

Each query is annotated so sqlc knows the function name and shape, e.g. in
[`topics.sql`](../../backend/internal/db/queries/topics.sql):

```sql
-- name: GetTopicByID :one
SELECT t.id, t.title, t.content, ...,
       u.username AS author_username, n.name AS node_name
FROM topics t
JOIN users u ON u.id = t.author_id
JOIN nodes n ON n.id = t.node_id
WHERE t.id = $1;
```

- `GetTopicByID` → the Go function name.
- `:one` → returns a single row (`:many` → a slice, `:exec` → nothing).
- `$1` → the first parameter.

Notable queries: `SearchTopics` uses `plainto_tsquery` + `ts_rank` against the
`search_vector` for relevance-ranked full-text search; `TouchTopicOnReply` bumps
the denormalized counter and `last_replied_at`.

### Generating the Go

[`sqlc.yaml`](../../backend/sqlc.yaml) (added in commit 02) points sqlc at the
schema (the migration files) and the queries, and asks for `pgx/v5`-style output.
Then:

```bash
make sqlc        # runs `sqlc generate`
```

For the query above, sqlc produces a `GetTopicByIDRow` struct (one field per
selected column) and:

```go
func (q *Queries) GetTopicByID(ctx context.Context, id int64) (GetTopicByIDRow, error)
```

### About the generated types

pgx maps nullable columns to wrapper types like `pgtype.Timestamptz` and
`pgtype.Int8` (which can represent `NULL` via a `.Valid` flag). That's why the
generated structs don't use plain `time.Time`/`int64`. We convert these into clean
Go/JSON values in the API layer (commit 06).

### The golden rule

**Whenever you edit a `.sql` file, run `make sqlc`.** The `internal/db/sqlc/`
files are a build output of your SQL — committing them keeps the repo buildable
without requiring everyone to install sqlc, but you regenerate (never hand-edit)
them.

## How to verify

```bash
cd backend
make sqlc            # regenerates internal/db/sqlc/ (no diff if unchanged)
go build ./...       # the generated code compiles
```

## What's next

[05 · Authentication](05-authentication.md) — hashing passwords and issuing JWTs.
