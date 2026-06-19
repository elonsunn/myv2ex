# 构建日志（Build log）

> 🌐 [English](README.md) · **中文**

这个文件夹是本项目如何被构建出来的**逐次提交（commit）日记**。与
[学习指南](../00-overview.zh-CN.md)（按主题解释*完成后*的系统）不同，
构建日志遵循**代码被编写的时间顺序**——这样你可以把 git 历史和对应
的文档对照着读。

每一篇都回答三个问题：

1. 这次提交**加了什么**？
2. 在项目的这个阶段**为什么**要加它？
3. 它是**如何**实现的（关键文件、决策，以及验证它的命令）？

## 对照 git 一起读

```bash
git log --oneline            # 查看所有提交，最新在前
git log --oneline --reverse  # 按构建顺序排列
git show <commit>            # 任意一步的精确 diff
```

每条提交信息末尾都有一个类似 `(build-log: 03)` 的引用，指向这里对应
的文档。

## 各个步骤

| # | 提交 | 文档 |
|---|--------|----------|
| 01 | `chore: initialize repository` | [01-repository-scaffold.zh-CN.md](01-repository-scaffold.zh-CN.md) |
| 02 | `feat(backend): project setup & configuration` | [02-backend-setup.zh-CN.md](02-backend-setup.zh-CN.md) |
| 03 | `feat(backend): database schema & migrations` | [03-database-schema.zh-CN.md](03-database-schema.zh-CN.md) |
| 04 | `feat(backend): SQL queries & sqlc-generated code` | [04-sqlc-queries.zh-CN.md](04-sqlc-queries.zh-CN.md) |
| 05 | `feat(backend): authentication (bcrypt + JWT)` | [05-authentication.zh-CN.md](05-authentication.zh-CN.md) |
| 06 | `feat(backend): HTTP foundation` | [06-http-foundation.zh-CN.md](06-http-foundation.zh-CN.md) |
| 07 | `feat(backend): handlers & routing` | [07-handlers-and-routes.zh-CN.md](07-handlers-and-routes.zh-CN.md) |
| 08 | `feat(backend): entrypoint & data seeder` | [08-entrypoint-and-seed.zh-CN.md](08-entrypoint-and-seed.zh-CN.md) |
| 09 | `feat(frontend): scaffold & API layer` | [09-frontend-scaffold.zh-CN.md](09-frontend-scaffold.zh-CN.md) |
| 10 | `feat(frontend): app shell, routing & auth` | [10-frontend-shell.zh-CN.md](10-frontend-shell.zh-CN.md) |
| 11 | `feat(frontend): feature pages` | [11-frontend-pages.zh-CN.md](11-frontend-pages.zh-CN.md) |
| 12 | `docs: add learning guides` | [12-learning-guides.zh-CN.md](12-learning-guides.zh-CN.md) |

> 提示：按顺序从 [01](01-repository-scaffold.zh-CN.md) 读到
> [12](12-learning-guides.zh-CN.md)，可获得完整的“看着它一步步被建起来”
> 的体验。
