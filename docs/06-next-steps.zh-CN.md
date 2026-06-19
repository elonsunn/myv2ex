# 06 · 下一步与练习

> 🌐 [English](06-next-steps.md) · **中文**

现在你已经有了一个可运行的全栈应用，以及它如何组合在一起的心智
模型。*巩固*这些知识最快的方式就是去改它。下面是按从易到难排序的
练习。每道题的目标都是让你亲手碰到各层——你已经在指南 05 见过这
套模式了。

## 如何添加任意功能（套路）

大多数功能在整条技术栈上都遵循同一份清单：

1. **数据库** —— 要加/改表吗？写一个新迁移（`make migrate-create name=…`），
   然后 `make migrate-up`。
2. **查询** —— 在 `internal/db/queries/` 里加 SQL，然后 `make sqlc`
   重新生成 Go。
3. **DTO** —— 在 `internal/api/dto.go` 里新增/扩展一个 DTO + 转换器。
4. **处理器** —— 在 `internal/api/handlers_*.go` 里写处理器。
5. **路由** —— 在 `internal/api/router.go` 里注册它（需要认证还是公开？）。
6. **前端类型** —— 在 `src/api/types.ts` 里对应那个 DTO。
7. **前端客户端** —— 在 `src/api/client.ts` 里加上对应函数。
8. **UI** —— 在某个组件/页面里使用它。

做练习时把这份清单放在手边。

---

## 🟢 热身（1–2 层）

1. **在个人资料页显示加入日期。** 数据已经有了（`users.created_at`）。
   把它加进用户 DTO/类型，并在
   [`ProfilePage.tsx`](../frontend/src/pages/ProfilePage.tsx) 中渲染。*（涉及层：DTO、类型、UI。）*

2. **回复框的字数统计。** 纯前端——在 [`TopicPage.tsx`](../frontend/src/pages/TopicPage.tsx)
   的文本框下方加一个实时字数。

3. **在后端校验主题长度。** 在 `handleCreateTopic` 里拒绝正文超过比如
   10000 个字符的主题，返回 `400`。*（涉及层：处理器。）*

---

## 🟡 全栈功能（所有层）

4. **编辑你自己的主题。** 加一个 `UpdateTopic` 查询（仅当
   `author_id = $currentUser`）、一个 `PUT /api/topics/{id}` 处理器，
   以及主题页上的编辑表单。在*后端*强制校验归属权。

5. **每个节点的回复数角标。** 你已经存了 `topics_count`；加一个
   类似 `replies_count` 的聚合，或在首页侧边栏显示主题数。

6. **与 URL 联动的“上一页/下一页”分页。** 后端已经支持分页
   （`?page=`）。让 [`Pager.tsx`](../frontend/src/components/Pager.tsx) 更新
   URL 查询字符串，使页面可分享/可收藏。

7. **“热门”主题排序。** 加一个按最近回复活动排序主题的查询，
   并在首页加一个切换排序的标签页。

---

## 🔴 进阶挑战

8. **软删除主题。** 加一个 `deleted_at` 列（迁移），在列表查询里把它
   过滤掉，并加一个删除端点。体会为什么软删除常常比硬 `DELETE`
   更受青睐。

9. **限流。** 加一个限制用户发帖频率的中间件，以防刷屏。是练习
   中间件模式的好题目。

10. **写测试。** 用一个测试数据库为某个处理器写 Go 测试，并为某个
    React 页面写组件测试。`Server` 结构体和类型化 API 客户端的设计
    会在测试中体现价值。

11. **部署它。** 把后端容器化（一个 `Dockerfile`），构建前端
    （`npm run build`）并提供静态文件服务，并把 Postgres 作为托管
    服务运行。你会遇到真实世界的问题：环境配置、部署时的迁移、
    以及如何为 SPA 提供服务。

---

## 接下来值得学习的概念

这些是从本项目所教内容自然“升级”的方向：

- **SQL 与索引** —— 对列表/搜索查询运行 `EXPLAIN ANALYZE`，看看
  Postgres 如何使用你的索引。
- **认证加固** —— 刷新令牌、令牌吊销、HttpOnly cookie 与
  `localStorage` 的对比（以及 XSS/CSRF 的权衡）。
- **缓存** —— 加 HTTP 缓存头，或为热点读取加一层缓存。
- **可观测性** —— 结构化日志、指标、跨层追踪一个请求。
- **CI/CD** —— 每次推送都运行 `make sqlc` + `go build` + `npm run build` + 测试。

---

## 卡住时该看哪里

| 问题 | 文件 |
|----------|------|
| “有哪些端点？” | [`router.go`](../backend/internal/api/router.go) |
| “这个端点返回什么？” | [`dto.go`](../backend/internal/api/dto.go) + [`types.ts`](../frontend/src/api/types.ts) |
| “运行的是什么 SQL？” | [`internal/db/queries/`](../backend/internal/db/queries/) |
| “登录是怎么工作的？” | [`handlers_auth.go`](../backend/internal/api/handlers_auth.go) + [`auth/`](../backend/internal/auth/) |
| “UI 是如何获取数据的？” | [`client.ts`](../frontend/src/api/client.ts) + [`useAsync.ts`](../frontend/src/lib/useAsync.ts) |

现在整张地图都在你手里了。挑一道练习，开始动手改——这样知识
才会真正留下来。

⬅️ 返回 [README](../README.zh-CN.md)
