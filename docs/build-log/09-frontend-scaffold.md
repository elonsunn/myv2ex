# 09 · Frontend scaffold & API layer

> 🌐 **English** · [中文](09-frontend-scaffold.zh-CN.md)

**Commit:** `feat(frontend): scaffold & API layer`

## What this commit does

Starts the React app and adds the **only** layer that talks to the backend:

- The Vite project: `package.json`, `vite.config.ts`, the `tsconfig*.json` files,
  `eslint.config.js`, `index.html`, `.env.example`, `.gitignore`, `public/`.
- [`src/api/types.ts`](../../frontend/src/api/types.ts) — TypeScript types mirroring
  the backend DTOs.
- [`src/api/client.ts`](../../frontend/src/api/client.ts) — the typed API client.
- [`src/lib/format.ts`](../../frontend/src/lib/format.ts) and
  [`src/lib/useAsync.ts`](../../frontend/src/lib/useAsync.ts) — small helpers.

## Why now

The backend is a finished REST API. Before building any screen, we set up the
project tooling and a single, typed gateway to that API. Every component later
calls this gateway instead of using `fetch` directly.

## How it's implemented

### Scaffolding with Vite

The project was generated with the Vite React + TypeScript template:

```bash
npm create vite@latest frontend -- --template react-ts
```

[Vite](https://vite.dev) gives an instant dev server with hot-reload
(`npm run dev`) and an optimized production build that also type-checks
(`npm run build`). The template drops a couple of demo assets in
`src/assets/` (`react.svg`, `vite.svg`, …) that this project doesn't use — they're
harmless leftovers. `index.html` is the single HTML page that loads
`src/main.tsx` (added next commit).

The backend URL is configurable via `.env` (`VITE_API_URL`); only variables
prefixed `VITE_` are exposed to the browser by Vite.

### Types that mirror the backend

[`src/api/types.ts`](../../frontend/src/api/types.ts) declares interfaces
(`TopicListItem`, `TopicDetail`, `Reply`, `Me`, `Node`, …) that match the backend
DTOs **field-for-field**. This is the payoff of the DTO pattern (build-log 06):
the same shapes flow across the whole stack, and TypeScript flags any field that
doesn't exist before you even run the app.

### One gateway: the API client

[`src/api/client.ts`](../../frontend/src/api/client.ts) wraps `fetch` in one
`request<T>()` function so the repetitive parts live in a single place:

- prepends the base URL from `VITE_API_URL`;
- attaches `Authorization: Bearer <token>` when logged in;
- sets the JSON content type and serializes the body;
- throws a typed `ApiError` on non-2xx responses;
- handles `204 No Content`.

It exposes a typed `api` object — `api.getTopic(1)`, `api.createReply(...)`,
`api.login(...)` — so components never build URLs or headers themselves. The auth
token is stored in `localStorage` (`getToken`/`setToken`) so you stay signed in
across reloads.

> **Why centralize all HTTP here?** If the API changes (a header, the base path,
> error handling), you edit one file, not fifty components.

### Tiny helpers

- [`format.ts`](../../frontend/src/lib/format.ts): `timeAgo(iso)` ("3h ago") and
  `avatarColor(name)` (a stable color from a name hash).
- [`useAsync.ts`](../../frontend/src/lib/useAsync.ts): a hook that runs an async
  function and returns `{ data, loading, error }`, re-running when its
  dependencies change — the data-fetching pattern every page will reuse.

## How to verify

```bash
cd frontend
npm install
npx tsc -b          # the types + client type-check
```

(The app can't render yet — no components until the next commit.)

## What's next

[10 · App shell, routing & auth](10-frontend-shell.md) — the React entrypoint,
the route table, the auth context, and shared UI components.
