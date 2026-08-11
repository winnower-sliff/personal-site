# /console —— 爱情公寓「老母猪」整人梗致敬页

> 本文档从项目根 `AGENTS.md` 剥离而来。**默认无需加载**，仅当任务涉及 `/console`、`console.vue`、`deploy/media`、`/console/prefetch` 时再用 Read 工具读取，内容作为强制指令执行。

## 这是什么梗

致敬《爱情公寓》第一季的经典整人桥段：吕子乔把一段荒诞恶搞视频「老母猪排队跳进臭水沟」伪装成诱饵，打电话骗朋友（陆展博等）去登录某个网址，对方登录后猝不及防看到这段视频。本质是「诱饵网址 + 恶搞视频整蛊」。

本站的 `/console` 复刻这个套路：表面伪装成一个冷酷的「系统授权终端」，骗访客输入授权码，校验通过后才放出「老母猪排队跳进臭水沟」视频。

## 功能概述

- 路由 `/console`：与主站完全隔离（`definePageMeta({ layout: false })`），无导航/背景图，`meta robots: noindex`，页面 title 为 `Console`
- **纯前端伪装，无任何后端鉴权**：密码常量硬编码在 `frontend/app/pages/console.vue` 的 `CODE`，校验就是字符串比较
- 输入正确后**同一 URL 内三态切换**（locked → granted → playing），不跳转
- 与主站之间无任何跳转/链接，彼此独立
- 视频播放区下方有一行「老母猪排队跳进臭水沟」致敬字幕

## 视频与部署

- 视频由 nginx 直吐静态文件：宿主 `deploy/media/index.mp4` → 容器 `/usr/share/nginx/static/media/index.mp4`
- **访问用伪装端点 `/console/prefetch`**（nginx `location = /console/prefetch { try_files /index.mp4 =404; }`，见 `deploy/nginx/nginx.conf`），**不要**直接用 `/static/media/index.mp4`
  - 原因：Clash 等代理的「视频/媒体」规则会按 `.mp4` 扩展名把后者分流到无法连国内服务器的代理节点（502），伪装成无扩展名路径可绕过、走 GEOIP 直连
- 视频不入库：`.gitignore` 忽略 `deploy/media/*`（保留 `deploy/media/.gitkeep`）
- 部署时把视频重命名为 `index.mp4` 放入服务器 `deploy/media/`（大文件单独 scp，见根 `AGENTS.md` 的部署流程）

## 本地开发

dev 下没有 nginx，`/console/prefetch` 由 Nuxt server route 兜底：

- `frontend/server/routes/console/prefetch.get.ts`：仅 `import.meta.dev` 时生效，流式返回 `deploy/media/index.mp4`（支持 Range/seek）；生产直接 404（由 nginx 接管，请求不经 Nuxt）
- 本地需自备视频：把文件命名为 `index.mp4` 放到 `deploy/media/`（该目录 gitignore，不入库）
- 启动：`cd frontend && npm run dev`，访问 http://localhost:3000/console

## 改密码 / 换视频

- 换密码：改 `frontend/app/pages/console.vue` 里的 `CODE` 常量
- 换视频：把新文件重命名 `index.mp4` 覆盖 `deploy/media/index.mp4`（nginx alias 与 dev route 都已写死该文件名，无需改代码）
