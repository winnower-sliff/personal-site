#!/usr/bin/env bash
# 服务器初始化脚本（Ubuntu/Debian）：安装 Docker 并配置国内镜像加速
# 用法：sudo bash deploy/setup-server.sh
set -e

echo "==> 检查 Docker..."
if ! command -v docker &>/dev/null; then
  echo "安装 Docker..."
  curl -fsSL https://get.docker.com | sh
  systemctl enable --now docker
else
  echo "Docker 已安装：$(docker --version)"
fi

echo "==> 配置镜像加速..."
mkdir -p /etc/docker
cat > /etc/docker/daemon.json <<'EOF'
{
  "registry-mirrors": [
    "https://mirror.ccs.tencentyun.com",
    "https://docker.m.daocloud.io"
  ],
  "log-opts": { "max-size": "10m", "max-file": "3" }
}
EOF

systemctl daemon-reload
systemctl restart docker
sleep 2

echo "==> 验证..."
docker info 2>/dev/null | grep -A3 "Registry Mirrors" || true
echo ""
echo "完成！Docker 已就绪。"
