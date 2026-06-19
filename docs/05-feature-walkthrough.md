# 05 · Feature walkthrough: posting a reply

> 🌐 **English** · [中文](05-feature-walkthrough.zh-CN.md)

The best way to understand a fullstack app is to follow **one feature through
every layer**. We'll trace what happens when a logged-in user posts a reply to a
topic. This touches auth, the API client, routing, middleware, a transaction, and
notifications — almost everything in the project.

Keep these files open as you read:
- Frontend: [`TopicPage.tsx`](../frontend/src/pages/TopicPage.tsx),
  [`client.ts`](../frontend/src/api/client.ts)
- Backend: [`router.go`](../backend/internal/api/router.go),
  [`middleware.go`](../backend/internal/api/middleware.go),
  [`handlers_replies.go`](../backend/internal/api/handlers_replies.go)
- DB: [`queries/replies.sql`](../backend/internal/db/queries/replies.sql)

## The big picture

```mermaid
sequenceDiagram
    autonumber
    participant U as User
    participant RC as TopicPage (React)
    participant AC as API client
    participant MW as authMiddleware
    participant H as handleCreateReply
    participant DB as PostgreSQL

    U->>RC: types reply, clicks "Reply"
    RC->>AC: api.createReply(topicId, content)
    AC->>MW: POST /api/topics/3/replies  (Bearer token)
    MW->>MW: verify JWT → put userID in context
    MW->>H: call handler
    H->>DB: BEGIN
    H->>DB: INSERT reply
    H->>DB: UPDATE topic counters
    H->>DB: INSERT notification (for topic author)
    H->>DB: COMMIT
    H-->>AC: 201 Created { reply }
    AC-->>RC: Reply object
    RC->>RC: refetch replies → re-render list
```

Now step by step.

## Step 1 — The user submits the form (React)

In [`TopicPage.tsx`](../frontend/src/pages/TopicPage.tsx) there's a reply form,
shown only when `user` is set (otherwise we show "Sign in to reply"). On submit:

```tsx
async function submitReply(e) {
  e.preventDefault();
  await api.createReply(topic.id, content);
  setContent("");
  reload();           // refetch the replies
}
```

Notice the frontend doesn't trust itself for security — it hides the form for
logged-out users as a *convenience*, but the real enforcement is on the backend.

## Step 2 — The API client makes the HTTP call

`api.createReply` in [`client.ts`](../frontend/src/api/client.ts) is a thin typed
wrapper:

```ts
createReply: (topicId: number, content: string) =>
  request<Reply>(`/topics/${topicId}/replies`, {
    method: "POST",
    body: { content },
  }),
```

The shared `request()` function automatically adds the
`Authorization: Bearer <token>` header (because we're logged in) and sets the
JSON content type. The token came from logging in earlier and lives in
`localStorage`.

## Step 3 — Routing & middleware (backend)

The request hits the Go server. In
[`router.go`](../backend/internal/api/router.go) this route is inside the
authenticated group:

```go
r.Group(func(r chi.Router) {
    r.Use(s.authMiddleware)
    r.Post("/topics/{id}/replies", s.handleCreateReply)
})
```

So **before** the handler runs, `authMiddleware`
([middleware.go](../backend/internal/api/middleware.go)) executes:
- reads the `Bearer` token,
- verifies its signature and expiry with the JWT manager,
- extracts the user id and stores it in the request context.

If the token were missing or invalid, the middleware would return `401` and
`handleCreateReply` would never run. **This is the real security boundary.**

## Step 4 — The handler does the work in a transaction

[`handleCreateReply`](../backend/internal/api/handlers_replies.go):

1. Reads `userID := s.userIDFromContext(r)` (put there by the middleware).
2. Reads the topic id from the URL (`chi.URLParam`).
3. Decodes and validates the JSON body (`content` must not be empty).
4. Runs the **transaction** so the three writes are atomic:

```go
tx, _ := s.pool.Begin(ctx)
defer tx.Rollback(ctx)
qtx := s.q.WithTx(tx)

reply, _ := qtx.CreateReply(ctx, ...)          // 1. insert the reply
qtx.TouchTopicOnReply(ctx, topicID)            // 2. replies_count++, last_replied_at=now
if topic.AuthorID != userID {                  // 3. notify the author (not yourself)
    qtx.CreateNotification(ctx, ...)
}
tx.Commit(ctx)
```

If any step errored, the deferred `Rollback` would undo all of them — you'd never
get a reply counted but not stored. (Guide 03 explains transactions.)

The SQL these call is in
[`queries/replies.sql`](../backend/internal/db/queries/replies.sql), turned into
type-safe Go by sqlc (guide 02).

## Step 5 — Shape the response and send it

The handler converts the new reply row into a `ReplyDTO`
([dto.go](../backend/internal/api/dto.go)) and writes
`201 Created` with the JSON body. The `201` status specifically means "created a
new resource" — using the right status code is good API design.

## Step 6 — React updates the UI

Back in `TopicPage`, the `await` resolves. We clear the textarea and call
`reload()`, which re-runs the `useAsync` that fetches the replies — so the new
reply (and the bumped count) appear. React only re-renders what changed; there's
no full page reload.

## What you just saw, summarized

A single feature exercised:
- **Auth** (token created at login, verified by middleware),
- **Routing** on both client and server,
- **Validation** at the trusted boundary (the backend),
- **A database transaction** keeping related writes consistent,
- **The DTO pattern** giving clean, typed data end-to-end,
- **React data refetching** to reflect the change.

Every other feature (create topic, favorite, notifications, search) is the same
skeleton with different queries. If you can read this trace comfortably, you
understand the app.

### Try it yourself
Trace **"favoriting a topic"** the same way:
1. Find the button in [`TopicPage.tsx`](../frontend/src/pages/TopicPage.tsx).
2. Find `api.favorite` in [`client.ts`](../frontend/src/api/client.ts).
3. Find the route in [`router.go`](../backend/internal/api/router.go) and the
   handler in [`handlers_favorites.go`](../backend/internal/api/handlers_favorites.go).
4. Find the SQL in [`queries/favorites.sql`](../backend/internal/db/queries/favorites.sql).

Notice it returns `204 No Content` (success, nothing to return) instead of `201`.
Why? Because it doesn't create a resource you need back — just a relationship.

➡️ Next: [06 · Next steps & exercises](06-next-steps.md)
