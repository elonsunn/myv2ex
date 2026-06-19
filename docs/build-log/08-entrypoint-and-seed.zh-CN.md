# 08 · 入口与数据填充器

> 🌐 [English](08-entrypoint-and-seed.md) · **中文**

**提交：** `feat(backend): entrypoint & data seeder`

## 这次提交做了什么

加入让后端可用的两个可执行程序，以及后端 README：

- [`cmd/api/main.go`](../../backend/cmd/api/main.go) —— 把一切串联起来
  并启动 HTTP 服务器的程序。
- [`cmd/seed/main.go`](../../backend/cmd/seed/main.go) —— 插入示例数据，
  让应用不至于空空如也。
- [`backend/README.md`](../../backend/README.zh-CN.md) —— 如何运行后端 +
  一份 API 速查。

有了这次提交，后端就**完整且可端到端运行**了。

## 为什么在此时做

到目前为止我们构建的都是库（config、db、auth、api）。一个 Go 程序
需要一个 `main()` 才能成为可执行文件。我们把它放在最后，等它依赖
的一切都存在之后再加。

## 它是如何实现的

### 为什么用 `cmd/`

Go 的约定：每个可运行程序放在 `cmd/<name>/` 下。这里 `cmd/api`
（服务器）和 `cmd/seed`（一个一次性脚本）是两个共享相同 `internal`
包的二进制。`go run ./cmd/api` 运行服务器；`go run ./cmd/seed` 运行
填充器。

### 组装根（composition root）：`cmd/api/main.go`

`main()` 是把所有部件组装起来的地方（“组装根”）：

```go
cfg := config.Load()                  // 1. 读取 env/.env
pool := db.Connect(ctx, cfg.DatabaseURL)   // 2. 连接 Postgres
srv  := api.NewServer(cfg, pool)      // 3. 构建 Server（处理器）
http.ListenAndServe(addr, srv.Router())    // 4. 提供服务
```

它还配置了**超时**（读/写/空闲），这样一个慢客户端就不能永远占住
一个连接；并实现了**优雅关停**：按下 Ctrl-C（`signal.NotifyContext`）时，
它停止接收新请求，并在退出前让进行中的请求完成。这正是玩具服务器
与一个在部署时不会丢请求的服务器之间的区别。

### 填充器：`cmd/seed/main.go`

一个全新的数据库是空的，这让 UI 很难探索。填充器会插入：

- 6 个节点（tech、programming、jobs、qna、share、play），
- 3 个用户（`demo`、`alice`、`bob`）—— 密码都是 `password123`，
- 若干带回复的主题。

它是**幂等的**：只有在不存在任何主题时才插入主题，所以重复运行
`make seed` 是安全的。它复用与服务器相同的 `internal` 包（config、db、
用于哈希的 auth）——没有重复逻辑。

## 如何验证

```bash
cd backend
go build ./...           # 两个二进制都可编译
make migrate-up          # 表结构（若尚未应用）
make seed                # 示例数据
make run                 # 启动 http://localhost:8080

# 在另一个终端中：
curl localhost:8080/health
curl localhost:8080/api/topics
curl -s -X POST localhost:8080/api/auth/login \
  -H 'content-type: application/json' \
  -d '{"email":"demo@v2ex.local","password":"password123"}'
```

后端现在是一个可工作的 REST API 了。🎉

## 下一步

[09 · 前端脚手架与 API 层](09-frontend-scaffold.zh-CN.md) —— 启动 React
应用以及与这个 API 通信的类型化客户端。
