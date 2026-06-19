# 05 · 认证（bcrypt + JWT）

> 🌐 [English](05-authentication.md) · **中文**

**提交：** `feat(backend): authentication`

## 这次提交做了什么

加入用户认证的两块基石，并隔离在各自的包里，让 HTTP 层能干净地
使用它们：

- [`internal/auth/password.go`](../../backend/internal/auth/password.go) ——
  用 bcrypt 实现 `HashPassword` / `CheckPassword`。
- [`internal/auth/jwt.go`](../../backend/internal/auth/jwt.go) —— 一个能
  `Generate`（生成）和 `Parse`（解析）签名 JWT 的 `TokenManager`。

## 为什么在此时做

认证是一个自包含、不依赖 HTTP 的关注点，所以在调用它的处理器
（提交 07）之前，先单独构建并理清它是很自然的。

## 它是如何实现的

### 密码：哈希，绝不明文存储

我们**绝不能**存储明文密码。`HashPassword` 让密码经过 **bcrypt**——
一种故意做得很慢、带盐的哈希算法：

```go
hash, _ := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
```

登录时，`CheckPassword` 用 `bcrypt.CompareHashAndPassword` 把候选密码
与存储的哈希比对。bcrypt 的慢是一个特性——它让暴力破解被盗哈希
的代价很高。盐（存在哈希内部）意味着两个密码相同的用户会得到
不同的哈希。

### 没有会话表的会话：JWT

**JSON Web Token** 是一个签名的、自包含的令牌。校验密码之后，我们
签发一个以用户 id 作为 subject、并带过期时间的 token：

```go
claims := jwt.RegisteredClaims{
    Subject:   strconv.FormatInt(userID, 10),
    ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
}
token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
signed, _ := token.SignedString([]byte(secret))
```

客户端保存这个 token，并在后续请求中带上。由于它用我们的密钥
（`JWT_SECRET`）签名，服务器**无需**在数据库中查任何东西就能验证它
未被篡改——这就是**无状态认证**。`Parse` 校验签名 + 过期时间，并
返回用户 id。

`TokenManager` 持有密钥和过期时间（来自配置），所以应用其余部分
只需调用 `tokens.Generate(id)` / `tokens.Parse(str)`。

### 为什么单独建一个包

把加密相关代码放在 `internal/auth` 意味着：
- 它有一个很小、可测试的接口面（没有 HTTP、没有数据库）；
- 密钥处理集中在一处；
- 处理器依赖的是一个小接口，而非加密细节。

> 🔐 签名密钥来自环境变量（`JWT_SECRET`），永远不提交进仓库。
> 任何拿到它的人都能伪造有效 token，所以生产环境要用一个长而
> 随机的值。

## 如何验证

这个包由提交 07 中的认证处理器来调用。在那之后你可以：

```bash
curl -s -X POST localhost:8080/api/auth/login \
  -H 'content-type: application/json' \
  -d '{"email":"demo@v2ex.local","password":"password123"}'
# → { "token": "<jwt>", "user": {...} }
```

## 下一步

[06 · HTTP 基础设施](06-http-foundation.zh-CN.md) —— server 结构体、JSON
辅助函数、DTO，以及将把这套认证接入进来的中间件。
