# 10 · App shell, routing & auth context

> 🌐 **English** · [中文](10-frontend-shell.zh-CN.md)

**Commit:** `feat(frontend): app shell, routing & auth`

## What this commit does

Adds the structure that wraps every page — the React entrypoint, the route table,
the global "who is logged in?" state, and the shared UI components:

- [`src/main.tsx`](../../frontend/src/main.tsx) — mounts React and the providers.
- [`src/App.tsx`](../../frontend/src/App.tsx) — the route table (URL → page).
- [`src/auth/AuthContext.tsx`](../../frontend/src/auth/AuthContext.tsx) — current-user
  state via React Context.
- [`src/components/`](../../frontend/src/components/) — `Layout`, `TopicList`,
  `Avatar`, `Pager`, `RequireAuth`.

## Why now

Pages need somewhere to render (a route), a way to know the logged-in user, and
shared chrome (header, nav). Building this shell first means the pages in the next
commit just slot in.

## How it's implemented

### Mounting React: `main.tsx`

[`main.tsx`](../../frontend/src/main.tsx) renders the app inside three providers,
outermost first — order matters:

```tsx
<StrictMode>          {/* dev-time checks */}
  <BrowserRouter>     {/* enables client-side routing */}
    <AuthProvider>    {/* makes the current user available everywhere */}
      <App />
    </AuthProvider>
  </BrowserRouter>
</StrictMode>
```

### Client-side routing: `App.tsx`

A **single-page app** loads one HTML page and swaps content as the URL changes —
no full page reloads. [`App.tsx`](../../frontend/src/App.tsx) maps URLs to page
components with React Router:

```tsx
<Routes>
  <Route element={<Layout />}>          {/* shared header/nav around every page */}
    <Route path="/"           element={<HomePage />} />
    <Route path="/t/:id"      element={<TopicPage />} />
    <Route path="/go/:name"   element={<NodePage />} />
    <Route path="/new" element={<RequireAuth><NewTopicPage /></RequireAuth>} />
    {/* …login, register, profile, search, favorites, notifications, 404 */}
  </Route>
</Routes>
```

- `:id`/`:name` are URL params, read inside a page with `useParams()`.
- The `Layout` route renders shared chrome and an `<Outlet />` where the active
  page appears.

(The page components themselves are added in the next commit — this commit defines
the map.)

### Global auth state: React Context

[`AuthContext.tsx`](../../frontend/src/auth/AuthContext.tsx) uses **Context** so any
component can read the current user without passing props through every level. On
mount, if a token exists in `localStorage`, it calls `api.me()` to load the user.
It exposes `login`, `register`, `logout`, and the `user`:

```tsx
const { user, login, logout } = useAuth();
```

This is how the header shows "Sign in" vs your username, and how route guards
decide whether to redirect.

### Shared components

- **`Layout`** — the page frame: header with logo, search box, nav, and a
  notification badge that polls the unread count every 30s; renders the active
  page via `<Outlet />`.
- **`RequireAuth`** — wraps protected routes; redirects to `/login` if there's no
  user. It's the client-side mirror of the backend's `authMiddleware` — a UX
  convenience, **not** the security boundary (the backend still enforces auth).
- **`TopicList`**, **`Avatar`**, **`Pager`** — small reusable pieces used across
  pages.

## How to verify

```bash
cd frontend && npx tsc -b      # shell + context + components type-check
```

(Full rendering works after the next commit adds the pages.)

## What's next

[11 · Feature pages](11-frontend-pages.md) — one component per route; the app
becomes fully usable.
