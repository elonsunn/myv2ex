# 03 · 后端：HTTP API

> 🌐 [English](03-backend-api.md) · **中文**

这是后端的核心：把 HTTP 请求转换成数据库查询和 JSON 响应的那一层。
我们将从外到内逐步建立心智模型。

## 一个请求经过的各层

每个请求都流经相同的各层。下面是负责每一层的文件：

```
HTTP 请求
   │
   ▼  router.go      — 把 URL+方法 匹配到一个处理器
   ▼  middleware      — 日志、CORS、从 panic 中恢复、解析认证 token
   ▼  handlers_*.go   — 这个端点的实际逻辑
   ▼  sqlc queries    — 运行 SQL（来自指南 02）
   ▼  dto.go          — 把数据库行转换成干净的 JSON
   ▼  response.go     — 写出 JSON + 状态码
HTTP 响应
```

## `Server` 结构体 —— 共享依赖

[`internal/api/server.go`](../backend/internal/api/server.go) 定义了一个 `Server`
结构体，持有处理器所需的一切：配置、数据库连接池、sqlc 的 `Queries`、
以及 JWT 令牌管理器。

```go
type Server struct {
    cfg    config.Config
    pool   *pgxpool.Pool
    q      *sqlc.Queries
    tokens *auth.TokenManager
}
```

每个处理器都是 **`*Server` 上的方法**（例如 `func (s *Server) handleGetTopic`）。
这是 Go 中地道的“依赖注入”方式——处理器通过 `s.` 获取依赖，而不是
使用全局变量。这让代码易于测试和理解。

## 用 chi 做路由

[`internal/api/router.go`](../backend/internal/api/router.go) 把 URL 映射到
处理器。chi 是对 Go 标准库 `net/http` 的一层薄封装，所以这非常接近
“原生” Go：

```go
r.Route("/api", func(r chi.Router) {
    r.Post("/auth/register", s.handleRegister)
    r.Get("/nodes", s.handleListNodes)

    r.Group(func(r chi.Router) {          // 这些需要登录
        r.Use(s.authMiddleware)
        r.Post("/topics", s.handleCreateTopic)
    })
})
```

有两点要注意：
- 像 `/topics/{id}` 这样的 **URL 参数**在处理器内部用
  `chi.URLParam(r, "id")` 读取。
- **路由分组**让我们能一次性为一组路由应用中间件
  （比如“必须已登录”）。

## 中间件 —— 横切关注点

中间件包裹每个处理器，去做许多路由共有的工作。
[`router.go`](../backend/internal/api/router.go) 注册了标准中间件
（`RequestID`、`RealIP`、`Logger`、`Recoverer`、`cors`），而
[`middleware.go`](../backend/internal/api/middleware.go) 定义了我们的认证中间件：

- **`authMiddleware`** —— 读取 `Authorization: Bearer <token>` 请求头，
  校验 JWT，若有效则把用户 ID 存入请求的*上下文（context）*。
  若没有有效 token，则返回 `401 Unauthorized`，处理器根本不会运行。
  用于*需要*登录的路由。
- **`optionalAuth`** —— 一样，但不拒绝匿名用户。用于那些登出也能用、
  但登录后会显示额外信息的路由（例如你是否收藏了某个主题）。

在处理器内部，`s.userIDFromContext(r)` 取出中间件存进去的、已认证的
用户 ID。

> **Context** 是 Go 的标准机制，用于沿调用链向下传递请求范围的值
> （以及取消信号），而无需到处添加参数。

## 认证：密码与 JWT

[`internal/auth`](../backend/internal/auth/) 中的两个文件：

- **`password.go`** —— 用 **bcrypt** 实现 `HashPassword` / `CheckPassword`。
  我们从不存储明文密码，而是存储单向哈希。bcrypt 故意做得很慢，
  以抵御暴力破解。
- **`jwt.go`** —— `TokenManager.Generate` / `Parse`。登录时我们创建一个
  用密钥签名的 **JWT**（JSON Web Token），以用户 ID 作为 subject，
  并设置过期时间。客户端保存它，并在后续请求中带上。由于它经过
  签名，服务器无需在数据库中保存会话即可信任它——这就是
  **无状态认证**。

流程：

```mermaid
sequenceDiagram
    participant C as 客户端
    participant S as 服务器
    C->>S: POST /api/auth/login {email, password}
    S->>S: 查找用户，bcrypt 比对密码
    S->>S: 生成签名的 JWT（sub = 用户 id）
    S-->>C: { token, user }
    Note over C: 把 token 存入 localStorage
    C->>S: GET /api/me  (Authorization: Bearer <token>)
    S->>S: authMiddleware 校验签名 + 过期时间
    S-->>C: { ...user }
```

见 [`handlers_auth.go`](../backend/internal/api/handlers_auth.go)。

## 写出 JSON 响应

[`response.go`](../backend/internal/api/response.go) 提供了每个处理器都会用到
的小工具：
- `writeJSON(w, status, data)` —— 序列化并以某个状态码写出 JSON。
- `writeError(w, status, message)` —— 统一的错误格式 `{"error": "..."}`。
- `decodeJSON(r, &dst)` —— 解析请求体，并拒绝未知字段。
- `paginationParams(r)` —— 读取 `?page=` 和 `?limit=`，带合理默认值/上限。

把这些集中起来，意味着每个端点的行为都保持一致。

## DTO —— 塑造 JSON

这是一个很值得吃透的模式。sqlc 的结构体对应的是*数据库*。但我们
不想把数据库的形态（内部列、NULL 包装类型、扁平的 `author_id`）
泄漏给前端。于是 [`dto.go`](../backend/internal/api/dto.go) 定义了
**DTO**（数据传输对象）：精确描述我们想要的 JSON 的干净结构体，
外加把数据库行映射成 DTO 的转换函数。

例如，数据库行把 `author_id`、`author_username`、`author_avatar_url`
作为扁平的列；DTO 则把它们嵌套成一个 `author: { username, avatar }`
对象。前端的 TypeScript 类型（指南 04）与这些 DTO 一一对应。

```
sqlc 行（数据库形态）  ──转换器──▶  DTO（API 形态）  ──JSON──▶  TS interface（前端）
```

## 事务 —— 要么全做、要么不做

有些操作必须同时改动多行，否则一行都不改。发表一条回复
（[`handlers_replies.go`](../backend/internal/api/handlers_replies.go)）会做三件事：
1. 插入回复，
2. 增加该主题的 `replies_count` 和 `last_replied_at`，
3. 为主题作者创建一条通知。

如果第 1 步成功后第 3 步失败，计数就会出错。**事务**让它们具有原子性：

```go
tx, _ := s.pool.Begin(ctx)
defer tx.Rollback(ctx)      // 提前返回时的兜底
qtx := s.q.WithTx(tx)       // 在事务中运行查询
// ... 通过 qtx 执行这三个查询 ...
tx.Commit(ctx)              // 要么一起成功，要么都不生效
```

如果在 `Commit` 之前任何一步失败，被 defer 的 `Rollback` 会撤销一切。

## 错误处理约定

[`helpers.go`](../backend/internal/api/helpers.go) 提供了像 `isNotFound`
（检测“没有行”）和 `isUniqueViolation`（检测重复，Postgres 错误码
`23505`）这样的工具。处理器用它们返回正确的 HTTP 状态码——
数据缺失返回 `404`、“用户名已被占用”返回 `409`、输入有误返回 `400`，
等等。返回正确的状态码是设计良好 API 的一部分。

## 处理器一览

| 文件 | 端点 |
|------|-----------|
| [`handlers_auth.go`](../backend/internal/api/handlers_auth.go) | 注册、登录、获取/更新自己的资料、查看某个用户 |
| [`handlers_nodes.go`](../backend/internal/api/handlers_nodes.go) | 列出节点、节点详情、某节点下的主题 |
| [`handlers_topics.go`](../backend/internal/api/handlers_topics.go) | 列出主题、主题详情、创建主题 |
| [`handlers_replies.go`](../backend/internal/api/handlers_replies.go) | 列出回复、发表回复（事务） |
| [`handlers_favorites.go`](../backend/internal/api/handlers_favorites.go) | 收藏/取消收藏、列出收藏 |
| [`handlers_notifications.go`](../backend/internal/api/handlers_notifications.go) | 列表、未读数、标记已读 |
| [`handlers_search.go`](../backend/internal/api/handlers_search.go) | 全文搜索 |

它们都遵循相同的形态：读取输入 → 校验 → 运行查询 → 转换成
DTO → 写出 JSON。读懂其中两个，其余的就都熟悉了。

## 入口

[`cmd/api/main.go`](../backend/cmd/api/main.go) 把一切串联起来：加载
配置、连接数据库、构建 `Server`，并启动一个带有合理超时设置和
**优雅关停**（按下 Ctrl-C 时停止接收新请求，并让进行中的请求完成）
的 `http.Server`。

➡️ 下一篇：[04 · 前端：React 应用](04-frontend.zh-CN.md)
