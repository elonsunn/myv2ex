# 01 · Initialize the repository

> 🌐 **English** · [中文](01-repository-scaffold.zh-CN.md)

**Commit:** `chore: initialize repository`

## What this commit does

Turns the empty folder into a git repository and adds the top-level project
files: the root `README.md`, a root `.gitignore`, and this build-log folder.

## Why start here

Every real project begins with version control. Initializing git *first* means
every subsequent change is captured as a reviewable step — which is exactly the
history this build log documents. We also set up `.gitignore` immediately so we
never accidentally commit secrets (`.env`) or generated junk (`node_modules`,
build output).

## How it's implemented

### 1. Initialize git

```bash
git init
git branch -M main          # use "main" as the default branch
```

### 2. Decide what NOT to track

The root [`.gitignore`](../../.gitignore) ignores OS noise (`.DS_Store`), logs,
and — most importantly — environment files:

```gitignore
.env
*.env
!.env.example
```

The rule is: **commit the `.env.example` template, never the real `.env`.** The
real file holds secrets (the JWT signing key, the database password). The example
documents *which* variables exist, with safe placeholder values. Each subproject
(`backend/`, `frontend/`) also has its own `.gitignore` for tool-specific output.

### 3. The README is the front door

The root [`README.md`](../../README.md) gives a newcomer the one-paragraph pitch,
the architecture in a sentence, the quick-start commands, and a table of links to
the learning guides. A good README answers "what is this and how do I run it?"
within the first screen.

## How to verify

```bash
git status            # should show the tracked files staged/committed
git log --oneline     # one commit so far
```

## What's next

[02 · Backend project setup](02-backend-setup.md) — the Go module, configuration,
the Dockerized database, and the Makefile that ties the workflow together.
