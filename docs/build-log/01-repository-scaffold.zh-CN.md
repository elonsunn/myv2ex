# 01 · 初始化仓库

> 🌐 [English](01-repository-scaffold.md) · **中文**

**提交：** `chore: initialize repository`

## 这次提交做了什么

把空文件夹变成一个 git 仓库，并加入顶层项目文件：根目录的
`README.md`、根目录的 `.gitignore`，以及这个 build-log 文件夹。

## 为什么从这里开始

每个真实项目都从版本控制开始。*先*初始化 git，意味着之后的每一次
改动都被记录成一个可审阅的步骤——而这正是本构建日志所记录的历史。
我们也立即设置 `.gitignore`，以免不小心提交了机密（`.env`）或生成的
垃圾（`node_modules`、构建产物）。

## 它是如何实现的

### 1. 初始化 git

```bash
git init
git branch -M main          # 用 "main" 作为默认分支
```

### 2. 决定哪些东西不纳入版本管理

根目录的 [`.gitignore`](../../.gitignore) 会忽略操作系统噪声
（`.DS_Store`）、日志，以及——最重要的——环境变量文件：

```gitignore
.env
*.env
!.env.example
```

规则是：**提交 `.env.example` 模板，永远不提交真实的 `.env`。** 真实
文件保存机密（JWT 签名密钥、数据库密码）。example 文件则记录*存在
哪些*变量，并给出安全的占位值。每个子项目（`backend/`、`frontend/`）
也有各自的 `.gitignore` 来忽略工具特定的产物。

### 3. README 是大门

根目录的 [`README.md`](../../README.zh-CN.md) 给新人一段话的项目介绍、
一句话的架构、快速开始命令，以及一张指向学习指南的链接表。一个好的
README 会在第一屏内就回答“这是什么、我该怎么运行它？”。

## 如何验证

```bash
git status            # 应显示已暂存/已提交的文件
git log --oneline     # 目前只有一个提交
```

## 下一步

[02 · 后端项目搭建](02-backend-setup.zh-CN.md) —— Go 模块、配置、
容器化数据库，以及把工作流串起来的 Makefile。
