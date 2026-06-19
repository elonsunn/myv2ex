# 09 · 前端脚手架与 API 层

> 🌐 [English](09-frontend-scaffold.md) · **中文**

**提交：** `feat(frontend): scaffold & API layer`

## 这次提交做了什么

启动 React 应用，并加入与后端通信的**唯一**一层：

- Vite 项目：`package.json`、`vite.config.ts`、`tsconfig*.json` 文件、
  `eslint.config.js`、`index.html`、`.env.example`、`.gitignore`、`public/`。
- [`src/api/types.ts`](../../frontend/src/api/types.ts) —— 与后端 DTO 对应
  的 TypeScript 类型。
- [`src/api/client.ts`](../../frontend/src/api/client.ts) —— 类型化的 API 客户端。
- [`src/lib/format.ts`](../../frontend/src/lib/format.ts) 和
  [`src/lib/useAsync.ts`](../../frontend/src/lib/useAsync.ts) —— 小工具。

## 为什么在此时做

后端是一个已完成的 REST API。在构建任何界面之前，我们先搭好项目
工具链，以及通向该 API 的单一、类型化网关。之后每个组件都调用这个
网关，而不是直接使用 `fetch`。

## 它是如何实现的

### 用 Vite 搭脚手架

项目用 Vite 的 React + TypeScript 模板生成：

```bash
npm create vite@latest frontend -- --template react-ts
```

[Vite](https://vite.dev) 提供带热更新的即时开发服务器（`npm run dev`），
以及同时做类型检查的、经过优化的生产构建（`npm run build`）。模板会
在 `src/assets/` 里放几个本项目用不到的演示资源（`react.svg`、`vite.svg`
等）——它们是无害的残留。`index.html` 是加载 `src/main.tsx`（下次提交
加入）的那个唯一 HTML 页面。

后端 URL 可通过 `.env`（`VITE_API_URL`）配置；Vite 只会把以 `VITE_`
前缀开头的变量暴露给浏览器。

### 与后端对应的类型

[`src/api/types.ts`](../../frontend/src/api/types.ts) 声明了一组接口
（`TopicListItem`、`TopicDetail`、`Reply`、`Me`、`Node` 等），它们与后端
DTO **逐字段对应**。这就是 DTO 模式（build-log 06）的回报：相同的
形态贯穿整条技术栈，而且在你运行应用之前，TypeScript 就会标出任何
不存在的字段。

### 唯一网关：API 客户端

[`src/api/client.ts`](../../frontend/src/api/client.ts) 把 `fetch` 封装在一个
`request<T>()` 函数里，让重复的部分集中在一处：

- 拼上来自 `VITE_API_URL` 的基础 URL；
- 已登录时附加 `Authorization: Bearer <token>`；
- 设置 JSON content type 并序列化请求体；
- 对非 2xx 响应抛出类型化的 `ApiError`；
- 处理 `204 No Content`。

它对外暴露一个类型化的 `api` 对象——`api.getTopic(1)`、`api.createReply(...)`、
`api.login(...)`——所以组件从不自己拼 URL 或请求头。认证 token 存在
`localStorage`（`getToken`/`setToken`）中，所以刷新后你仍保持登录。

> **为什么把所有 HTTP 都集中在这里？** 如果 API 变了（某个请求头、
> 基础路径、错误处理），你只改一个文件，而不是五十个组件。

### 小工具

- [`format.ts`](../../frontend/src/lib/format.ts)：`timeAgo(iso)`（“3h ago”）和
  `avatarColor(name)`（由名字哈希得到的稳定颜色）。
- [`useAsync.ts`](../../frontend/src/lib/useAsync.ts)：一个运行异步函数并
  返回 `{ data, loading, error }` 的 hook，依赖变化时会重新运行——这是
  每个页面都会复用的数据获取模式。

## 如何验证

```bash
cd frontend
npm install
npx tsc -b          # 类型 + 客户端可通过类型检查
```

（应用还无法渲染——要等下次提交加入组件。）

## 下一步

[10 · 应用外壳、路由与认证](10-frontend-shell.zh-CN.md) —— React 入口、
路由表、认证上下文，以及共享 UI 组件。
