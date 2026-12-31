#!/usr/bin/env bash
set -euo pipefail
REPO=$(cd "$(dirname "$0")/.." && pwd)
PARENT=${M4_PARENT_REPO:-/tmp/od-parent-m5a}
OUT="$REPO/_docs/pr-assets/m4"
HOME_DIR=$(mktemp -d)
DB="${HOME_DIR}/database.sqlite"
PORT=47771
URL="http://127.0.0.1:${PORT}"
KEY=$(openssl rand -base64 32)
export APP_NAME='Open Deliverability'
export APP_ENV=local
export APP_DEBUG=true
export APP_KEY="base64:${KEY}"
export APP_URL="$URL"
export SERVER_HOST=127.0.0.1
export SERVER_PORT="$PORT"
export DATABASE_URL="sqlite:${DB}"
export SESSION_DRIVER=database
export CACHE_STORE=database
export QUEUE_CONNECTION=sync
export LOG_CHANNEL=stderr
export INERTIA_SSR=false
export SEED_TRIGGER_DOMAIN=seed.example.com
cd "$PARENT"
go run . migrate >/dev/null
go run . dev:users >/dev/null
go run . >/dev/null 2>&1 &
PID=$!
trap 'kill "$PID" 2>/dev/null || true' EXIT
for _ in $(seq 1 40); do
  if curl -sf "http://127.0.0.1:${PORT}/login" >/dev/null; then
    break
  fi
  sleep 0.25
done
TEAM_ID=$(sqlite3 "$DB" "select current_team_id from users where email='user@example.com' limit 1;")
sqlite3 "$DB" "insert into monitored_ips (team_id, kind, address, label, last_status, created_at, updated_at) values (${TEAM_ID}, 'ipv4', '203.0.113.50', 'Before parent IP', 'unknown', datetime('now'), datetime('now'));"
IP_ID=$(sqlite3 "$DB" "select id from monitored_ips where address='203.0.113.50' limit 1;")
node "$REPO/scripts/capture-before-parent-ip-page.mjs" "http://127.0.0.1:${PORT}" "$OUT" "$IP_ID"