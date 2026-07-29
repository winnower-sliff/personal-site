# Personal Site

基于 Nuxt 4 + Go Gin + MySQL 的个人网站（SSR + 全栈），Docker Compose 一键部署，GitHub Actions 自动发布到腾讯云。

## 技术栈

| 层 | 技术 |
|---|---|
| 前端 | Nuxt 4 (SSR) · Nuxt UI v4 · Tailwind CSS v4 · VueUse · markdown-it · highlight.js |
| 后端 | Go · Gin · GORM · JWT · Zap · Viper |
| 数据库 | MySQL 8.0 |
| 部署 | Docker Compose · Nginx · GitHub Actions |

## 目录结构

```
.
├── frontend/          # Nuxt 4 前端（app/ 为源码根）
├── backend/           # Go Gin 后端
│   ├── cmd/api/       # 入口
│   └── internal/      # config / db / model / handler / middleware / router / pkg
├── deploy/            # 部署编排
│   ├── docker-compose.yml
│   ├── nginx/nginx.conf
│   ├── mysql/init.sql
│   └── .env.example
└── .github/workflows/ # CI/CD
```

## 功能模块

前台：首页/Hero · 关于 · 博客（列表/分类/标签/Markdown 渲染/代码高亮）· 项目展示 · 友情链接 · 暗黑模式
后台：登录（JWT）· 仪表盘统计 · 文章（Markdown 编辑+预览）· 项目/友链/分类/标签 CRUD · 站点设置 · 修改密码

> 规划中（未完成）：评论/留言板 · 联系表单 · 站内搜索 · RSS · 简历 · SEO/sitemap

## 本地开发

### 后端

```bash
cd backend
cp config.example.yaml config.yaml   # 按本地 MySQL 改密码（config.yaml 已 gitignore）
go mod tidy
go run ./cmd/api                      # http://127.0.0.1:8080/api/health
```

需先建库：`CREATE DATABASE personal_site DEFAULT CHARACTER SET utf8mb4;`。启动时自动建表，并创建默认管理员 `admin / admin123`（可用环境变量 `ADMIN_PASSWORD` 覆盖）。

### 前端

```bash
cd frontend
npm install
npm run dev                           # http://localhost:3000，/api 自动代理到本地后端
```

后台：`http://localhost:3000/admin/login`（admin/admin123）。

## Docker 部署

```bash
cd deploy
cp .env.example .env                  # 修改密码 / 站点 URL
docker compose --env-file .env up -d --build
```

- 访问 `http://<IP>:${NGINX_PORT}`（默认 80）
- 后台 `http://<IP>:${NGINX_PORT}/admin/login`
- 后端首启会自动建表 + 创建管理员 `admin/admin123`，**请登录后立即修改密码**

### ⚠️ 国内服务器必做：配置镜像加速

否则 `docker compose build` 拉取 `golang/node/alpine` 基础镜像会失败。编辑服务器 `/etc/docker/daemon.json`：

```json
{
  "registry-mirrors": [
    "https://mirror.ccs.tencentyun.com",
    "https://docker.m.daocloud.io"
  ]
}
```

腾讯云服务器用 `mirror.ccs.tencentyun.com`（内网加速，推荐放首位）。改完 `sudo systemctl restart docker`。

### 常用命令

```bash
docker compose --env-file .env ps              # 查看状态
docker compose --env-file .env logs -f backend # 查看日志
docker compose --env-file .env down            # 停止
docker compose --env-file .env down -v         # 停止并删除数据卷（⚠️ 清空数据库）
```

## CI/CD 自动部署

推送到 `main` 分支后，GitHub Actions 通过 SSH 在服务器执行 `git pull` → `docker compose build` → `up -d`（见 `.github/workflows/deploy.yml`）。

在仓库 **Settings → Secrets and variables → Actions** 配置：

| Secret | 说明 |
|---|---|
| `SERVER_HOST` | 服务器公网 IP |
| `SERVER_USER` | SSH 登录用户 |
| `SERVER_SSH_KEY` | SSH 私钥（对应服务器 `~/.ssh/authorized_keys`） |
| `SERVER_PORT` | SSH 端口（一般 22） |
| `DEPLOY_PATH` | 服务器项目路径（如 `/opt/personal-site`） |

### 服务器首次初始化

```bash
# 1. 安装 Docker 与 Docker Compose，并配置镜像加速（见上）
# 2. 克隆仓库
git clone <repo-url> /opt/personal-site
cd /opt/personal-site/deploy
cp .env.example .env && vim .env          # 设置密码、SITE_URL、NGINX_PORT=80
# 3. 本地生成 SSH 密钥，公钥追加到服务器 ~/.ssh/authorized_keys，私钥填入 GitHub Secrets
# 4. 首次部署
docker compose --env-file .env up -d --build
```

之后每次 `git push origin main` 自动更新。

## 当前进度

- [x] 项目骨架（前后端 + 部署 + CI）
- [x] 数据库设计与后端 API（GORM 模型 / JWT 认证）
- [x] 前端核心页面（首页 / 博客 / 项目 / 关于）
- [x] 后台管理系统（登录 / CRUD / 仪表盘 / 设置）
- [x] Docker Compose 部署（已验证整栈运行）
- [ ] 互动功能（评论 / 留言 / 联系表单）
- [ ] 体验增强（搜索 / RSS / 简历 / SEO）
