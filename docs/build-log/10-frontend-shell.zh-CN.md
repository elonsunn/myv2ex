# 10 · 应用外壳、路由与认证上下文

> 🌐 [English](10-frontend-shell.md) · **中文**

**提交：** `feat(frontend): app shell, routing & auth`

## 这次提交做了什么

加入包裹每个页面的结构——React 入口、路由表、全局的“谁登录了？”
状态，以及共享 UI 组件：

- [`src/main.tsx`](../../frontend/src/main.tsx) —— 挂载 React 和各 provider。
- [`src/App.tsx`](../../frontend/src/App.tsx) —— 路由表（URL → 页面）。
- [`src/auth/AuthContext.tsx`](../../frontend/src/auth/AuthContext.tsx) —— 通过
  React Context 管理当前用户状态。
- [`src/components/`](../../frontend/src/components/) —— `Layout`、`TopicList`、
  `Avatar`、`Pager`、`RequireAuth`。

## 为什么在此时做

页面需要一个渲染的地方（路由）、一种知道已登录用户的办法，以及
共享的外框（页头、导航）。先建好这个外壳，意味着下次提交里的页面
直接嵌进来即可。

## 它是如何实现的

### 挂载 React：`main.tsx`

[`main.tsx`](../../frontend/src/main.tsx) 把应用渲染在三个 provider 内部，
最外层在前——顺序很重要：

```tsx
<StrictMode>          {/* 开发期检查 */}
  <BrowserRouter>     {/* 启用客户端路由 */}
    <AuthProvider>    {/* 让当前用户在各处都可用 */}
      <App />
    </AuthProvider>
  </BrowserRouter>
</StrictMode>
```

### 客户端路由：`App.tsx`

**单页应用**加载一个 HTML 页面，并在 URL 变化时替换内容——不刷新
整页。[`App.tsx`](../../frontend/src/App.tsx) 用 React Router 把 URL 映射
到页面组件：

```tsx
<Routes>
  <Route element={<Layout />}>          {/* 每个页面外围的共享页头/导航 */}
    <Route path="/"           element={<HomePage />} />
    <Route path="/t/:id"      element={<TopicPage />} />
    <Route path="/go/:name"   element={<NodePage />} />
    <Route path="/new" element={<RequireAuth><NewTopicPage /></RequireAuth>} />
    {/* …登录、注册、资料、搜索、收藏、通知、404 */}
  </Route>
</Routes>
```

- `:id`/`:name` 是 URL 参数，在页面内部用 `useParams()` 读取。
- `Layout` 路由渲染共享外框，以及一个 `<Outlet />`，当前激活的页面
  会出现在那里。

（页面组件本身在下次提交加入——本次提交定义的是这张映射表。）

### 全局认证状态：React Context

[`AuthContext.tsx`](../../frontend/src/auth/AuthContext.tsx) 使用 **Context**，
让任何组件都能读取当前用户，而无需逐层传递 props。挂载时，如果
`localStorage` 里存在 token，它会调用 `api.me()` 来加载用户。它对外
暴露 `login`、`register`、`logout` 和 `user`：

```tsx
const { user, login, logout } = useAuth();
```

这就是页头如何显示 “Sign in” 还是你的用户名，以及路由守卫如何决定
是否重定向。

### 共享组件

- **`Layout`** —— 页面框架：带 logo、搜索框、导航的页头，以及一个
  每 30 秒轮询未读数的通知角标；通过 `<Outlet />` 渲染当前激活页面。
- **`RequireAuth`** —— 包裹受保护的路由；若没有用户则重定向到
  `/login`。它是后端 `authMiddleware` 在客户端的镜像——一种体验上的
  便利，**而非**安全边界（后端仍会强制认证）。
- **`TopicList`**、**`Avatar`**、**`Pager`** —— 跨页面使用的可复用小部件。

## 如何验证

```bash
cd frontend && npx tsc -b      # 外壳 + 上下文 + 组件可通过类型检查
```

（完整渲染要等下次提交加入页面之后。）

## 下一步

[11 · 功能页面](11-frontend-pages.zh-CN.md) —— 每个路由一个组件；应用
就此变得完全可用。
