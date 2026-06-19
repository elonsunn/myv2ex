# 04 · Frontend: the React app

> 🌐 **English** · [中文](04-frontend.zh-CN.md)

The frontend is a **single-page application (SPA)**: the browser loads one HTML
page and React swaps the content as you navigate, fetching data from the API as
needed. Everything lives in [`frontend/src`](../frontend/src).

## The build tool: Vite

[Vite](https://vite.dev) runs the dev server (`npm run dev`) with instant
hot-reload, and builds the optimized production bundle (`npm run build`, which
also type-checks). You rarely configure it — it just works. The entry HTML is
[`index.html`](../frontend/index.html), which loads
[`src/main.tsx`](../frontend/src/main.tsx).

## Bootstrapping: `main.tsx`

[`main.tsx`](../frontend/src/main.tsx) mounts React and wraps the app in three
providers, outermost to innermost:

```tsx
<StrictMode>            // extra dev-time checks
  <BrowserRouter>       // client-side routing
    <AuthProvider>      // "who is logged in?" available everywhere
      <App />
    </AuthProvider>
  </BrowserRouter>
</StrictMode>
```

Order matters: anything inside `AuthProvider` can ask "is the user logged in?",
and anything inside `BrowserRouter` can navigate.

## Routing: `App.tsx`

[`App.tsx`](../frontend/src/App.tsx) maps URLs to page components, similar to the
backend's router but running in the browser:

```tsx
<Routes>
  <Route element={<Layout />}>
    <Route path="/"          element={<HomePage />} />
    <Route path="/go/:name"  element={<NodePage />} />
    <Route path="/t/:id"     element={<TopicPage />} />
    <Route path="/u/:username" element={<ProfilePage />} />
    <Route path="/new" element={<RequireAuth><NewTopicPage /></RequireAuth>} />
    ...
  </Route>
</Routes>
```

- **`:id` / `:name`** are URL params, read inside a page with `useParams()`.
- The shared **`<Layout />`** route renders the header/nav around every page (via
  React Router's `<Outlet />`).
- **`<RequireAuth>`** ([component](../frontend/src/components/RequireAuth.tsx))
  redirects to `/login` if you're not signed in — the client-side mirror of the
  backend's `authMiddleware`.

## The API client — one place that talks to the backend

[`src/api/client.ts`](../frontend/src/api/client.ts) is the **only** file that
makes HTTP calls. Centralizing this is a key pattern: components never call
`fetch` directly; they call typed functions like `api.getTopic(1)`.

It handles the repetitive parts in one `request()` wrapper:
- prepends the base URL (`VITE_API_URL`),
- attaches the `Authorization: Bearer <token>` header if logged in,
- sets `Content-Type`, serializes the body,
- throws a typed `ApiError` on non-2xx responses,
- handles `204 No Content`.

The token is kept in `localStorage` (`getToken`/`setToken`) so you stay logged in
across page reloads.

The matching TypeScript types are in
[`src/api/types.ts`](../frontend/src/api/types.ts). **These mirror the backend's
DTOs exactly** — `TopicDetail`, `Reply`, `Me`, etc. This is the payoff of the DTO
pattern: the shapes line up across the whole stack, and TypeScript will complain
if you use a field that doesn't exist.

## Auth state: `AuthContext`

[`src/auth/AuthContext.tsx`](../frontend/src/auth/AuthContext.tsx) uses React
**Context** to make the current user available anywhere without passing props
down every level. On mount, if a token exists, it calls `api.me()` to load the
user. It exposes `login`, `register`, `logout`, and the current `user`.

Any component reads it with the `useAuth()` hook:

```tsx
const { user, logout } = useAuth();
```

This is how the header knows whether to show "Sign in" or your username, and how
`RequireAuth` decides whether to redirect.

## Data fetching: the `useAsync` hook

Most pages need to "load data, show a spinner, then show the result or an error".
Rather than repeat that everywhere, [`src/lib/useAsync.ts`](../frontend/src/lib/useAsync.ts)
captures the pattern:

```tsx
const { data, loading, error } = useAsync(() => api.getTopic(id), [id]);
```

It runs the async function, tracks `loading`/`error`/`data`, and re-runs when the
dependencies change (e.g. navigating to a different topic id). It also guards
against setting state after the component unmounts.

## Components vs pages

- [`src/components/`](../frontend/src/components/) — reusable building blocks:
  `Layout` (header, nav, search box, notification badge), `TopicList`,
  `Avatar`, `Pager`, `RequireAuth`.
- [`src/pages/`](../frontend/src/pages/) — one component per route, each
  responsible for fetching its own data and rendering it.

A typical page (e.g. [`TopicPage.tsx`](../frontend/src/pages/TopicPage.tsx)):

```tsx
function TopicPage() {
  const { id } = useParams();
  const { user } = useAuth();
  const { data: topic, loading, error } = useAsync(() => api.getTopic(Number(id)), [id]);

  if (loading) return <p>Loading…</p>;
  if (error)   return <p>{error.message}</p>;
  return ( /* render topic + replies + (reply form if logged in) */ );
}
```

That single pattern — `useParams` → `useAsync(api.…)` → handle loading/error →
render — repeats across nearly every page. Learn it once.

## Styling

Plain CSS in [`src/index.css`](../frontend/src/index.css), recreating V2EX's clean
look (green accent, card layout, topic rows). No CSS framework — so you can see
exactly what every class does.

## How a click becomes a screen update

1. You click a topic link → React Router changes the URL to `/t/1` (no full page
   reload).
2. `<TopicPage>` mounts, reads `id` from the URL.
3. `useAsync` calls `api.getTopic(1)` → the API client `fetch`es the backend.
4. The backend responds with JSON; `useAsync` stores it in `data`.
5. React re-renders the page with the topic.

This is the frontend half of the request lifecycle from guide 00. Guide 05 joins
both halves into one end-to-end trace.

➡️ Next: [05 · Feature walkthrough](05-feature-walkthrough.md)
