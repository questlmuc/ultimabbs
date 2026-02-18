#!/usr/bin/env bash
set -euo pipefail

ROOT="/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs"
DC="${DC:-docker-compose}"
BACKEND_URL="${BACKEND_URL:-http://localhost:8080}"
DB_HOST="${DB_HOST:-localhost}"
DB_USER="${DB_USER:-ultuser}"
DB_PASSWORD="${DB_PASSWORD:-ultpass}"
DB_NAME="${DB_NAME:-ultimabbs}"
DSN="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:5432/${DB_NAME}?sslmode=disable"

cd "$ROOT"

echo "=== UltimaBBS: Migrate + Build + Run + Test ==="

# Step A: Migrationen
echo "[A] Migrationen anwenden..."
migrate -path backend/migrations -database "$DSN" up || echo "  (no change oder bereits aktuell)"

# Step B: Backend bauen
echo "[B] Backend bauen..."
cd backend
go mod tidy
go mod download
go build -o ultimabbs ./cmd/ultimabbs
cd "$ROOT"

# Step C: Docker Stack
echo "[C] Docker Stack (re)starten..."
$DC down
$DC up -d --build

echo "    Warte auf Backend..."
for i in $(seq 1 20); do
  if curl -s "$BACKEND_URL/health" > /dev/null 2>&1; then
    break
  fi
  sleep 1
done

# Step D: Tests
echo "[D] Endpoint-Tests..."

echo "  Health:"
curl -s "$BACKEND_URL/health" | jq .

echo "  Boards:"
curl -s "$BACKEND_URL/api/boards" | jq .

BOARD_ID=$(curl -s "$BACKEND_URL/api/boards" | jq -r '.[0].id')

echo "  File Areas:"
curl -s "$BACKEND_URL/api/file-areas" | jq .

echo "  Messages (GET board=$BOARD_ID):"
curl -s "$BACKEND_URL/api/messages?board_id=$BOARD_ID" | jq .

echo "  Messages (POST):"
curl -s -X POST "$BACKEND_URL/api/messages" \
  -H "Content-Type: application/json" \
  -d "{\"board_id\":\"$BOARD_ID\",\"author\":\"sysop\",\"subject\":\"RunAll Test\",\"body\":\"Automatischer Test\"}" | jq .

echo "  Messages (GET nach POST):"
curl -s "$BACKEND_URL/api/messages?board_id=$BOARD_ID" | jq .

echo ""
echo "=== DONE ==="
