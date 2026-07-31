#!/bin/bash
# Pull-based auto-deploy: invoked by cron every 5 minutes.
# Deploys when main has a new commit. Avoids GitHub runner being blocked by
# the host security (YunJing) firewall, since the server pulls from GitHub itself.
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
docker image prune -f >> "$LOG" 2>&1
# Reload nginx to refresh upstream DNS after containers may have been recreated
docker exec ps-nginx nginx -s reload >> "$LOG" 2>&1 || true
echo "[$(date '+%F %T')] deploy done: $REMOTE" >> "$LOG"
