# 前端 — myv2ex Web 应用

> 🌐 [English](README.md) · **中文**

使用 [Vite](https://vite.dev) 构建的 React + TypeScript 单页应用（SPA），
通过 JSON 与 Go API 通信。

> 📖 **第一次接触？** 请阅读[前端学习指南](../docs/04-frontend.zh-CN.md)和
> [功能全流程](../docs/05-feature-walkthrough.zh-CN.md)，它们会深入解释下面的结构。

## 运行

```bash
npm install
npm run dev      # http://localhost:5173
```

后端必须运行在 http://localhost:8080（见
[../backend/README.zh-CN.md](../backend/README.zh-CN.md)）。API 的基础 URL 来自
`.env`（`VITE_API_URL`）。

## 结构

```
src/
  main.tsx        挂载 React：Router → AuthProvider → App
  App.tsx         路由表（URL → 页面）
  index.css       全部样式（仿 V2EX，纯 CSS）
  api/
    types.ts      与后端 DTO 一一对应的 TypeScript 类型
    client.ts     唯一调用 API 的文件（类型化封装）
  auth/
    AuthContext.tsx   通过 React Context 管理当前用户状态（useAuth）
  components/     可复用 UI：Layout、TopicList、Avatar、Pager、RequireAuth
  lib/
    useAsync.ts   数据获取 hook（loading/error/data）
    format.ts     timeAgo、头像配色
  pages/          每个路由一个组件
```

## 核心模式

- **所有 HTTP 都经过 `api/client.ts`** —— 组件从不直接调用 `fetch`。
- 在任意位置用 **`useAuth()`** 读取已登录用户。
- 在页面中用 **`useAsync(() => api.xxx(), [deps])`** 加载数据，自动处理
  loading/error。
- `api/types.ts` 中的 TypeScript 类型与后端 DTO 一一对应。

## 命令

| 命令 | 用途 |
|---------|---------|
| `npm run dev` | 带热更新的开发服务器 |
| `npm run build` | 类型检查 + 生产构建 |
| `npm run preview` | 在本地预览生产构建 |
