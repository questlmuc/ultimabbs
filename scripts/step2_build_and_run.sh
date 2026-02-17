#!/usr/bin/env bash
set -euo pipefail
ROOT="${1:-/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs}"
WORKER="$ROOT"

cd "$WORKER" >/dev/null

echo "[STEP 2] Build backend binary (standalone)"
cd "$ROOT/backend"
# Ensure dependencies resolved again
if [ -f go.mod ]; then
  go mod tidy || true
  go mod download || true
fi

echo "Building backend binary..."
go build -o "$ROOT/backend/ultimabbs" ./cmd/ultimabbs || true

echo "[STEP 2] Docker Compose (re)build & run"
docker-compose down
"$ROOT/docker-compose.yml" 2>/dev/null >/dev/null || true
 docker-compose up -d --build

echo DONE_STEP2
