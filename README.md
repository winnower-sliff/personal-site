# Personal Site

基于 Nuxt 4 + Go Gin + MySQL 的个人网站（SSR + 全栈），Docker Compose 一键部署，GitHub Actions 自动发布到腾讯云。

## 技术栈

| 层 | 技术 |
|---|---|
| 前端 | Nuxt 4 (SSR) · Nuxt UI v4 · Tailwind CSS v4 · VueUse |
| 后端 | Go · Gin · GORM · JWT · Zap · Viper |
| 数据库 | MySQL 8.0 |
| 部署 | Docker Compose · Nginx · GitHub Actions |

## 目录结构

```
.
├── frontend/          # Nuxt 4 前端（app/ 为源码根）
├── backend/           # Go Gin 后端
│   ├── cmd/api/       # 入口
│   └── internal/      # config / model / handler / service / middleware / router
├── deploy/            # 部署编排
│   ├── docker-compose.yml
│   ├── nginx/nginx.conf
│   ├── mysql/init.sql
│   └── .env.example
├── .github/workflows/ # CI/CD
└── docs/
```

## 功能模块（规划）

首页/Hero · 关于 · 博客（Markdown）· 项目展示 · 联系表单 · 留言板/评论 · 友情链接 · 后台管理 · 访问统计 · 简历下载 · 暗黑模式 · 站内搜索 · RSS

## 本地开发

### 后端

```bash
cd backend
go mod tidy
go run ./cmd/api          # 默认 :8080，健康检查 http://127.0.0.1:8080/api/health
```

配置文件 `backend/config.yaml`，可用环境变量覆盖（如 `DATABASE_HOST`、`JWT_SECRET`、`CONFIG_PATH`）。

### 前端

```bash
cd frontend
npm install
npm run dev               # http://localhost:3000，/api 自动代理到本地后端
```

构建：`npm run build` 后 `node .output/server/index.mjs`。

## Docker 部署

```bash
cd deploy
cp .env.example .env      # 按需修改密码 / 站点 URL
docker compose --env-file .env up -d --build
```

访问 `http://<服务器IP>`。前端经 Nuxt SSR（:3000），`/api` 反代到后端（:8080），`/static` 托管上传资源。

## CI/CD 自动部署

推送到 `main` 分支后，GitHub Actions 通过 SSH 在服务器执行 `git pull` → `docker compose build` → `up -d`。

需在仓库 **Settings → Secrets and variables → Actions** 配置：

| Secret | 说明 |
|---|---|
| `SERVER_HOST` | 服务器公网 IP |
| `SERVER_USER` | SSH 登录用户 |
| `SERVER_SSH_KEY` | SSH 私钥（对应服务器 `~/.ssh/authorized_keys`） |
| `SERVER_PORT` | SSH 端口（一般 22） |
| `DEPLOY_PATH` | 服务器项目路径（如 `/opt/personal-site`） |

### 服务器首次初始化

```bash
# 1. 安装 Docker 与 Docker Compose
# 2. 克隆仓库
git clone <repo-url> /opt/personal-site
cd /opt/personal-site/deploy
cp .env.example .env && vim .env      # 设置密码与 SITE_URL
# 3. 配置 SSH 公钥到 ~/.ssh/authorized_keys，并将私钥填入 GitHub Secrets
# 4. 首次部署
docker compose --env-file .env up -d --build
```

之后每次 `push main` 即自动更新。

## 当前进度

- [x] 项目骨架（前后端 + 部署 + CI）
- [ ] 数据库设计与后端 API（GORM 模型 / JWT 认证）
- [ ] 前端核心页面（首页 / 博客 / 项目 / 关于）
- [ ] 互动功能（评论 / 留言 / 联系表单）
- [ ] 后台管理
- [ ] 体验增强（搜索 / RSS / 简历 / SEO）
