# Personal Site

基于 Nuxt 4 + Go Gin + MySQL 的个人网站（SSR + 全栈），Docker Compose 部署，opencode SSH 手动发布到腾讯云。

## 技术栈

| 层 | 技术 |
|---|---|
| 前端 | Nuxt 4 (SSR) · Nuxt UI v4 · Tailwind CSS v4 · VueUse · markdown-it · highlight.js |
| 后端 | Go · Gin · GORM · JWT · Zap · Viper |
| 数据库 | MySQL 8.0 |
| 部署 | Docker Compose · Nginx · opencode SSH |

## 目录结构

```
.
├── frontend/          # Nuxt 4 前端（app/ 为源码根）
├── backend/           # Go Gin 后端
│   ├── cmd/api/       # 入口
│   └── internal/      # config / db / model / handler / middleware / router / pkg
└── deploy/            # 部署编排
    ├── docker-compose.yml
    ├── nginx/nginx.conf
    ├── mysql/init.sql
    ├── auto-deploy.sh # 部署脚本（手动 / cron 触发）
    └── .env.example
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

## 部署

生产部署以 **opencode SSH 手动触发** 为主，cron 作为安全网兜底（不再用 GitHub Actions——runner IP 会被腾讯云云镜封禁）。

- **手动部署**：本地 `git push origin main` 后，SSH 服务器执行部署脚本：
  ```bash
  bash ~/personal-site/deploy/auto-deploy.sh
  ```
  脚本会 `git fetch` 检测 main 新提交 → `reset --hard` → `docker compose build --pull` → `up -d` → `--force-recreate nginx`（bind mount 配置生效）→ `nginx -s reload`。
- **cron 兜底**：服务器 crontab `*/5 * * * *` 跑同一脚本，main 有新提交时自动同步，防手动遗漏。
- 部署日志：`~/auto-deploy.log`。

### 服务器首次初始化

```bash
# 1. 安装 Docker 与 Docker Compose，并配置镜像加速（见上）
# 2. 克隆仓库
git clone <repo-url> ~/personal-site
cd ~/personal-site/deploy
cp .env.example .env && vim .env          # 设置密码、SITE_URL、NGINX_PORT=80
# 3. 首次部署
docker compose --env-file .env up -d --build
# 4. （可选）配置 cron 兜底：crontab -e 加入下面一行
#    */5 * * * * /home/ubuntu/personal-site/deploy/auto-deploy.sh
```

## 当前进度

- [x] 项目骨架（前后端 + 部署）
- [x] 数据库设计与后端 API（GORM 模型 / JWT 认证）
- [x] 前端核心页面（首页 / 博客 / 项目 / 关于）
- [x] 后台管理系统（登录 / CRUD / 仪表盘 / 设置）
- [x] Docker Compose 部署（已验证整栈运行）
- [ ] 互动功能（评论 / 留言 / 联系表单）
- [ ] 体验增强（搜索 / RSS / 简历 / SEO）
