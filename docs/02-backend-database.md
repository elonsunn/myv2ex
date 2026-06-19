# 02 · Backend: database & sqlc

> 🌐 **English** · [中文](02-backend-database.zh-CN.md)

This is where the data lives. We'll cover three things:

1. **Schema design** — the tables and how they relate.
2. **Migrations** — how we create and version the schema.
3. **sqlc** — how we write plain SQL and get type-safe Go for free.

---

## 1. Schema design

The full schema is one file:
[`internal/db/migrations/0001_init.up.sql`](../backend/internal/db/migrations/0001_init.up.sql).
Open it alongside this guide.

The tables and their relationships:

```mermaid
erDiagram
    users   ||--o{ topics        : "writes"
    nodes   ||--o{ topics        : "groups"
    topics  ||--o{ replies       : "has"
    users   ||--o{ replies       : "writes"
    users   ||--o{ favorites     : "bookmarks"
    topics  ||--o{ favorites     : "is bookmarked"
    users   ||--o{ notifications : "receives"
```

Key design decisions and the ideas behind them:

### Primary keys & foreign keys
Every table has a `BIGSERIAL PRIMARY KEY id` (an auto-incrementing number). Rows
in one table point at another using a **foreign key**, e.g. `topics.author_id`
references `users.id`. The `REFERENCES users(id) ON DELETE CASCADE` clause means
"if a user is deleted, delete their topics too" — the database enforces this, so
we can't end up with a topic pointing at a user that doesn't exist.

### Denormalized counters
`topics.replies_count` and `nodes.topics_count` store a number we *could*
calculate by counting rows. We keep a running counter instead so listing pages
don't have to `COUNT(*)` on every request. The tradeoff: we must remember to
update the counter when we add a reply (we do this inside a transaction — see
guide 03). This "denormalization" is a classic performance pattern.

### Indexes
At the bottom of the schema you'll see `CREATE INDEX` statements. An index is
like a book's index — it lets Postgres find rows fast without scanning the whole
table. We add indexes on the columns we filter or sort by, e.g.
`idx_topics_node_id` (we list topics by node) and `idx_topics_last_active`
(we sort feeds by most-recent activity).

### Full-text search
This line is special:

```sql
search_vector tsvector GENERATED ALWAYS AS (
    to_tsvector('simple', title || ' ' || content)
) STORED
```

Postgres can index text for searching. `tsvector` is a pre-processed,
searchable form of the title + content. `GENERATED ALWAYS … STORED` means
Postgres keeps it in sync automatically whenever the row changes — we never set
it manually. The `idx_topics_search_vector` GIN index makes searching it fast.
The search query (in `topics.sql`) uses `@@ plainto_tsquery(...)` to match and
`ts_rank(...)` to order by relevance. This is real search, no extra service
needed.

---

## 2. Migrations

A **migration** is a versioned change to the database schema. Instead of editing
the database by hand, we write SQL files and apply them in order. This means
anyone (including future-you, or a teammate, or a server) can recreate the exact
same schema from scratch.

Each migration has two files:

```
0001_init.up.sql     # apply the change (CREATE TABLE …)
0001_init.down.sql   # undo it (DROP TABLE …)
```

We use the [`golang-migrate`](https://github.com/golang-migrate/migrate) tool:

```bash
make migrate-up          # apply all pending "up" migrations
make migrate-down        # roll back the most recent one
make migrate-create name=add_tags   # scaffold the next numbered pair
```

`migrate` records which migrations have run in a `schema_migrations` table, so
running `migrate-up` twice is safe — it skips already-applied ones.

> **Workflow when you change the schema:** create a *new* migration
> (`make migrate-create name=...`) rather than editing an old one. Old migrations
> are history; editing them would mean different databases drift out of sync.

---

## 3. sqlc — type-safe SQL

Here's the core idea, and it's a great one to internalize:

> **You write plain SQL queries. `sqlc` reads them (and your schema) and generates
> Go functions with exactly the right argument and return types.**

You get to learn and use real SQL, *and* the Go compiler catches mistakes like a
typo'd column or a wrong type — all without a heavyweight ORM hiding the queries.

### How it's wired

1. **Queries** live in [`internal/db/queries/`](../backend/internal/db/queries/),
   one file per table. Each query has an annotation:

   ```sql
   -- name: GetTopicByID :one
   SELECT t.id, t.title, ... FROM topics t
   JOIN users u ON u.id = t.author_id
   WHERE t.id = $1;
   ```
   - `GetTopicByID` becomes the Go function name.
   - `:one` means "returns a single row" (`:many` = slice, `:exec` = no rows).
   - `$1` is the first parameter.

2. **Config** is [`sqlc.yaml`](../backend/sqlc.yaml). It points sqlc at the schema
   (the migration files) and the queries, and says "generate `pgx/v5`-style Go".

3. **Generate**:
   ```bash
   make sqlc       # runs `sqlc generate`
   ```
   This writes [`internal/db/sqlc/`](../backend/internal/db/sqlc/). **You never
   edit those files by hand** — they're regenerated from your SQL. For the query
   above, sqlc produces:

   ```go
   func (q *Queries) GetTopicByID(ctx context.Context, id int64) (GetTopicByIDRow, error)
   ```

   Notice it figured out the parameter is `int64` and built a `GetTopicByIDRow`
   struct with a field for each selected column.

### The golden rule

**Whenever you change a `.sql` file, run `make sqlc`** to regenerate the Go code.
If you forget, the Go code won't match your SQL and you'll get compile errors
(which is sqlc doing its job — catching the mismatch).

### Why the timestamps look odd (`pgtype.Timestamptz`)

The generated structs use types like `pgtype.Timestamptz` and `pgtype.Int8`
instead of `time.Time` and `int64`. That's because Postgres columns can be
`NULL`, and these wrapper types can represent "no value" (`.Valid == false`).
We convert them into clean Go types in the API layer's DTO converters
([`internal/api/dto.go`](../backend/internal/api/dto.go)) — see the `tsTime`,
`tsTimePtr`, and `int8Ptr` helpers.

➡️ Next: [03 · Backend: the HTTP API](03-backend-api.md)
