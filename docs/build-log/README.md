# Build log

> 🌐 **English** · [中文](README.zh-CN.md)

This folder is a **commit-by-commit diary** of how this project was built. Unlike
the [learning guides](../00-overview.md) (which explain the *finished* system by
topic), the build log follows the **chronological order the code was written** —
so you can read the git history and the matching document side by side.

Each entry answers three questions:

1. **What** did this commit add?
2. **Why** at this point in the project?
3. **How** is it implemented (key files, decisions, and the commands to verify it)?

## Reading along with git

```bash
git log --oneline            # see all commits, newest first
git log --oneline --reverse  # in the order they were built
git show <commit>            # the exact diff of any step
```

Each commit message ends with a reference like `(build-log: 03)` pointing to its
document here.

## The steps

| # | Commit | Document |
|---|--------|----------|
| 01 | `chore: initialize repository` | [01-repository-scaffold.md](01-repository-scaffold.md) |
| 02 | `feat(backend): project setup & configuration` | [02-backend-setup.md](02-backend-setup.md) |
| 03 | `feat(backend): database schema & migrations` | [03-database-schema.md](03-database-schema.md) |
| 04 | `feat(backend): SQL queries & sqlc-generated code` | [04-sqlc-queries.md](04-sqlc-queries.md) |
| 05 | `feat(backend): authentication (bcrypt + JWT)` | [05-authentication.md](05-authentication.md) |
| 06 | `feat(backend): HTTP foundation` | [06-http-foundation.md](06-http-foundation.md) |
| 07 | `feat(backend): handlers & routing` | [07-handlers-and-routes.md](07-handlers-and-routes.md) |
| 08 | `feat(backend): entrypoint & data seeder` | [08-entrypoint-and-seed.md](08-entrypoint-and-seed.md) |
| 09 | `feat(frontend): scaffold & API layer` | [09-frontend-scaffold.md](09-frontend-scaffold.md) |
| 10 | `feat(frontend): app shell, routing & auth` | [10-frontend-shell.md](10-frontend-shell.md) |
| 11 | `feat(frontend): feature pages` | [11-frontend-pages.md](11-frontend-pages.md) |
| 12 | `docs: add learning guides` | [12-learning-guides.md](12-learning-guides.md) |

> Tip: read [01](01-repository-scaffold.md) → [12](12-learning-guides.md) in order
> for the full "watch it get built" experience.
