# 00 · 总览与架构

> 🌐 [English](00-overview.md) · **中文**

本指南为你建立整个项目的心智模型。先通读一遍，然后在阅读其他指南时随时回看。

## 什么是“全栈”应用？

我们的应用由三个独立的部分组成，各自作为单独的进程运行：

```mermaid
flowchart LR
    Browser["🧑 浏览器<br/>(React 应用)"] -- "HTTP + JSON" --> API["⚙️ Go API 服务器<br/>:8080"]
    API -- "SQL" --> DB[("🐘 PostgreSQL<br/>:5432")]
```

1. **数据库（PostgreSQL）** 存储所有数据：用户、主题、回复等。
   它对 HTTP 或 React 一无所知。
2. **后端（Go API）** 是唯一与数据库通信的部分。它对外暴露一套
   **REST API**：像 `GET /api/topics` 这样返回 JSON 的 URL。它还负责
   执行规则（必须登录才能发帖、密码经过哈希处理等）。
3. **前端（React）** 运行在用户的浏览器中。它从不直接接触数据库——
   只调用后端的 API 并渲染结果。

这种分层是全栈开发中最重要的一个理念。每一层只做一件事，
并与相邻层之间有清晰的边界。

## 为什么要这样分层？

- **浏览器不可信。** 任何人都能打开开发者工具修改 JavaScript。
  所以所有安全与校验都必须发生在后端。
- **不同的工作用不同的语言。** Go 擅长构建快速、高并发的服务器；
  React 擅长构建交互式 UI。每一层都使用最合适的工具。
- **改一层不必重写其他层。** 你可以把 React 应用换成移动 App，
  而后端完全不用变。

## 请求的生命周期（最重要的流程）

当你在界面里点击一个主题时，发生了这些事：

```mermaid
sequenceDiagram
    participant U as 浏览器 (React)
    participant A as Go API
    participant D as PostgreSQL
    U->>A: GET /api/topics/1   (已登录则带上 token)
    A->>A: 中间件：日志、CORS、解析 token
    A->>D: SELECT ... FROM topics JOIN users JOIN nodes WHERE id=1
    D-->>A: 一行数据
    A->>A: 把数据库行转换成干净的 JSON "DTO"
    A-->>U: 200 OK  { "id":1, "title":"…", "author":{…} }
    U->>U: React 渲染该主题
```

应用中的每个功能都是这个流程的变体。只要理解一次
（指南 05 会详细追踪它），其余的都是重复套路。

## 技术选型简述

| 层 | 选择 | 为何利于学习 |
|-------|--------|------------------|
| 数据库 | PostgreSQL | 最流行的开源关系型数据库；可学到 SQL、索引、全文搜索 |
| 数据库访问 | **sqlc** | 你写纯 SQL，它生成类型安全的 Go。既学到 SQL，*又*获得类型安全，且不像重型 ORM 那样隐藏底层 |
| 路由 | **chi** | 小巧、地道，基于 Go 标准库 `net/http`。学到的是真正的标准库，而非把它藏起来的框架 |
| 认证 | **JWT** | 无状态令牌——最常见的 API 认证方式 |
| 前端构建 | **Vite** | 即时启动、带热更新的开发服务器 |
| 前端 | **React + TypeScript** | 最热门的 UI 技术栈；TypeScript 在运行前就能发现错误 |
| 路由 | **React Router** | 标准的客户端路由库 |

## 同一份数据在每层中的“形态”

同一个主题会以三种形态存在——这是正常且刻意的设计：

- **在 Postgres 中**：`topics` 表中的一行，带有 `author_id`（一个数字）和一个
  `search_vector` 列。
- **在 Go 中**：先是一个与表对应的生成结构体，然后是一个手写的
  **DTO**（数据传输对象），用来塑造干净的 JSON（嵌套的 `author`
  对象，不包含像 `search_vector` 这样的内部列）。
- **在 React 中**：一个与该 JSON 完全对应的 TypeScript `interface`。

把它们保持为各自独立的类型（而不是把数据库的形态一路泄漏到 UI），
正是让每一层都可独立修改的关键。

➡️ 下一篇：[01 · 快速开始](01-getting-started.zh-CN.md)
