# 05 · 功能全流程：发表一条回复

> 🌐 [English](05-feature-walkthrough.md) · **中文**

理解一个全栈应用最好的方式，就是跟着**一个功能穿过每一层**。我们将
追踪：当一个已登录用户给某个主题发表回复时，发生了什么。这会触及
认证、API 客户端、路由、中间件、事务以及通知——几乎涵盖项目里的
所有东西。

阅读时建议同时打开这些文件：
- 前端：[`TopicPage.tsx`](../frontend/src/pages/TopicPage.tsx)、
  [`client.ts`](../frontend/src/api/client.ts)
- 后端：[`router.go`](../backend/internal/api/router.go)、
  [`middleware.go`](../backend/internal/api/middleware.go)、
  [`handlers_replies.go`](../backend/internal/api/handlers_replies.go)
- 数据库：[`queries/replies.sql`](../backend/internal/db/queries/replies.sql)

## 全景图

```mermaid
sequenceDiagram
    autonumber
    participant U as 用户
    participant RC as TopicPage (React)
    participant AC as API 客户端
    participant MW as authMiddleware
    participant H as handleCreateReply
    participant DB as PostgreSQL

    U->>RC: 输入回复，点击 "Reply"
    RC->>AC: api.createReply(topicId, content)
    AC->>MW: POST /api/topics/3/replies  (带 Bearer token)
    MW->>MW: 校验 JWT → 把 userID 放入 context
    MW->>H: 调用处理器
    H->>DB: BEGIN
    H->>DB: INSERT 回复
    H->>DB: UPDATE 主题计数器
    H->>DB: INSERT 通知（给主题作者）
    H->>DB: COMMIT
    H-->>AC: 201 Created { reply }
    AC-->>RC: Reply 对象
    RC->>RC: 重新获取回复 → 重新渲染列表
```

下面逐步拆解。

## 第 1 步 — 用户提交表单（React）

在 [`TopicPage.tsx`](../frontend/src/pages/TopicPage.tsx) 里有一个回复表单，
只有当 `user` 存在时才显示（否则显示 “Sign in to reply”）。提交时：

```tsx
async function submitReply(e) {
  e.preventDefault();
  await api.createReply(topic.id, content);
  setContent("");
  reload();           // 重新获取回复
}
```

注意前端在安全上并不信任自己——它对登出用户隐藏表单只是为了
*体验方便*，真正的强制校验在后端。

## 第 2 步 — API 客户端发起 HTTP 调用

[`client.ts`](../frontend/src/api/client.ts) 中的 `api.createReply` 是一个
薄薄的类型化封装：

```ts
createReply: (topicId: number, content: string) =>
  request<Reply>(`/topics/${topicId}/replies`, {
    method: "POST",
    body: { content },
  }),
```

共享的 `request()` 函数会自动加上 `Authorization: Bearer <token>` 请求头
（因为我们已登录），并设置 JSON content type。这个 token 来自先前的
登录，保存在 `localStorage` 中。

## 第 3 步 — 路由与中间件（后端）

请求到达 Go 服务器。在
[`router.go`](../backend/internal/api/router.go) 中，这条路由位于需要
认证的分组内：

```go
r.Group(func(r chi.Router) {
    r.Use(s.authMiddleware)
    r.Post("/topics/{id}/replies", s.handleCreateReply)
})
```

所以在处理器运行**之前**，`authMiddleware`
（[middleware.go](../backend/internal/api/middleware.go)）先执行：
- 读取 `Bearer` token，
- 用 JWT 管理器校验它的签名和过期时间，
- 取出用户 id 并存入请求 context。

如果 token 缺失或无效，中间件会返回 `401`，`handleCreateReply` 永远
不会运行。**这才是真正的安全边界。**

## 第 4 步 — 处理器在事务中完成工作

[`handleCreateReply`](../backend/internal/api/handlers_replies.go)：

1. 读取 `userID := s.userIDFromContext(r)`（由中间件放进去的）。
2. 从 URL 读取主题 id（`chi.URLParam`）。
3. 解码并校验 JSON 请求体（`content` 不能为空）。
4. 运行**事务**，使这三次写入具有原子性：

```go
tx, _ := s.pool.Begin(ctx)
defer tx.Rollback(ctx)
qtx := s.q.WithTx(tx)

reply, _ := qtx.CreateReply(ctx, ...)          // 1. 插入回复
qtx.TouchTopicOnReply(ctx, topicID)            // 2. replies_count++，last_replied_at=now
if topic.AuthorID != userID {                  // 3. 通知作者（不通知你自己）
    qtx.CreateNotification(ctx, ...)
}
tx.Commit(ctx)
```

如果任何一步出错，被 defer 的 `Rollback` 会撤销全部——绝不会出现
回复被计数了却没存下来的情况。（指南 03 讲解了事务。）

它们调用的 SQL 在
[`queries/replies.sql`](../backend/internal/db/queries/replies.sql)，由 sqlc
转换成类型安全的 Go（指南 02）。

## 第 5 步 — 塑造响应并发送

处理器把新回复的行转换成一个 `ReplyDTO`
（[dto.go](../backend/internal/api/dto.go)），并以 `201 Created` 写出 JSON
正文。`201` 这个状态码专门表示“创建了一个新资源”——使用正确的
状态码是良好的 API 设计。

## 第 6 步 — React 更新界面

回到 `TopicPage`，`await` 完成。我们清空文本框并调用 `reload()`，它会
重新运行获取回复的那个 `useAsync`——于是新回复（以及增加后的计数）
就出现了。React 只重新渲染发生变化的部分；不会刷新整页。

## 你刚刚看到的，总结一下

一个功能就调动了：
- **认证**（登录时创建 token，由中间件校验），
- 客户端和服务器两端的**路由**，
- 在可信边界（后端）上的**校验**，
- 让相关写入保持一致的**数据库事务**，
- 端到端提供干净、类型化数据的 **DTO 模式**，
- 反映变化的 **React 数据重新获取**。

其他所有功能（创建主题、收藏、通知、搜索）都是同一套骨架，
只是换了不同的查询。如果你能轻松读懂这条追踪，你就理解了
这个应用。

### 自己试试
用同样的方式追踪**“收藏一个主题”**：
1. 在 [`TopicPage.tsx`](../frontend/src/pages/TopicPage.tsx) 里找到那个按钮。
2. 在 [`client.ts`](../frontend/src/api/client.ts) 里找到 `api.favorite`。
3. 在 [`router.go`](../backend/internal/api/router.go) 里找到路由，
   在 [`handlers_favorites.go`](../backend/internal/api/handlers_favorites.go) 里找到处理器。
4. 在 [`queries/favorites.sql`](../backend/internal/db/queries/favorites.sql) 里找到 SQL。

注意它返回的是 `204 No Content`（成功，但没有内容要返回），而不是
`201`。为什么？因为它并没有创建一个你需要拿回来的资源——只是建立
了一种关系。

➡️ 下一篇：[06 · 下一步与练习](06-next-steps.zh-CN.md)
