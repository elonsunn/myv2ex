# 02 · 后端项目搭建与配置

> 🌐 [English](02-backend-setup.md) · **中文**

**提交：** `feat(backend): project setup & configuration`

## 这次提交做了什么

在写任何功能代码之前，先打好 Go 后端的地基：

- Go 模块（`go.mod` / `go.sum`），
- 从环境变量加载的配置（`internal/config/config.go`），
- 用于本地开发的容器化 PostgreSQL（`docker-compose.yml`），
- 封装所有常用命令的 `Makefile`，
- `sqlc.yaml` 配置（后续步骤会用到），
- `.env.example` 模板和 `backend/.gitignore`。

## 为什么在此时做

你希望在写功能之前先有一个可运行、可配置的骨架。有了它，“启动
数据库”和“加载设置”就已经能用了，于是之后每次提交都能纯粹专注于
行为本身。

## 它是如何实现的

### Go 模块

```bash
cd backend
go mod init myv2ex
```

这会创建 [`go.mod`](../../backend/go.mod)，模块路径为 `myv2ex`，这也是
为什么 import 看起来像 `myv2ex/internal/config`。随着我们添加依赖
（chi、pgx、jwt……），`go mod tidy` 会把它们记录到 `go.mod`，并在
`go.sum` 中锁定精确的版本 + 校验和。

### 来自环境变量的配置

[`internal/config/config.go`](../../backend/internal/config/config.go) 定义了一个
`Config` 结构体和一个 `Load()` 函数。它从环境变量读取设置（开发时
通过 `godotenv` 加载 `.env` 文件）：

- `PORT`、`DATABASE_URL`、`JWT_SECRET`、`JWT_EXPIRY_HOURS`、`CORS_ORIGIN`。

如果必需的值（`DATABASE_URL`、`JWT_SECRET`）缺失，`Load()` 会
**快速失败（fail fast）**——在启动时带着清晰信息崩溃，好过之后
行为异常。这就是 [12-factor](https://12factor.net/config) 的思路：配置
存在于环境中而非代码里，所以同一个二进制能在开发和生产用不同设置
运行。

[`.env.example`](../../backend/.env.example) 用安全的本地默认值记录了每个
变量。开发者复制它即可：`cp .env.example .env`。

### 用 Docker 跑一个用完即弃的数据库

[`docker-compose.yml`](../../backend/docker-compose.yml) 以开发凭据和健康
检查运行 `postgres:17-alpine`。这意味着没人需要手工安装 Postgres，
而且数据库状态存在一个 Docker 卷里，你可以随意清空并重建。

### Makefile = 项目的“命令面板”

[`Makefile`](../../backend/Makefile) 给冗长的命令起了短名字，让工作流
可被发现、保持一致。`make help` 会列出它们；重点有：`db-up`、
`migrate-up`、`sqlc`、`seed`、`run`。它用 `-include .env` 加载 `.env`，
使同一份设置传到每个目标。

## 如何验证

```bash
cd backend
cp .env.example .env
make db-up                # Postgres 在 Docker 中启动
docker compose ps         # 显示容器健康
go build ./...            # 模块可编译
```

## 下一步

[03 · 数据库表结构与迁移](03-database-schema.zh-CN.md) —— 设计表，
并用版本化的迁移文件创建它们。
