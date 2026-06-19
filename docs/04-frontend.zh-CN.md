# 04 · 前端：React 应用

> 🌐 [English](04-frontend.md) · **中文**

前端是一个**单页应用（SPA）**：浏览器加载一个 HTML 页面，随后 React
在你导航时替换内容，并按需从 API 获取数据。所有代码都在
[`frontend/src`](../frontend/src) 中。

## 构建工具：Vite

[Vite](https://vite.dev) 运行开发服务器（`npm run dev`），提供即时
热更新，并构建经过优化的生产包（`npm run build`，同时会做类型检查）。
你几乎不用配置它——它开箱即用。入口 HTML 是
[`index.html`](../frontend/index.html)，它加载
[`src/main.tsx`](../frontend/src/main.tsx)。

## 引导启动：`main.tsx`

[`main.tsx`](../frontend/src/main.tsx) 挂载 React，并用三个 provider
从外到内包裹应用：

```tsx
<StrictMode>            // 额外的开发期检查
  <BrowserRouter>       // 客户端路由
    <AuthProvider>      // 让“谁登录了？”在各处都可用
      <App />
    </AuthProvider>
  </BrowserRouter>
</StrictMode>
```

顺序很重要：`AuthProvider` 内部的任何东西都能询问“用户登录了吗？”，
`BrowserRouter` 内部的任何东西都能进行导航。

## 路由：`App.tsx`

[`App.tsx`](../frontend/src/App.tsx) 把 URL 映射到页面组件，类似后端的
路由器，但运行在浏览器中：

```tsx
<Routes>
  <Route element={<Layout />}>
    <Route path="/"          element={<HomePage />} />
    <Route path="/go/:name"  element={<NodePage />} />
    <Route path="/t/:id"     element={<TopicPage />} />
    <Route path="/u/:username" element={<ProfilePage />} />
    <Route path="/new" element={<RequireAuth><NewTopicPage /></RequireAuth>} />
    ...
  </Route>
</Routes>
```

- **`:id` / `:name`** 是 URL 参数，在页面内部用 `useParams()` 读取。
- 共享的 **`<Layout />`** 路由在每个页面外围渲染页头/导航
  （通过 React Router 的 `<Outlet />`）。
- **`<RequireAuth>`**（[组件](../frontend/src/components/RequireAuth.tsx)）
  在你未登录时重定向到 `/login`——它是后端 `authMiddleware` 在客户端
  的镜像。

## API 客户端 —— 与后端通信的唯一入口

[`src/api/client.ts`](../frontend/src/api/client.ts) 是**唯一**发起 HTTP
调用的文件。把它集中起来是一个关键模式：组件从不直接调用
`fetch`，而是调用像 `api.getTopic(1)` 这样的类型化函数。

它在一个 `request()` 封装里处理那些重复的部分：
- 拼上基础 URL（`VITE_API_URL`），
- 已登录则附加 `Authorization: Bearer <token>` 请求头，
- 设置 `Content-Type`，序列化请求体，
- 对非 2xx 响应抛出类型化的 `ApiError`，
- 处理 `204 No Content`。

token 保存在 `localStorage` 中（`getToken`/`setToken`），所以刷新页面后
你仍保持登录。

与之对应的 TypeScript 类型在
[`src/api/types.ts`](../frontend/src/api/types.ts)。**它们与后端的 DTO
完全对应**——`TopicDetail`、`Reply`、`Me` 等。这就是 DTO 模式的回报：
形态在整条技术栈上保持一致，而且一旦你用了不存在的字段，
TypeScript 就会报错。

## 认证状态：`AuthContext`

[`src/auth/AuthContext.tsx`](../frontend/src/auth/AuthContext.tsx) 使用 React
**Context**，让当前用户在任意位置都可用，而无需逐层传递 props。
挂载时，如果存在 token，它会调用 `api.me()` 来加载用户。它对外暴露
`login`、`register`、`logout` 和当前的 `user`。

任何组件都可用 `useAuth()` hook 读取它：

```tsx
const { user, logout } = useAuth();
```

这就是页头如何知道该显示 “Sign in” 还是你的用户名，以及
`RequireAuth` 如何决定是否重定向。

## 数据获取：`useAsync` hook

大多数页面都需要“加载数据、显示加载中、然后显示结果或错误”。
为了不到处重复这套逻辑，
[`src/lib/useAsync.ts`](../frontend/src/lib/useAsync.ts) 把这个模式封装了起来：

```tsx
const { data, loading, error } = useAsync(() => api.getTopic(id), [id]);
```

它运行异步函数，跟踪 `loading`/`error`/`data`，并在依赖变化时重新
运行（例如导航到不同的主题 id）。它还会防止在组件卸载后再去
设置 state。

## 组件 vs 页面

- [`src/components/`](../frontend/src/components/) —— 可复用的构建块：
  `Layout`（页头、导航、搜索框、通知角标）、`TopicList`、
  `Avatar`、`Pager`、`RequireAuth`。
- [`src/pages/`](../frontend/src/pages/) —— 每个路由一个组件，各自
  负责获取自己的数据并渲染。

一个典型页面（例如 [`TopicPage.tsx`](../frontend/src/pages/TopicPage.tsx)）：

```tsx
function TopicPage() {
  const { id } = useParams();
  const { user } = useAuth();
  const { data: topic, loading, error } = useAsync(() => api.getTopic(Number(id)), [id]);

  if (loading) return <p>Loading…</p>;
  if (error)   return <p>{error.message}</p>;
  return ( /* 渲染主题 + 回复 +（登录后显示回复表单） */ );
}
```

这套统一的模式——`useParams` → `useAsync(api.…)` → 处理 loading/error →
渲染——几乎在每个页面中重复出现。学会一次即可。

## 样式

纯 CSS，位于 [`src/index.css`](../frontend/src/index.css)，复刻了 V2EX
简洁的外观（绿色点缀、卡片布局、主题行）。没有用 CSS 框架——
所以你能清楚看到每个 class 的作用。

## 一次点击如何变成界面更新

1. 你点击一个主题链接 → React Router 把 URL 改为 `/t/1`（不刷新整页）。
2. `<TopicPage>` 挂载，从 URL 读取 `id`。
3. `useAsync` 调用 `api.getTopic(1)` → API 客户端去 `fetch` 后端。
4. 后端返回 JSON；`useAsync` 把它存进 `data`。
5. React 用该主题重新渲染页面。

这是指南 00 中请求生命周期的前端那一半。指南 05 会把两半拼成
一条端到端的追踪。

➡️ 下一篇：[05 · 功能全流程](05-feature-walkthrough.zh-CN.md)
