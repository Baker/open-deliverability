#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
port="${1:?port}"
db="${2:?db path}"
if [[ -z "${APP_KEY:-}" && -f /tmp/m9-app.key ]]; then
    APP_KEY=$(cat /tmp/m9-app.key)
fi
KEY="${APP_KEY:-$(go run . key:generate --show)}"
exec env APP_ENV=local APP_KEY="$KEY" DATABASE_URL="$db" go run . serve --port "$port"