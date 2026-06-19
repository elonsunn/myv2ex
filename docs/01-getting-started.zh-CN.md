# 01 · 快速开始

> 🌐 [English](01-getting-started.md) · **中文**

本指南会在你的机器上把整套技术栈跑起来。第一次请慢慢来——
理解每条命令*为什么*存在才是重点。

## 前置条件

你需要安装三样工具：

| 工具 | 检查是否已安装 | 说明 |
|------|----------------------|-------|
| **Go 1.26+** | `go version` | 后端语言 |
| **Node 22+** | `node -v` | 运行前端工具链 |
| **Docker** | `docker --version` | 我们在容器里运行 Postgres，省得你全局安装 |

你**不需要**手动安装 PostgreSQL、`sqlc` 或 `migrate`——下面的步骤会处理好它们。

---

## 第一部分 — 后端

所有后端命令都在 `backend/` 目录中运行。

### 1. 配置

```bash
cd backend
cp .env.example .env
```

`.env` 保存服务器启动时读取的设置（数据库 URL、JWT 密钥、
端口）。打开看看——内容很短。默认值与 Docker 数据库匹配，
所以本地运行时无需改动任何内容。

> 🔒 `.env` 被 git 忽略，因为真实部署会把机密放在这里。`.env.example`
> 才是提交进仓库的模板。

### 2. 安装两个 Go 命令行工具

```bash
make tools
```

这会安装：
- **`sqlc`** —— 把你的 SQL 文件转成类型安全的 Go 代码。
- **`migrate`** —— 应用数据库迁移（版本化的表结构变更）。

它们会安装到 `$(go env GOPATH)/bin`。如果之后 `make migrate-up` 提示
“command not found”，把那个目录加入你的 `PATH`：

```bash
fish_add_path (go env GOPATH)/bin     # fish
# 或者 bash/zsh：
export PATH="$PATH:$(go env GOPATH)/bin"
```

### 3. 启动 PostgreSQL

```bash
make db-up
```

这会运行 `docker compose up -d`，启动一个名为 `myv2ex_db`、端口 `5432` 的
Postgres 17 容器（见 [`docker-compose.yml`](../backend/docker-compose.yml)）。
数据存储在 Docker 卷中，所以重启后依然保留。

检查它是否健康：`docker compose ps`。

### 4. 建表（迁移）

```bash
make migrate-up
```

这会运行 [`internal/db/migrations`](../backend/internal/db/migrations) 中的 SQL
来创建所有表。指南 02 会深入讲解迁移。

### 5. 添加示例数据（seed）

```bash
make seed
```

这会插入演示节点、三个用户（`demo`、`alice`、`bob`，密码都是
`password123`）以及若干带回复的主题——这样站点就不会空空如也。

### 6. 运行服务器

```bash
make run
```

你应当看到 `listening on http://localhost:8080`。测试一下：

```bash
curl http://localhost:8080/health
# {"status":"ok"}

curl http://localhost:8080/api/topics
# {"items":[...]}
```

让它保持运行。

---

## 第二部分 — 前端

在**第二个终端**中，于 `frontend/` 目录下：

```bash
cd frontend
npm install     # 下载 React、Vite 等（仅首次）
npm run dev
```

Vite 会打印一个 URL，通常是 http://localhost:5173。打开它。

前端从 `frontend/.env`（默认 `http://localhost:8080/api`）读取
`VITE_API_URL`，以知道后端在哪里。

### 试一试

1. 首页会显示 seed 进去的主题。
2. 点击 **Sign in**，使用 `demo@v2ex.local` / `password123`。
3. 现在你可以创建主题（**New**）、回复、收藏，并查看通知了。

---

## 两个服务器如何通信（以及 CORS）

浏览器应用运行在 `:5173`，调用的 API 在 `:8080`。因为它们是
不同的源（端口不同），浏览器会强制执行 **CORS**（跨源资源
共享）：API 必须明确声明“我允许来自 `:5173` 的请求”。后端在
[`router.go`](../backend/internal/api/router.go) 中通过 `cors.Handler` 中间件
做到这一点，并从 `.env`（`CORS_ORIGIN`）读取允许的源。如果你改了
前端端口，记得更新这个变量。

---

## 常用命令速查

在 `backend/` 中（运行 `make help` 可列出全部）：

| 命令 | 作用 |
|---------|--------------|
| `make db-up` / `make db-down` | 启动 / 停止 Postgres |
| `make migrate-up` / `make migrate-down` | 应用 / 回滚一次迁移 |
| `make sqlc` | 改完 SQL 后重新生成 Go 代码 |
| `make seed` | 插入示例数据 |
| `make run` | 运行 API 服务器 |

在 `frontend/` 中：

| 命令 | 作用 |
|---------|--------------|
| `npm run dev` | 带热更新的开发服务器 |
| `npm run build` | 类型检查 + 生产构建 |

---

## 疑难排查

- **`make migrate-up`：command not found: migrate** → 把 `$(go env GOPATH)/bin`
  加入 PATH（见步骤 2）。
- **后端启动失败：“ping database”** → Docker 在运行吗？容器起来了吗
  （`docker compose ps`）？你执行过 `cp .env.example .env` 吗？
- **前端一直显示 “Loading…”** → 后端在 :8080 上运行吗？打开
  浏览器开发者工具 → Network 标签，看看失败的请求。
- **重置数据库** → `make db-down`，然后 `docker volume rm backend_pgdata`，
  再 `make db-up && make migrate-up && make seed`。

➡️ 下一篇：[02 · 后端：数据库与 sqlc](02-backend-database.zh-CN.md)
