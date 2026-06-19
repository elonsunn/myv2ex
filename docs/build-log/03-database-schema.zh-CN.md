# 03 · 数据库表结构与迁移

> 🌐 [English](03-database-schema.md) · **中文**

**提交：** `feat(backend): database schema & migrations`

## 这次提交做了什么

把整个数据库表结构定义为一个版本化的**迁移**，并加入打开 Postgres
连接池的 Go 代码：

- [`internal/db/migrations/0001_init.up.sql`](../../backend/internal/db/migrations/0001_init.up.sql) —— 创建所有表、索引以及全文搜索列。
- [`internal/db/migrations/0001_init.down.sql`](../../backend/internal/db/migrations/0001_init.down.sql) —— 删除它们（完全相反的操作）。
- [`internal/db/db.go`](../../backend/internal/db/db.go) —— `Connect()` 返回一个 `pgxpool.Pool`。

## 为什么在此时做

数据建模先于任何查询或处理器——其余一切都建立在这些表的形态之上。
把它做成迁移（而不是在 GUI 里点来点去）意味着表结构即代码：可审阅、
可重复、可在任何机器上重建。

## 它是如何实现的

### 为什么用迁移而不是手动改数据库

一次迁移是一对 SQL 文件：`up` 应用一个变更，`down` 撤销它。它们带
编号，所以总是以相同顺序运行。[`golang-migrate`](https://github.com/golang-migrate/migrate)
工具会在 `schema_migrations` 表中记录哪些已运行，因此：

- 同事（或一次全新的 CI 运行，或生产环境）只要运行 `make migrate-up`
  就能得到完全一致的表结构；
- 重复运行是安全的——已应用的迁移会被跳过；
- 你可以用 `make migrate-down` 回滚最近一步。

### 各表（及其背后的思路）

```mermaid
erDiagram
    users  ||--o{ topics        : 发表
    nodes  ||--o{ topics        : 归类
    topics ||--o{ replies       : 拥有
    users  ||--o{ replies       : 发表
    users  ||--o{ favorites     : 收藏
    topics ||--o{ favorites     : 被收藏
    users  ||--o{ notifications : 接收
```

值得一提的决策（都能在 `up.sql` 里看到）：

- **带 `ON DELETE CASCADE` 的外键**保持数据一致——回复不能引用
  不存在的主题，删除一个用户会清理掉他的行。
- **反范式计数器**（`topics.replies_count`、`nodes.topics_count`）避免
  在每次列表请求时执行 `COUNT(*)`；我们在添加行时维护它们。
- 在用于过滤/排序的列（`node_id`、`author_id`、最近活动）上建**索引**，
  让列表页保持快速。
- **内置于 Postgres 的全文搜索：**
  ```sql
  search_vector tsvector GENERATED ALWAYS AS (
      to_tsvector('simple', title || ' ' || content)
  ) STORED
  ```
  Postgres 会自动维护每个主题这份可搜索的形式，GIN 索引让查询它
  变得很快——真正的搜索，不需要额外的服务。

### 连接池

[`db.go`](../../backend/internal/db/db.go) 的 `Connect()` 用 `pgxpool` 打开一个
连接**池**（最多 10 个），并通过 ping 来在数据库不可达时快速失败。
连接池让许多并发的 HTTP 请求共享一组有上限的连接，而不是每个请求
都新开一个连接。

## 如何验证

```bash
cd backend
make migrate-up          # 建表
# 查看它们：
docker compose exec db psql -U v2ex -d v2ex -c '\dt'
make migrate-down        # 回滚该迁移（可选）
```

## 下一步

[04 · SQL 查询与 sqlc 生成的代码](04-sqlc-queries.zh-CN.md) —— 写纯 SQL，
并把它变成类型安全的 Go。
