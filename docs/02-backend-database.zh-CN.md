# 02 · 后端：数据库与 sqlc

> 🌐 [English](02-backend-database.md) · **中文**

这是数据存放之处。我们会讲三件事：

1. **表结构设计** —— 有哪些表，它们如何关联。
2. **迁移（Migrations）** —— 我们如何创建并对表结构做版本管理。
3. **sqlc** —— 我们如何写纯 SQL，并免费得到类型安全的 Go。

---

## 1. 表结构设计

完整的表结构在一个文件里：
[`internal/db/migrations/0001_init.up.sql`](../backend/internal/db/migrations/0001_init.up.sql)。
建议对照本指南一起打开它。

各表及其关系：

```mermaid
erDiagram
    users   ||--o{ topics        : "发表"
    nodes   ||--o{ topics        : "归类"
    topics  ||--o{ replies       : "拥有"
    users   ||--o{ replies       : "发表"
    users   ||--o{ favorites     : "收藏"
    topics  ||--o{ favorites     : "被收藏"
    users   ||--o{ notifications : "接收"
```

关键设计决策及其背后的思路：

### 主键与外键
每张表都有一个 `BIGSERIAL PRIMARY KEY id`（自增数字）。一张表中的行
通过**外键**指向另一张表，例如 `topics.author_id` 引用 `users.id`。
`REFERENCES users(id) ON DELETE CASCADE` 子句的意思是“如果某个用户被删除，
连同删除他的主题”——这由数据库强制执行，所以不会出现一个主题指向
不存在的用户的情况。

### 反范式计数器
`topics.replies_count` 和 `nodes.topics_count` 存的是我们*本可以*通过
数行得到的数字。我们改为维护一个累加计数器，这样列表页就不必在每次
请求时执行 `COUNT(*)`。代价是：添加回复时必须记得更新该计数器
（我们在事务中完成——见指南 03）。这种“反范式”是经典的性能优化手段。

### 索引
在表结构底部你会看到 `CREATE INDEX` 语句。索引就像书的目录——
它让 Postgres 无需扫描整张表就能快速找到行。我们在用于过滤或排序
的列上建索引，例如 `idx_topics_node_id`（按节点列出主题）和
`idx_topics_last_active`（按最近活动时间排序信息流）。

### 全文搜索
这一行很特别：

```sql
search_vector tsvector GENERATED ALWAYS AS (
    to_tsvector('simple', title || ' ' || content)
) STORED
```

Postgres 能为文本建立搜索索引。`tsvector` 是标题 + 正文经过预处理后、
可被搜索的形式。`GENERATED ALWAYS … STORED` 意味着每当该行变化时
Postgres 会自动保持它同步——我们从不手动设置它。`idx_topics_search_vector`
这个 GIN 索引让搜索它变得很快。搜索查询（在 `topics.sql` 中）用
`@@ plainto_tsquery(...)` 来匹配，用 `ts_rank(...)` 按相关度排序。
这是真正的搜索，不需要额外的服务。

---

## 2. 迁移（Migrations）

**迁移**是对数据库表结构的版本化变更。我们不手动改数据库，而是
写 SQL 文件并按顺序应用它们。这意味着任何人（包括未来的你、
同事或服务器）都能从零重建出一模一样的表结构。

每次迁移有两个文件：

```
0001_init.up.sql     # 应用变更（CREATE TABLE …）
0001_init.down.sql   # 撤销它（DROP TABLE …）
```

我们使用 [`golang-migrate`](https://github.com/golang-migrate/migrate) 工具：

```bash
make migrate-up          # 应用所有待执行的 "up" 迁移
make migrate-down        # 回滚最近的一次
make migrate-create name=add_tags   # 生成下一个编号的一对文件
```

`migrate` 会在 `schema_migrations` 表中记录哪些迁移已执行，所以
重复运行 `migrate-up` 是安全的——它会跳过已应用的迁移。

> **修改表结构时的工作流：** 创建一个*新的*迁移
> （`make migrate-create name=...`），而不要去改旧的。旧迁移
> 是历史记录；改它会让不同数据库之间逐渐不一致。

---

## 3. sqlc —— 类型安全的 SQL

核心思想如下，非常值得内化：

> **你写纯 SQL 查询。`sqlc` 读取它们（以及你的表结构），生成
> 参数类型和返回类型都完全正确的 Go 函数。**

你既能学习并使用真正的 SQL，*又*能让 Go 编译器帮你抓出诸如
列名写错或类型不对之类的错误——而这一切都不需要一个把查询藏起来
的重型 ORM。

### 它是如何串起来的

1. **查询**位于 [`internal/db/queries/`](../backend/internal/db/queries/)，
   每张表一个文件。每个查询都有一行注解：

   ```sql
   -- name: GetTopicByID :one
   SELECT t.id, t.title, ... FROM topics t
   JOIN users u ON u.id = t.author_id
   WHERE t.id = $1;
   ```
   - `GetTopicByID` 成为 Go 函数名。
   - `:one` 表示“返回单行”（`:many` = 切片，`:exec` = 不返回行）。
   - `$1` 是第一个参数。

2. **配置**是 [`sqlc.yaml`](../backend/sqlc.yaml)。它告诉 sqlc 表结构在哪
   （迁移文件）、查询在哪，并指定“生成 `pgx/v5` 风格的 Go”。

3. **生成**：
   ```bash
   make sqlc       # 运行 `sqlc generate`
   ```
   这会写入 [`internal/db/sqlc/`](../backend/internal/db/sqlc/)。**你永远
   不要手改这些文件**——它们是从你的 SQL 重新生成的。对于上面的查询，
   sqlc 会生成：

   ```go
   func (q *Queries) GetTopicByID(ctx context.Context, id int64) (GetTopicByIDRow, error)
   ```

   注意它推断出参数是 `int64`，并构建了一个 `GetTopicByIDRow` 结构体，
   每个被选中的列对应一个字段。

### 黄金法则

**每当你修改 `.sql` 文件，都要运行 `make sqlc`** 来重新生成 Go 代码。
如果忘了，Go 代码就会与你的 SQL 不一致，你会得到编译错误
（这正是 sqlc 在尽职——帮你抓出不一致）。

### 为什么时间戳长得怪怪的（`pgtype.Timestamptz`）

生成的结构体用的是 `pgtype.Timestamptz`、`pgtype.Int8` 这类类型，
而不是 `time.Time` 和 `int64`。这是因为 Postgres 的列可以为
`NULL`，而这些包装类型能表示“没有值”（`.Valid == false`）。
我们在 API 层的 DTO 转换器
（[`internal/api/dto.go`](../backend/internal/api/dto.go)）里把它们转成
干净的 Go 类型——见 `tsTime`、`tsTimePtr` 和 `int8Ptr` 等辅助函数。

➡️ 下一篇：[03 · 后端：HTTP API](03-backend-api.zh-CN.md)
