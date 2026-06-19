# 11 · 功能页面

> 🌐 [English](11-frontend-pages.md) · **中文**

**提交：** `feat(frontend): feature pages`

## 这次提交做了什么

为每个路由加入一个组件——也就是真正的界面——外加前端 README。
有了这次提交，**应用就能端到端地完全使用**了：

- [`src/pages/`](../../frontend/src/pages/)：Home、Node、Topic、Profile、
  Search、Login、Register、NewTopic、Favorites、Notifications、NotFound。
- [`frontend/README.md`](../../frontend/README.zh-CN.md)。

## 为什么在此时做

外壳、路由、认证和 API 客户端（提交 09–10）都已就位，所以每个页面
都很小：获取数据、处理 loading/error、渲染。这就是静态脚手架变成
可工作产品的时刻。

## 它是如何实现的

### 每个页面都遵循同一种模式

外壳给了我们 `useAsync` + `api` 客户端，所以一个页面基本上是：

```tsx
function TopicPage() {
  const { id } = useParams();
  const { user } = useAuth();
  const { data: topic, loading, error } = useAsync(() => api.getTopic(Number(id)), [id]);

  if (loading) return <p>Loading…</p>;
  if (error)   return <p>{error.message}</p>;
  return ( /* 渲染主题、回复，以及（若已登录）一个回复表单 */ );
}
```

`useParams` → `useAsync(api.…)` → 处理 loading/error → 渲染。学会一次，
每个页面读起来都一样。

### 各页面

| 页面 | 路由 | 作用 |
|------|-------|--------------|
| [`HomePage`](../../frontend/src/pages/HomePage.tsx) | `/` | 最新主题 + 节点侧边栏 |
| [`NodePage`](../../frontend/src/pages/NodePage.tsx) | `/go/:name` | 某个节点内的主题 |
| [`TopicPage`](../../frontend/src/pages/TopicPage.tsx) | `/t/:id` | 主题详情、回复、回复表单、收藏切换 |
| [`ProfilePage`](../../frontend/src/pages/ProfilePage.tsx) | `/u/:username` | 某用户的主题；若是你自己则显示编辑表单 |
| [`SearchPage`](../../frontend/src/pages/SearchPage.tsx) | `/search` | 全文搜索结果 |
| [`LoginPage`](../../frontend/src/pages/LoginPage.tsx) / [`RegisterPage`](../../frontend/src/pages/RegisterPage.tsx) | `/login`、`/register` | 认证表单 |
| [`NewTopicPage`](../../frontend/src/pages/NewTopicPage.tsx) | `/new` | 创建主题（节点选择）—— 受保护 |
| [`FavoritesPage`](../../frontend/src/pages/FavoritesPage.tsx) | `/favorites` | 你的收藏 —— 受保护 |
| [`NotificationsPage`](../../frontend/src/pages/NotificationsPage.tsx) | `/notifications` | 你的通知 + “全部标记已读” —— 受保护 |
| [`NotFoundPage`](../../frontend/src/pages/NotFoundPage.tsx) | `*` | 404 |

### 读数据 vs 写数据

- **读取**：页面在挂载时通过 `useAsync` 调用 `api.xxx()`。
- **写入**（发表主题/回复、收藏、编辑资料）：表单处理函数 `await`
  那次 API 调用，然后要么导航（`useNavigate`），要么重新运行获取，
  使 UI 反映变化。React 只重新渲染发生变化的部分——不刷新整页。

“发表一条回复”的流程在
[学习指南 05](../05-feature-walkthrough.zh-CN.md) 中跨两端做了端到端追踪。

### 关于信任的一点说明

受保护的页面被 `RequireAuth` 包裹，写入表单只在 `user` 存在时显示
——但那是**便利，而非安全**。后端会独立地拒绝未认证的写入
（build-log 06/07）。永远不要依赖前端来强制执行规则。

## 如何验证

```bash
cd frontend
npm run build          # 对所有页面做类型检查 + 生产构建
npm run dev            # http://localhost:5173 —— 用 demo@v2ex.local / password123 登录
```

现在你可以浏览、搜索、注册/登录、发表主题和回复、收藏，并查看
通知——完整的应用。

## 下一步

[12 · 学习指南](12-learning-guides.zh-CN.md) —— 按主题解释完成后系统
的文档。
