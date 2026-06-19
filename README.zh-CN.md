# myv2ex — 用于学习全栈开发的 V2EX 克隆项目

> 🌐 [English](README.md) · **中文**

这是一个小而完整的社区论坛（灵感来自 [V2EX](https://www.v2ex.com)），
用于**学习一个真实的全栈 Web 应用是如何组合在一起的**：

- **后端** — Go（标准库 + [chi](https://github.com/go-chi/chi) 路由 + [sqlc](https://sqlc.dev) 类型安全 SQL），连接 **PostgreSQL**。
- **前端** — 使用 [Vite](https://vite.dev) 构建的 **React + TypeScript**，通过 JSON REST API 与后端通信。

它实现了 V2EX 的核心功能：用户与认证、节点（分类）、主题、回复、
收藏、通知，以及全文搜索。

---

## 📚 学习路径

请按顺序阅读。每一篇都会同时解释代码*做了什么*以及*为什么*这样组织。

| #  | 指南 | 你将学到 |
|----|-------|-------------------|
| 00 | [总览与架构](docs/00-overview.zh-CN.md) | 前端、后端与数据库之间如何通信 |
| 01 | [快速开始](docs/01-getting-started.zh-CN.md) | 安装工具，运行数据库、后端与前端 |
| 02 | [后端：数据库与 sqlc](docs/02-backend-database.zh-CN.md) | 表结构设计、迁移，以及从 SQL 生成类型安全的 Go |
| 03 | [后端：HTTP API](docs/03-backend-api.zh-CN.md) | 路由、中间件、JSON 处理器、JWT 认证、事务 |
| 04 | [前端：React 应用](docs/04-frontend.zh-CN.md) | 路由、API 客户端、认证上下文、数据获取、页面 |
| 05 | [功能全流程](docs/05-feature-walkthrough.zh-CN.md) | 端到端追踪“发表一条回复”如何穿过每一层 |
| 06 | [下一步与练习](docs/06-next-steps.zh-CN.md) | 扩展项目、加深理解的思路 |

---

## 🗂 项目结构

```
myv2ex/
├── docs/             # 上面的学习指南
├── backend/          # Go API 服务器
│   ├── cmd/
│   │   ├── api/       # 主入口（HTTP 服务器）
│   │   └── seed/      # 插入示例数据
│   ├── internal/
│   │   ├── api/       # HTTP 层：路由、中间件、处理器、DTO
│   │   ├── auth/      # 密码哈希 + JWT
│   │   ├── config/    # 基于环境变量的配置
│   │   └── db/        # 连接池、SQL 迁移、查询、生成的代码
│   ├── docker-compose.yml   # 本地 Postgres
│   ├── Makefile             # 常用命令
│   └── sqlc.yaml            # sqlc 配置
└── frontend/         # React + TypeScript（Vite）应用
    └── src/
        ├── api/       # 类型化 API 客户端 + 共享类型
        ├── auth/      # 认证上下文（登录状态）
        ├── components/# 可复用 UI（Layout、TopicList、Avatar 等）
        ├── lib/       # 小工具（useAsync hook、格式化）
        └── pages/     # 每个路由一个组件
```

---

## 🚀 快速开始（太长不看版）

你需要 **Go 1.26+**、**Node 22+** 和 **Docker**。然后：

```bash
# 1. 后端：启动 Postgres、建表、添加示例数据
cd backend
cp .env.example .env
make tools          # 安装 sqlc + golang-migrate（一次性）
make db-up          # 在 Docker 中启动 Postgres
make migrate-up     # 建表
make seed           # 添加演示用户 + 主题
make run            # 在 http://localhost:8080 启动 API

# 2. 前端（在第二个终端中）
cd frontend
npm install
npm run dev         # 打开 http://localhost:5173
```

打开 http://localhost:5173，使用 **`demo@v2ex.local` / `password123`** 登录。

完整说明见 [docs/01-getting-started.zh-CN.md](docs/01-getting-started.zh-CN.md)。
