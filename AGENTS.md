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
- `deploy/auto-deploy.sh` 逻辑：`git fetch` 比较 HEAD 与 origin/main → 不同则 `reset --hard` → `docker compose build --pull` → `up -d` → **`up -d --force-recreate nginx`**（nginx.conf 是 bind mount，git reset 改 inode，详见全局 skill `docker-bind-mount-inode`）→ `nginx -s reload`；HEAD 已等于 origin/main 时直接 skip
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

> 跨项目通用的环境/工具链坑已抽到全局 skill（按症状触发自动加载，见全局 AGENTS.md「知识拆分约定」），下面只列本项目特有的。已抽走的索引：
> - Docker bind mount 改文件容器看不到 / nginx.conf 改了不生效 → 全局 skill `docker-bind-mount-inode`
> - nginx 502 / upstream IP 漂移 → 全局 skill `nginx-docker-upstream-dns`
> - Git Bash 把 Windows 路径误转 → 全局 skill `gitbash-msys-path-conv`
> - dev server 退到 3001 / 端口僵尸 → 全局 skill `dev-server-port-zombie`

### 1. PowerShell → SSH 传输文件：一律用 base64

> ⚠ **PowerShell 专属**。当前默认 shell 已切到 Git Bash，常规 SSH 文件传输用 bash 原生单/双引号即可；仅当内容含极复杂引号或特殊字符时才需 base64 兜底（bash 自带 `/usr/bin/base64`）。

PowerShell 5.1 双引号会破坏 JSON（`\"` 非标准转义）；`Get-Content` 默认按 GBK 读 UTF8 文件 → 中文乱码。经 SSH 改服务器配置文件时：
```powershell
$b64 = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($content))
ssh tencent "echo $b64 | base64 -d | sed 's/\r$//' > /path/file"
```
- 服务器配置文件（nginx.conf、脚本等）**注释一律用英文**，中文注释乱码会把后续行吞进注释导致语法错误。

### 2. 国内服务器网络限制
- **Docker Hub 出站不通**：必须配 `/etc/docker/daemon.json` 的 `registry-mirrors: ["https://mirror.ccs.tencentyun.com"]`，否则 `build --pull` 失败。
- 改 daemon.json 后若 docker 起不来报 "Start request repeated too quickly"：先 `systemctl reset-failed docker` 再 start（systemd 重启限流）。

### 3. Gin 取真实客户端 IP
经 nginx 代理时 `c.ClientIP()` 默认取 RemoteAddr（代理 IP），导致按 IP 限流失效。需 `r.SetTrustedProxies(nil)` 信任 `X-Forwarded-For`。

### 4. viper 读 []string 的坑
viper `AutomaticEnv` 对 `[]string` 字段从环境变量读取会失败（string 无法 unmarshal 到 slice）。
- 对策：结构体字段标 `mapstructure:"-"` 排除自动解码，在 `Load` 里手动 `os.Getenv` + `strings.Split(",")`（见 `config.go` 的 `CorsConfig.Origins`）。

### 5. 部署 / 502 排障
- 部署失败：SSH 服务器手动 `bash deploy/auto-deploy.sh` 复现，看 `~/auto-deploy.log` 定位是 build 层还是运行层。
- 改了 nginx.conf 却没生效：八成是 bind mount inode 问题，见全局 skill `docker-bind-mount-inode`；应急 `docker restart ps-nginx` 重新挂载。
- 502 别急着改代码：对比 `docker inspect <c>` 实际 IP 与 nginx 错误日志里连的 IP 是否一致（upstream IP 漂移，见全局 skill `nginx-docker-upstream-dns`）。

## 独立功能：/console（爱情公寓梗致敬页，与主站隔离）

- 路由 `/console`：纯前端伪装页，输入密码后播放「老母猪排队跳进臭水沟」恶搞视频，致敬《爱情公寓》第一季吕子乔骗陆展博登录网址的整人桥段
- 与主站完全隔离（`layout: false`、`noindex`），无后端鉴权（密码硬编码 `CODE`），视频不入库
- 完整维护说明（梗背景/路由/视频部署/本地开发/改密码换视频）见：@docs/console.md

> 该功能低频且与主项目无关，默认无需加载。仅当任务涉及 `/console`、`console.vue`、`deploy/media` 或 `/console/prefetch` 时，再用 Read 工具读取 `@docs/console.md`，其内容作为强制指令执行。

## 项目约定

- 提交信息：Conventional Commits + 中文 subject，如 `feat(content): 归档、标签云与友链页面`
- 一个提交对应一个逻辑变更，原子可回滚
- 密码 / token / 密钥走环境变量（`.env` 已 gitignore），绝不入库
- 前端页面用 Nuxt UI 语义色（`text-muted` / `text-highlighted` / `border-default` / `bg-elevated`），评论等用户输入用 `{{ }}` 文本插值防 XSS
- 后端写接口（login/comments/messages）已接 IP 限流，新增公开写接口记得加 `middleware.RateLimit`
