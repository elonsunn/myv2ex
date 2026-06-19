# 06 · HTTP 基础设施

> 🌐 [English](06-http-foundation.md) · **中文**

**提交：** `feat(backend): HTTP foundation`

## 这次提交做了什么

加入每个 HTTP 处理器都将依赖的共享底层设施——但*还没有*处理器
或路由本身：

- [`server.go`](../../backend/internal/api/server.go) —— 打包依赖的
  `Server` 结构体。
- [`response.go`](../../backend/internal/api/response.go) —— JSON 读写
  辅助函数和分页解析。
- [`dto.go`](../../backend/internal/api/dto.go) —— API 的 JSON 形态（DTO）
  以及从数据库行做转换的转换器。
- [`middleware.go`](../../backend/internal/api/middleware.go) —— 认证中间件
  和请求上下文辅助函数。
- [`helpers.go`](../../backend/internal/api/helpers.go) —— 小工具（URL
  参数解析、错误分类）。

## 为什么在此时做

处理器是重复的：解析输入 → 运行查询 → 塑造 JSON → 处理错误。
先把这些共享部件建好，意味着下一次提交里的每个处理器都能保持
简短而一致，不必到处复制粘贴样板代码。

## 它是如何实现的

### 依赖集中在一处：`Server` 结构体

```go
type Server struct {
    cfg    config.Config
    pool   *pgxpool.Pool
    q      *sqlc.Queries
    tokens *auth.TokenManager
}
```

每个处理器都是 **`*Server` 上的方法**，所以它通过 `s.` 而非全局变量
获取配置、数据库、查询和令牌管理器。这是地道的 Go 依赖注入——
易于测试、易于理解。

### 一致的响应

[`response.go`](../../backend/internal/api/response.go) 集中处理：

- `writeJSON(w, status, v)` 和 `writeError(w, status, msg)` —— 每个端点
  返回相同的 JSON 外壳和一致的错误格式 `{"error": "..."}`。
- `decodeJSON(r, &dst)` —— 解析请求体并**拒绝未知字段**，这样客户端
  载荷里的拼写错误会被抓出，而不是被悄悄忽略。
- `paginationParams(r)` —— 读取 `?page=` / `?limit=`，带合理默认值和上限。

### DTO 模式（重要）

sqlc 的结构体对应的是*数据库*（扁平的 `author_id`、`pgtype` 空值
包装、像 `search_vector` 这样的内部列）。我们不想把这些泄漏给
前端。于是 [`dto.go`](../../backend/internal/api/dto.go) 定义了 **DTO**——
精确描述我们想要的 JSON 的干净结构体——外加转换函数：

```
sqlc 行（数据库形态） ──转换器──▶ DTO（API 形态） ──JSON──▶ 前端
```

例如一个主题行的 `author_id` / `author_username` / `author_avatar_url`
列会变成一个嵌套的 `author: { username, avatar }` 对象。像 `tsTime` 和
`int8Ptr` 这样的辅助函数把 pgx 的空值包装转成普通值/指针。前端的
TypeScript 类型将与这些 DTO 一一对应。

### 认证中间件

[`middleware.go`](../../backend/internal/api/middleware.go) 接入提交 05 的
认证包：

- `authMiddleware` —— 读取 `Authorization: Bearer <token>` 请求头，校验
  JWT，并把用户 id 存入请求**上下文（context）**。没有/无效的 token →
  `401`，处理器根本不会运行。用于*需要*登录的路由。
- `optionalAuth` —— 同样的解析，但放行匿名用户（用于那些登录后会
  显示额外信息的页面，例如“我收藏过这个吗？”）。
- `userIDFromContext` —— 处理器之后如何取出已认证的 id。

Context 是 Go 的标准机制，用于沿调用链向下传递请求范围的值，而无需
把它穿进每个函数签名里。

### 小工具

[`helpers.go`](../../backend/internal/api/helpers.go) 提供 `pathInt64`（解析
数字型 URL 参数）、`isNotFound`（检测“没有行”）和 `isUniqueViolation`
（检测 Postgres 错误码 `23505`）。处理器用它们把错误映射到正确的
HTTP 状态码（`404`、`409` 等）。

## 如何验证

这个包可以编译，但还没有接入任何路由——那是下一次提交的事。

```bash
cd backend && go build ./internal/api/...
```

## 下一步

[07 · 处理器与路由](07-handlers-and-routes.zh-CN.md) —— 真正的端点，用
chi 串接起来。
