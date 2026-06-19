# 06 · Next steps & exercises

> 🌐 **English** · [中文](06-next-steps.zh-CN.md)

You now have a working fullstack app and a mental model of how it fits together.
The fastest way to *cement* that knowledge is to change it. Below are exercises
ordered from easiest to hardest. For each, the goal is to touch the layers
yourself — you've seen the pattern in guide 05.

## How to add any feature (the recipe)

Most features follow the same checklist across the stack:

1. **DB** — add/modify a table? Write a new migration (`make migrate-create name=…`),
   then `make migrate-up`.
2. **Query** — add the SQL in `internal/db/queries/`, then `make sqlc` to
   regenerate Go.
3. **DTO** — add/extend a DTO + converter in `internal/api/dto.go`.
4. **Handler** — write the handler in `internal/api/handlers_*.go`.
5. **Route** — register it in `internal/api/router.go` (auth or public?).
6. **Frontend type** — mirror the DTO in `src/api/types.ts`.
7. **Frontend client** — add the function in `src/api/client.ts`.
8. **UI** — use it in a component/page.

Keep this list next to you for the exercises.

---

## 🟢 Warm-ups (1–2 layers)

1. **Show join date on profiles.** The data is already there (`users.created_at`).
   Add it to the user DTO/type and render it on
   [`ProfilePage.tsx`](../frontend/src/pages/ProfilePage.tsx). *(Layers: DTO, type, UI.)*

2. **Character counter on the reply box.** Pure frontend — add a live count under
   the textarea in [`TopicPage.tsx`](../frontend/src/pages/TopicPage.tsx).

3. **Validate topic length on the backend.** Reject topics whose content is over,
   say, 10,000 characters in `handleCreateTopic`, returning `400`. *(Layers: handler.)*

---

## 🟡 Full-stack features (all layers)

4. **Edit your own topic.** Add an `UpdateTopic` query (only where
   `author_id = $currentUser`), a `PUT /api/topics/{id}` handler, and an edit form
   on the topic page. Enforce ownership on the *backend*.

5. **Reply count badge per node.** You already store `topics_count`; add a
   `replies_count`-style aggregate or show topic counts on the home sidebar.

6. **Pagination "next/prev" wired to the URL.** The backend already paginates
   (`?page=`). Make [`Pager.tsx`](../frontend/src/components/Pager.tsx) update the
   URL query string so pages are shareable/bookmarkable.

7. **"Hot" topics sort.** Add a query that orders topics by recent reply activity
   and a tab on the home page to switch sorts.

---

## 🔴 Deeper challenges

8. **Soft-delete topics.** Add a `deleted_at` column (migration), filter it out of
   list queries, and add a delete endpoint. Learn why soft-delete is often
   preferred over hard `DELETE`.

9. **Rate limiting.** Add middleware that limits how often a user can post, to
   prevent spam. Good practice with the middleware pattern.

10. **Write tests.** Add Go tests for a handler using a test database, and a
    component test for a React page. Testing is where the `Server`-struct and
    typed-API-client designs pay off.

11. **Deploy it.** Containerize the backend (a `Dockerfile`), build the frontend
    (`npm run build`) and serve the static files, and run Postgres as a managed
    service. You'll hit real-world concerns: environment config, migrations on
    deploy, and serving the SPA.

---

## Concepts worth studying next

These are the natural "level-ups" from what this project teaches:

- **SQL & indexing** — run `EXPLAIN ANALYZE` on the list/search queries to see how
  Postgres uses your indexes.
- **Auth hardening** — refresh tokens, token revocation, HttpOnly cookies vs
  `localStorage` (and the XSS/CSRF tradeoffs).
- **Caching** — add HTTP caching headers, or a cache layer for hot reads.
- **Observability** — structured logging, metrics, tracing a request across layers.
- **CI/CD** — run `make sqlc` + `go build` + `npm run build` + tests on every push.

---

## Where to look when you're stuck

| Question | File |
|----------|------|
| "What endpoints exist?" | [`router.go`](../backend/internal/api/router.go) |
| "What does this endpoint return?" | [`dto.go`](../backend/internal/api/dto.go) + [`types.ts`](../frontend/src/api/types.ts) |
| "What SQL runs?" | [`internal/db/queries/`](../backend/internal/db/queries/) |
| "How does login work?" | [`handlers_auth.go`](../backend/internal/api/handlers_auth.go) + [`auth/`](../backend/internal/auth/) |
| "How does the UI fetch data?" | [`client.ts`](../frontend/src/api/client.ts) + [`useAsync.ts`](../frontend/src/lib/useAsync.ts) |

You've got the whole map now. Pick an exercise and start changing things — that's
how it sticks.

⬅️ Back to the [README](../README.md)
