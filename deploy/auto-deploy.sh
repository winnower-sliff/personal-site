#!/bin/bash
# Deploy script: pulls latest main and rebuilds containers. Triggered either
# manually (bash deploy/auto-deploy.sh) for immediate deploy, or by cron every
# 5 minutes as a safety net that auto-syncs main if a manual deploy is missed.
# Skips when HEAD already matches origin/main.
set -e

REPO=/home/ubuntu/personal-site
LOG=/home/ubuntu/auto-deploy.log

# Prevent concurrent deploys
exec 9>/tmp/auto-deploy.lock
if ! flock -n 9; then
  echo "[$(date '+%F %T')] another deploy in progress, skip" >> "$LOG"
  exit 0
fi

cd "$REPO"
git fetch origin main --quiet
LOCAL=$(git rev-parse HEAD)
REMOTE=$(git rev-parse origin/main)

# Skip when nothing new
if [ "$LOCAL" = "$REMOTE" ]; then
  exit 0
fi

echo "[$(date '+%F %T')] deploying $LOCAL -> $REMOTE" >> "$LOG"
git reset --hard origin/main
cd deploy
docker compose --env-file .env build --pull >> "$LOG" 2>&1
docker compose --env-file .env up -d --remove-orphans >> "$LOG" 2>&1
# nginx.conf is a bind mount; `git reset` changes its inode but `up -d` won't
# recreate nginx when its service definition is unchanged, leaving the container
# pinned to the old config. Force-recreate nginx so the bind mount re-resolves.
docker compose --env-file .env up -d --force-recreate nginx >> "$LOG" 2>&1
docker image prune -f >> "$LOG" 2>&1
# Reload nginx to refresh upstream DNS after containers may have been recreated
docker exec ps-nginx nginx -s reload >> "$LOG" 2>&1 || true
echo "[$(date '+%F %T')] deploy done: $REMOTE" >> "$LOG"
