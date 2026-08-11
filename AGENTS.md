# Personal Site 项目说明（给 AI 的项目记忆）

本文件是对全局 `~/.config/opencode/AGENTS.md` 的项目级补充。全局规则仍适用，此处只写本项目特有的上下文、命令与踩坑教训。

## 项目概况

- 全栈个人网站：Nuxt 4 (SSR) + Go Gin + MySQL 8.0，Docker Compose 部署
- 生产：腾讯云服务器 `49.235.51.123`，**无域名，仅 HTTP**（前端经 nginx 反代 /api 与 /）
- 仓库：`github.com:winnower-sliff/personal-site.git`，分支 `main`
- 默认管理员 `admin / admin123`（生产用环境变量 `ADMIN_PASSWORD` 覆盖）

## 关键命令

默认 shell 为 Git Bash（全局 `opencode.jsonc` 已配置）。

```bash
# 后端验证（国内拉模块必须配代理）
export GOPROXY=https://goproxy.cn,direct
cd backend && go build ./... && go vet ./...

# 前端验证
cd frontend && npm run build

# 前端 dev：/api 自动代理到本地 8080
cd frontend && npm run dev
# 后端 dev
cd backend && go run ./cmd/api
```

提交前必须跑 `go build/vet` + `npm run build` 双验证。

<details>
<summary>PowerShell 版（历史参考，新会话默认用上面的 bash）</summary>

```powershell
$env:GOPROXY = "https://goproxy.cn,direct"
cd backend; go build ./...; go vet ./...
cd frontend; npm run build
```
</details>

## 部署（opencode SSH 手动部署为主 + cron 兜底）

生产部署**主要靠 opencode SSH 手动触发**，cron 作为安全网保留：

- **手动部署（主）**：本地 `git push origin main` 后，opencode SSH 跑 `bash ~/personal-site/deploy/auto-deploy.sh`，立即生效（标准流程见下）
- **cron 兜底（保留）**：服务器 crontab `*/5 * * * *` 跑同一脚本，main 有新提交时自动同步，防手动遗漏
- `deploy/auto-deploy.sh` 逻辑：`git fetch` 比较 HEAD 与 origin/main → 不同则 `reset --hard` → `docker compose build --pull` → `up -d` → **`up -d --force-recreate nginx`**（见踩坑 #2，nginx.conf 是 bind mount，git reset 改 inode）→ `nginx -s reload`；HEAD 已等于 origin/main 时直接 skip
- 部署日志：服务器 `~/auto-deploy.log`

**不再用 GitHub Actions**：runner 是海外 IP，频繁 SSH 被腾讯云云镜（YunJing，iptables `YJ-FIREWALL-INPUT` 链）动态封禁；`.github/workflows/deploy.yml` 已删除。

### 手动部署标准流程（opencode 照做）

1. 本地验证 + commit + `git push origin main`
2. SSH 跑部署脚本（立即部署，不等 cron）：
   ```powershell
   ssh tencent "bash ~/personal-site/deploy/auto-deploy.sh && tail -5 ~/auto-deploy.log"
   ```
3. **大文件单独 scp**（gitignore 的，如 `deploy/media/index.mp4`）：`scp deploy/media/index.mp4 tencent:~/personal-site/deploy/media/`
4. 验证：`curl -I http://49.235.51.123/` + `ssh tencent "docker ps --format '{{.Names}}|{{.Status}}'"`

## 踩坑教训（务必避免重犯）

### 1. PowerShell → SSH 传输文件：一律用 base64

> ⚠ **PowerShell 专属**。当前默认 shell 已切到 Git Bash，常规 SSH 文件传输用 bash 原生单/双引号即可；仅当内容含极复杂引号或特殊字符时才需 base64 兜底（bash 自带 `/usr/bin/base64`）。

PowerShell 5.1 双引号会破坏 JSON（`\"` 非标准转义）；`Get-Content` 默认按 GBK 读 UTF8 文件 → 中文乱码。经 SSH 改服务器配置文件时：
```powershell
$b64 = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($content))
ssh tencent "echo $b64 | base64 -d | sed 's/\r$//' > /path/file"
```
- 服务器配置文件（nginx.conf、脚本等）**注释一律用英文**，中文注释乱码会把后续行吞进注释导致语法错误。

### 2. Docker bind mount 的 inode 陷阱
`sed -i` / `cp` 会替换文件 inode，而 bind mount 容器内仍指向旧 inode → 改了宿主文件容器看不到。
- 对策：改 bind mount 文件用 `>` 重定向（保持 inode）；若已用 `sed -i`，`docker restart <容器>` 重新挂载。
- 排查：对比 `stat -c %i` 宿主 vs `docker exec <c> stat -c %i` 容器内是否一致。

### 3. nginx upstream 在容器环境必须动态解析
`upstream { server frontend:3000; }` 在 nginx 启动时解析一次并固化，docker compose 重建容器后 IP 漂移 → 502。
- 对策（已落实在 `deploy/nginx/nginx.conf`）：
```nginx
resolver 127.0.0.11 valid=10s ipv6=off;
location / { set $u frontend:3000; proxy_pass http://$u; ... }
```
- `auto-deploy.sh` 每次部署后 `up -d --force-recreate nginx` + `nginx -s reload`（force-recreate 同时解决踩坑 #2 的 bind mount inode）。

### 4. 国内服务器网络限制
- **Docker Hub 出站不通**：必须配 `/etc/docker/daemon.json` 的 `registry-mirrors: ["https://mirror.ccs.tencentyun.com"]`，否则 `build --pull` 失败。
- 改 daemon.json 后若 docker 起不来报 "Start request repeated too quickly"：先 `systemctl reset-failed docker` 再 start（systemd 重启限流）。

### 5. Gin 取真实客户端 IP
经 nginx 代理时 `c.ClientIP()` 默认取 RemoteAddr（代理 IP），导致按 IP 限流失效。需 `r.SetTrustedProxies(nil)` 信任 `X-Forwarded-For`。

### 6. viper 读 []string 的坑
viper `AutomaticEnv` 对 `[]string` 字段从环境变量读取会失败（string 无法 unmarshal 到 slice）。
- 对策：结构体字段标 `mapstructure:"-"` 排除自动解码，在 `Load` 里手动 `os.Getenv` + `strings.Split(",")`（见 `config.go` 的 `CorsConfig.Origins`）。

### 7. 部署 / 502 排障
- 部署失败：SSH 服务器手动 `bash deploy/auto-deploy.sh` 复现，看 `~/auto-deploy.log` 定位是 build 层还是运行层。
- 改了 nginx.conf 却没生效：八成是踩坑 #2（bind mount inode），`docker restart ps-nginx` 重新挂载。
- 502 别急着改代码：对比 `docker inspect <c>` 实际 IP 与 nginx 错误日志里连的 IP 是否一致（upstream IP 漂移，见踩坑 #3）。

### 8. Git Bash (MSYS) 路径自动转换
bash 会把 `E:\foo` 自动转成 `/e/foo`（多数情况下方便）。但向 Windows 原生工具（docker、explorer 等）传参时若被误转：
- 临时加前缀 `MSYS_NO_PATHCONV=1`（如 `MSYS_NO_PATHCONV=1 docker run -v E:\path ...`）
- 或显式用 Windows 风格路径并加引号
- 排查：路径含 `:` 的参数最易被误转，看到工具报"找不到路径"先怀疑这个

## 独立功能：/console（伪装访问页）

- 路由 `/console`：与主站完全隔离（`definePageMeta({ layout: false })`），伪装成冷酷的"系统授权终端"，无导航/背景图，`meta robots: noindex`
- **纯前端伪装，无任何后端鉴权**：密码常量硬编码在 `frontend/app/pages/console.vue`（`CODE`），校验就是字符串比较；输入正确后在**同一 URL** 内三态切换（locked → granted → playing），不跳转
- 视频由 nginx 直吐静态文件：宿主 `deploy/media/index.mp4` → 容器 `/usr/share/nginx/static/media/index.mp4`。**访问用伪装端点 `/console/prefetch`**（`location = /console/prefetch { try_files /index.mp4 =404; }`，见 nginx.conf），**不要**直接用 `/static/media/index.mp4`——原因：Clash 等代理的"视频/媒体"规则会按 `.mp4` 扩展名把后者分流到无法连国内服务器的代理节点（502），伪装成无扩展名路径可绕过、走 GEOIP 直连
- 视频不入库：`.gitignore` 忽略 `deploy/media/*`（保留 `.gitkeep`）。部署时把视频重命名为 `index.mp4` 放入服务器 `deploy/media/`
- 换密码：改 `console.vue` 里的 `CODE` 常量；换视频：把新文件重命名 `index.mp4` 覆盖 `deploy/media/index.mp4`（nginx alias 已写死该文件名，无需改代码）
- 与主站之间无任何跳转/链接，彼此独立

## 项目约定

- 提交信息：Conventional Commits + 中文 subject，如 `feat(content): 归档、标签云与友链页面`
- 一个提交对应一个逻辑变更，原子可回滚
- 密码 / token / 密钥走环境变量（`.env` 已 gitignore），绝不入库
- 前端页面用 Nuxt UI 语义色（`text-muted` / `text-highlighted` / `border-default` / `bg-elevated`），评论等用户输入用 `{{ }}` 文本插值防 XSS
- 后端写接口（login/comments/messages）已接 IP 限流，新增公开写接口记得加 `middleware.RateLimit`
