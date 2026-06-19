# 11 · Feature pages

> 🌐 **English** · [中文](11-frontend-pages.zh-CN.md)

**Commit:** `feat(frontend): feature pages`

## What this commit does

Adds one component per route — the actual screens — plus the frontend README. With
this commit the **app is fully usable end-to-end**:

- [`src/pages/`](../../frontend/src/pages/): Home, Node, Topic, Profile, Search,
  Login, Register, NewTopic, Favorites, Notifications, NotFound.
- [`frontend/README.md`](../../frontend/README.md).

## Why now

The shell, routing, auth, and API client (commits 09–10) are in place, so each page
is small: fetch data, handle loading/error, render. This is where the static
scaffold turns into a working product.

## How it's implemented

### Every page follows one pattern

The shell gave us `useAsync` + the `api` client, so a page is mostly:

```tsx
function TopicPage() {
  const { id } = useParams();
  const { user } = useAuth();
  const { data: topic, loading, error } = useAsync(() => api.getTopic(Number(id)), [id]);

  if (loading) return <p>Loading…</p>;
  if (error)   return <p>{error.message}</p>;
  return ( /* render the topic, replies, and (if logged in) a reply form */ );
}
```

`useParams` → `useAsync(api.…)` → handle loading/error → render. Learn it once and
every page reads the same way.

### The pages

| Page | Route | What it does |
|------|-------|--------------|
| [`HomePage`](../../frontend/src/pages/HomePage.tsx) | `/` | Latest topics + a node sidebar |
| [`NodePage`](../../frontend/src/pages/NodePage.tsx) | `/go/:name` | Topics within one node |
| [`TopicPage`](../../frontend/src/pages/TopicPage.tsx) | `/t/:id` | Topic detail, replies, reply form, favorite toggle |
| [`ProfilePage`](../../frontend/src/pages/ProfilePage.tsx) | `/u/:username` | A user's topics; an edit form if it's you |
| [`SearchPage`](../../frontend/src/pages/SearchPage.tsx) | `/search` | Full-text search results |
| [`LoginPage`](../../frontend/src/pages/LoginPage.tsx) / [`RegisterPage`](../../frontend/src/pages/RegisterPage.tsx) | `/login`, `/register` | Auth forms |
| [`NewTopicPage`](../../frontend/src/pages/NewTopicPage.tsx) | `/new` | Create a topic (node picker) — protected |
| [`FavoritesPage`](../../frontend/src/pages/FavoritesPage.tsx) | `/favorites` | Your bookmarks — protected |
| [`NotificationsPage`](../../frontend/src/pages/NotificationsPage.tsx) | `/notifications` | Your notifications + "mark all read" — protected |
| [`NotFoundPage`](../../frontend/src/pages/NotFoundPage.tsx) | `*` | 404 |

### Reading vs writing data

- **Reading**: pages call `api.xxx()` through `useAsync` on mount.
- **Writing** (post a topic/reply, favorite, edit profile): a form handler
  `await`s the API call, then either navigates (`useNavigate`) or re-runs the
  fetch so the UI reflects the change. React re-renders only what changed — no
  page reload.

The "post a reply" flow is traced end-to-end across both stacks in
[learning guide 05](../05-feature-walkthrough.md).

### A note on trust

Protected pages are wrapped in `RequireAuth`, and write-forms only show when
`user` is set — but that's **convenience, not security**. The backend independently
rejects unauthenticated writes (build-log 06/07). Never rely on the frontend to
enforce rules.

## How to verify

```bash
cd frontend
npm run build          # type-checks all pages + production build
npm run dev            # http://localhost:5173 — sign in with demo@v2ex.local / password123
```

You can now browse, search, register/login, post topics and replies, favorite, and
see notifications — the full app.

## What's next

[12 · Learning guides](12-learning-guides.md) — the topic-based docs that explain
the finished system.
