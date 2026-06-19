# 07 · 处理器与路由

> 🌐 [English](07-handlers-and-routes.md) · **中文**

**提交：** `feat(backend): handlers & routing`

## 这次提交做了什么

实现每一个 API 端点，并接上把它们连起来的 URL 映射——这次提交
让后端变成一个**可工作的 API**：

- [`router.go`](../../backend/internal/api/router.go) —— chi 路由器：中间件
  栈 + 每一条路由。
- `handlers_*.go` —— 各功能领域的逻辑：
  [auth](../../backend/internal/api/handlers_auth.go)、
  [nodes](../../backend/internal/api/handlers_nodes.go)、
  [topics](../../backend/internal/api/handlers_topics.go)、
  [replies](../../backend/internal/api/handlers_replies.go)、
  [favorites](../../backend/internal/api/handlers_favorites.go)、
  [notifications](../../backend/internal/api/handlers_notifications.go)、
  [search](../../backend/internal/api/handlers_search.go)。

## 为什么在此时做

提交 06 的基础设施（Server、DTO、中间件、辅助函数）已就位，所以
每个处理器都能短小而专注。路由器必须与它引用的处理器一起交付
——这就是它们同属一次提交的原因。

## 它是如何实现的

### 路由器：URL → 处理器

[`router.go`](../../backend/internal/api/router.go) 使用 [chi](https://github.com/go-chi/chi)，
一个对标准库 `net/http` 的薄封装。首先，一个中间件栈在每个请求上
运行：

```go
r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger,
       middleware.Recoverer)   // 日志、panic 恢复、请求 id
r.Use(cors.Handler(...))       // 允许前端来源（CORS）
```

然后路由按是否需要认证分组：

```go
r.Route("/api", func(r chi.Router) {
    r.Post("/auth/register", s.handleRegister)   // 公开
    r.Get("/topics", s.handleListTopics)          // 公开

    r.Group(func(r chi.Router) {                  // 需要登录
        r.Use(s.authMiddleware)
        r.Post("/topics", s.handleCreateTopic)
        r.Post("/topics/{id}/replies", s.handleCreateReply)
        // ...收藏、通知、资料更新
    })
})
```

`{id}`/`{name}` 是用 `chi.URLParam` 读取的 URL 参数。一些只读路由使用
`optionalAuth`，这样它们登出也能用，但登录时会加上个性化字段。

### 一个处理器的解剖

每个处理器都遵循相同的形态，看过一个之后其余的都很好读：

1. **读取输入** —— URL 参数、查询字符串（`paginationParams`），
   以及/或 JSON 请求体（`decodeJSON`）；
2. **校验** —— 输入有误时返回 `400`（例如用户名正则、密码长度、
   非空正文）；
3. **运行查询** —— 通过 `s.q` 调用一个 sqlc 函数；
4. **映射错误** —— `isNotFound` → `404`，`isUniqueViolation` → `409`；
5. **转换 + 响应** —— 数据库行 → DTO → `writeJSON`。

### 各领域亮点

- **auth**（[handlers_auth.go](../../backend/internal/api/handlers_auth.go)）——
  注册会哈希密码，并在用户名/邮箱重复时返回 `409`；登录对“用户
  不存在”和“密码错误”返回**相同的**错误（这样你无法探测哪些邮箱
  存在）；两者都返回 `{ token, user }`。
- **topics** —— 创建主题会校验标题以及节点是否存在，然后增加
  `topics_count`。
- **replies**（[handlers_replies.go](../../backend/internal/api/handlers_replies.go)）
  —— 使用**事务**来原子地插入回复、增加主题计数器，并创建一条通知
  （详见[学习指南 05](../05-feature-walkthrough.zh-CN.md)）。
- **favorites** —— 返回 `204 No Content`（成功，但没有内容要返回）。
- **search** —— 需要 `?q=`，并调用全文 `SearchTopics` 查询。

### 正确的状态码是设计的一部分

`200`（成功）、`201`（已创建）、`204`（无内容）、`400`（输入有误）、
`401`（未认证）、`404`（不存在）、`409`（冲突）。返回正确的状态码
正是让 API 对前端可预测的关键。

## 如何验证

```bash
cd backend && go build ./...        # 现在整个模块可编译
# 服务器跑起来后（提交 08）：
curl localhost:8080/api/topics
curl localhost:8080/api/search?q=postgres
```

## 下一步

[08 · 入口与数据填充器](08-entrypoint-and-seed.zh-CN.md) —— 真正启动
服务器的 `main()`，以及一个填充示例数据的 seeder。
