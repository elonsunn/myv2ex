# 12 · Learning guides

> 🌐 **English** · [中文](12-learning-guides.zh-CN.md)

**Commit:** `docs: add learning guides`

## What this commit does

Adds the topic-based learning guides under [`docs/`](../) that explain the
**finished** system, and which the root README links to as the main learning path:

- [00 · Overview & architecture](../00-overview.md)
- [01 · Getting started](../01-getting-started.md)
- [02 · Backend: database & sqlc](../02-backend-database.md)
- [03 · Backend: the HTTP API](../03-backend-api.md)
- [04 · Frontend: React app](../04-frontend.md)
- [05 · Feature walkthrough](../05-feature-walkthrough.md)
- [06 · Next steps & exercises](../06-next-steps.md)

## Why now

The code is complete and runnable, so the guides can describe the real, final
shape of every layer and link to the actual files with confidence.

## Build log vs learning guides — two views of the same project

This commit is a good moment to explain the two documentation sets, because they
serve different needs:

| | Build log (`docs/build-log/`) | Learning guides (`docs/0X-*.md`) |
|---|---|---|
| **Order** | Chronological — how it was built | Topical — how it works |
| **Pairs with** | git commits | the finished codebase |
| **Best for** | "watch it get built step by step" | "understand subsystem X" |
| **Example** | "commit 07 added the handlers" | "here's how routing + middleware + DTOs fit together" |

Read the build log to follow the journey; read the guides to study the
destination. Many people skim the guides first (especially
[00 · Overview](../00-overview.md)) for the big picture, then use the build log to
see how each piece was introduced.

## How it's implemented

These are plain Markdown with Mermaid diagrams (architecture, the request
lifecycle, the auth flow, the entity-relationship diagram). Every code reference is
a relative link to a real file, so the docs stay honest — if a path changes, the
link points somewhere real or visibly breaks.

The highlight is [05 · Feature walkthrough](../05-feature-walkthrough.md), which
traces "posting a reply" through every layer (React → API client → middleware →
handler → transaction → DB and back) — the single best way to see how the whole
stack cooperates.

## How to verify

Open [`README.md`](../../README.md) and follow the learning-path table, or start at
[docs/00-overview.md](../00-overview.md) and read through to
[06](../06-next-steps.md).

## The project is complete 🎉

With this commit the repository contains a working fullstack app **and** two
complementary sets of docs. From here, the natural next move is to pick an exercise
from [06 · Next steps](../06-next-steps.md) and start changing things — extending
the project is the fastest way to cement what you've learned.
