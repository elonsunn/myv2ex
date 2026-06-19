# 04 · SQL 查询与 sqlc 生成的代码

> 🌐 [English](04-sqlc-queries.md) · **中文**

**提交：** `feat(backend): SQL queries & sqlc-generated code`

## 这次提交做了什么

加入手写的 SQL 查询，以及 [sqlc](https://sqlc.dev) 从它们生成的类型
安全的 Go：

- [`internal/db/queries/`](../../backend/internal/db/queries/) —— 每张表一个
  `.sql` 文件（users、nodes、topics、replies、favorites、notifications）。
  **手写。**
- [`internal/db/sqlc/`](../../backend/internal/db/sqlc/) —— `models.go`、
  `querier.go`，以及每个查询文件对应的 `*.sql.go`。**生成的——永远不
  手改。**

## 为什么在此时做

我们有了表（提交 03），但还没有从 Go 读写它们的办法。在构建会调用
这些函数的 HTTP 层之前，sqlc 先给了我们这座桥。

## 它是如何实现的

### 核心思想

> 写纯 SQL。sqlc 读取你的表结构 + 查询，生成参数类型和返回类型
> 都完全正确的 Go 函数。

你既学到真正的 SQL，*又*获得编译期的安全，且没有 ORM 把查询藏
起来。如果某个查询的列与 Go 使用它们的方式不匹配，构建就会失败
——不一致会被尽早抓出。

### 写一个查询

每个查询都有注解，让 sqlc 知道函数名和形态，例如在
[`topics.sql`](../../backend/internal/db/queries/topics.sql) 中：

```sql
-- name: GetTopicByID :one
SELECT t.id, t.title, t.content, ...,
       u.username AS author_username, n.name AS node_name
FROM topics t
JOIN users u ON u.id = t.author_id
JOIN nodes n ON n.id = t.node_id
WHERE t.id = $1;
```

- `GetTopicByID` → Go 函数名。
- `:one` → 返回单行（`:many` → 切片，`:exec` → 不返回）。
- `$1` → 第一个参数。

值得注意的查询：`SearchTopics` 针对 `search_vector` 使用
`plainto_tsquery` + `ts_rank`，实现按相关度排序的全文搜索；
`TouchTopicOnReply` 增加反范式计数器和 `last_replied_at`。

### 生成 Go

[`sqlc.yaml`](../../backend/sqlc.yaml)（提交 02 加入）告诉 sqlc 表结构
（迁移文件）和查询在哪，并要求生成 `pgx/v5` 风格的输出。然后：

```bash
make sqlc        # 运行 `sqlc generate`
```

对于上面的查询，sqlc 会生成一个 `GetTopicByIDRow` 结构体（每个被
选中的列对应一个字段）以及：

```go
func (q *Queries) GetTopicByID(ctx context.Context, id int64) (GetTopicByIDRow, error)
```

### 关于生成的类型

pgx 把可空的列映射为像 `pgtype.Timestamptz` 和 `pgtype.Int8` 这样的
包装类型（它们能通过 `.Valid` 标志表示 `NULL`）。这就是为什么生成
的结构体不用普通的 `time.Time`/`int64`。我们在 API 层（提交 06）把
它们转换成干净的 Go/JSON 值。

### 黄金法则

**每当你修改 `.sql` 文件，都要运行 `make sqlc`。** `internal/db/sqlc/`
里的文件是你 SQL 的构建产物——提交它们能让仓库无需每个人都安装
sqlc 就可构建，但你要重新生成（绝不手改）它们。

## 如何验证

```bash
cd backend
make sqlc            # 重新生成 internal/db/sqlc/（无改动则无 diff）
go build ./...       # 生成的代码可编译
```

## 下一步

[05 · 认证](05-authentication.zh-CN.md) —— 哈希密码与签发 JWT。
