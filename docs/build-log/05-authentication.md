# 05 · Authentication (bcrypt + JWT)

> 🌐 **English** · [中文](05-authentication.zh-CN.md)

**Commit:** `feat(backend): authentication`

## What this commit does

Adds the two building blocks of user authentication, isolated in their own package
so the HTTP layer can use them cleanly:

- [`internal/auth/password.go`](../../backend/internal/auth/password.go) —
  `HashPassword` / `CheckPassword` using bcrypt.
- [`internal/auth/jwt.go`](../../backend/internal/auth/jwt.go) — a `TokenManager`
  that can `Generate` and `Parse` signed JWTs.

## Why now

Auth is a self-contained concern with no HTTP dependencies, so it's natural to
build and reason about it on its own before the handlers that will call it
(commit 07).

## How it's implemented

### Passwords: hash, never store

We must **never** store raw passwords. `HashPassword` runs the password through
**bcrypt**, a deliberately slow, salted hashing algorithm:

```go
hash, _ := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
```

At login, `CheckPassword` compares a candidate against the stored hash with
`bcrypt.CompareHashAndPassword`. bcrypt's slowness is a feature — it makes
brute-forcing stolen hashes expensive. The salt (stored inside the hash) means two
users with the same password get different hashes.

### Sessions without a session table: JWT

A **JSON Web Token** is a signed, self-contained token. After verifying a
password we issue one with the user's id as the subject and an expiry:

```go
claims := jwt.RegisteredClaims{
    Subject:   strconv.FormatInt(userID, 10),
    ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
}
token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
signed, _ := token.SignedString([]byte(secret))
```

The client stores the token and sends it on later requests. Because it's signed
with our secret (`JWT_SECRET`), the server can verify it hasn't been tampered with
**without** looking anything up in the database — this is **stateless auth**.
`Parse` validates the signature + expiry and returns the user id.

`TokenManager` holds the secret and expiry (from config) so the rest of the app
just calls `tokens.Generate(id)` / `tokens.Parse(str)`.

### Why a separate package

Keeping crypto in `internal/auth` means:
- it has a tiny, testable surface (no HTTP, no DB);
- the secret-handling lives in one place;
- handlers depend on a small interface, not crypto details.

> 🔐 The signing secret comes from the environment (`JWT_SECRET`) and is never
> committed. Anyone who has it can mint valid tokens, so production uses a long,
> random value.

## How to verify

This package is exercised by the auth handlers in commit 07. After that you can:

```bash
curl -s -X POST localhost:8080/api/auth/login \
  -H 'content-type: application/json' \
  -d '{"email":"demo@v2ex.local","password":"password123"}'
# → { "token": "<jwt>", "user": {...} }
```

## What's next

[06 · HTTP foundation](06-http-foundation.md) — the server struct, JSON helpers,
DTOs, and the middleware that will plug this auth in.
