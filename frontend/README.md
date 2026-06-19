# Frontend — myv2ex web app

> 🌐 **English** · [中文](README.zh-CN.md)

React + TypeScript single-page app built with [Vite](https://vite.dev). Talks to
the Go API over JSON.

> 📖 **New here?** Read the [frontend learning guide](../docs/04-frontend.md) and
> the [feature walkthrough](../docs/05-feature-walkthrough.md), they explain the
> structure below in depth.

## Run it

```bash
npm install
npm run dev      # http://localhost:5173
```

The backend must be running on http://localhost:8080 (see
[../backend/README.md](../backend/README.md)). The API base URL comes from
`.env` (`VITE_API_URL`).

## Layout

```
src/
  main.tsx        mounts React: Router → AuthProvider → App
  App.tsx         route table (URL → page)
  index.css       all styles (V2EX-like, plain CSS)
  api/
    types.ts      TypeScript types mirroring the backend DTOs
    client.ts     the ONLY file that calls the API (typed wrappers)
  auth/
    AuthContext.tsx   current-user state via React Context (useAuth)
  components/     reusable UI: Layout, TopicList, Avatar, Pager, RequireAuth
  lib/
    useAsync.ts   data-fetching hook (loading/error/data)
    format.ts     timeAgo, avatar colors
  pages/          one component per route
```

## Key patterns

- **All HTTP goes through `api/client.ts`** — components never call `fetch`
  directly.
- **`useAuth()`** anywhere to read the logged-in user.
- **`useAsync(() => api.xxx(), [deps])`** in pages to load data with automatic
  loading/error handling.
- TypeScript types in `api/types.ts` match the backend DTOs one-to-one.

## Commands

| Command | Purpose |
|---------|---------|
| `npm run dev` | Dev server with hot reload |
| `npm run build` | Type-check + production build |
| `npm run preview` | Serve the production build locally |
