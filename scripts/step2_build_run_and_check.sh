#!/usr/bin/env bash
set -euo pipefail

ROOT="${1:-/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs}"

cd "$ROOT"

echo "[STEP2] UltimaBBS build/run/check"
echo "ROOT=$ROOT"

if ! command -v docker-compose >/dev/null 2>&1; then
  echo "ERROR: docker-compose not found in PATH"
  exit 1
fi
if ! command -v curl >/dev/null 2>&1; then
  echo "ERROR: curl not found in PATH"
  exit 1
fi

echo "[STEP2] docker-compose down (ignore errors)"
docker-compose down >/dev/null 2>&1 || true

echo "[STEP2] docker-compose up -d --build"
docker-compose up -d --build

BACKEND_BASE="http://localhost:8080"

echo "[STEP2] waiting for backend health..."
for i in {1..40}; do
  if curl -fsS "$BACKEND_BASE/health" >/dev/null 2>&1; then
    echo "Backend is up."
    break
  fi
  sleep 0.25
  if [ "$i" -eq 40 ]; then
    echo "ERROR: backend did not become healthy in time."
    echo "---- docker-compose ps ----"
    docker-compose ps || true
    echo "---- docker-compose logs backend (tail 200) ----"
    docker-compose logs backend --tail=200 || true
    exit 1
  fi
done

echo "\n[CHECK] GET /health"
curl -fsS "$BACKEND_BASE/health" | sed 's/^/  /'

echo "\n[CHECK] GET /api/boards"
curl -fsS "$BACKEND_BASE/api/boards" | sed 's/^/  /'

echo "\n[CHECK] POST /api/auth/login (stub)"
curl -fsS -X POST "$BACKEND_BASE/api/auth/login" \
  -H 'Content-Type: application/json' \
  -d '{"username":"sysop","password":"password"}' | sed 's/^/  /'

echo "\n[CHECK] POST /api/auth/register (stub)"
curl -fsS -X POST "$BACKEND_BASE/api/auth/register" \
  -H 'Content-Type: application/json' \
  -d '{"username":"newuser","password":"password"}' | sed 's/^/  /'

echo "\n[CHECK] GET /api/messages (board_id=1)"
curl -fsS "$BACKEND_BASE/api/messages?board_id=1" | sed 's/^/  /'

echo "\n[CHECK] POST /api/messages"
curl -fsS -X POST "$BACKEND_BASE/api/messages" \
  -H 'Content-Type: application/json' \
  -d '{"board_id":"1","author":"sysop","subject":"Welcome","body":"UltimaBBS is online."}' | sed 's/^/  /'

echo "\n[CHECK] GET /api/messages (board_id=1) after POST"
curl -fsS "$BACKEND_BASE/api/messages?board_id=1" | sed 's/^/  /'

echo "\n[CHECK] GET /api/file-areas (stub)"
curl -fsS "$BACKEND_BASE/api/file-areas" | sed 's/^/  /'

echo "\n[CHECK] GET /ws (stub)"
curl -fsS "$BACKEND_BASE/ws" | sed 's/^/  /'

echo "\n[STEP2] DONE_STEP2"
