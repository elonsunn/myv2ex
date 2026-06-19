# 后端 — myv2ex API

> 🌐 [English](README.md) · **中文**

Go API 服务器（标准库 + [chi](https://github.com/go-chi/chi) +
[sqlc](https://sqlc.dev)），后端数据库为 PostgreSQL。

> 📖 **第一次接触？建议先读学习指南**，它们会深入解释下面的所有内容：
> [数据库与 sqlc](../docs/02-backend-database.zh-CN.md) ·
> [HTTP API](../docs/03-backend-api.zh-CN.md) ·
> [功能全流程](../docs/05-feature-walkthrough.zh-CN.md)。

## 运行

```bash
cp .env.example .env
make tools         # 一次性：安装 sqlc + migrate
make db-up         # 启动 Postgres（Docker）
make migrate-up    # 建表
make seed          # 示例数据
make run           # http://localhost:8080
```

演示登录：`demo@v2ex.local` / `password123`。

## 结构

```
cmd/api/      HTTP 服务器入口（优雅关停）
cmd/seed/     插入示例节点/用户/主题
internal/
  api/        路由、中间件、处理器、DTO、响应辅助函数
  auth/       bcrypt 密码 + JWT
  config/     基于环境变量的配置（godotenv）
  db/
    migrations/  版本化的表结构（golang-migrate）
    queries/     手写 SQL（sqlc 的输入）
    sqlc/        生成的、类型安全的 Go —— 切勿手改
    db.go        pgxpool 连接
sqlc.yaml     sqlc 配置
docker-compose.yml   本地 Postgres 17
Makefile      常用命令（运行 `make help`）
```

## 常用命令

| 命令 | 用途 |
|---------|---------|
| `make run` | 启动 API |
| `make migrate-up` / `make migrate-down` | 应用 / 回滚一次迁移 |
| `make migrate-create name=foo` | 生成一对新的迁移文件 |
| `make sqlc` | 改完 SQL 后重新生成 Go（**别忘了这一步**） |
| `make seed` | 插入示例数据 |
| `make db-up` / `make db-down` | 启动 / 停止 Postgres |
| `make tidy` | `go mod tidy` |

## 黄金法则

每当修改了 `internal/db/queries/` 下的任何 `.sql` 文件，都要运行 **`make sqlc`**
来重新生成 `internal/db/sqlc/`。生成的文件永远不要手工编辑。

## API 一览（速查）

全部位于 `/api` 之下。✳ = 需要 `Authorization: Bearer <token>`。

```
POST   /auth/register            POST /auth/login
GET    /nodes                    GET  /nodes/{name}      GET /nodes/{name}/topics
GET    /topics                   POST /topics ✳
GET    /topics/{id}              GET  /topics/{id}/replies   POST /topics/{id}/replies ✳
PUT    /topics/{id}/favorite ✳   DELETE /topics/{id}/favorite ✳
GET    /me ✳                     PUT  /me ✳
GET    /me/favorites ✳
GET    /me/notifications ✳       GET  /me/notifications/unread-count ✳
PUT    /me/notifications/{id}/read ✳   PUT /me/notifications/read-all ✳
GET    /users/{username}         GET  /users/{username}/topics
GET    /search?q=…
GET    /health   （在 /api 之外）
```
