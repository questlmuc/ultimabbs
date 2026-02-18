#!/usr/bin/env bash
set -euo pipefail

ROOT="${1:-/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs}"
BACKEND_URL="${BACKEND_URL:-http://localhost:8080}"
DC="${DC:-docker-compose}"

cd "$ROOT"

fail() {
  echo "❌ TEST FAILED: $*" >&2
  exit 1
}

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || fail "Missing command '$1'. Install it and retry."
}

need_cmd curl
need_cmd "$DC"

# jq is strongly recommended for JSON assertions
if ! command -v jq >/dev/null 2>&1; then
  fail "Missing command 'jq'. Install via: brew install jq"
fi

http_json() {
  local method="$1"; shift
  local url="$1"; shift
  local data="${1:-}"

  if [ "$method" = "GET" ]; then
    curl -fsS "$url"
  else
    curl -fsS -X "$method" "$url" -H 'Content-Type: application/json' -d "$data"
  fi
}

assert_jq() {
  local json="$1"; shift
  echo "$json" | jq -e "$@" >/dev/null || {
    echo "--- JSON ---" >&2
    echo "$json" >&2
    echo "--- jq expr failed ---" >&2
    echo "$@" >&2
    return 1
  }
}

echo "== UltimaBBS Test Suite =="
echo "ROOT=$ROOT"
echo "BACKEND_URL=$BACKEND_URL"

# ----------------------------
# A) Docker services up?
# ----------------------------
echo "\n[A] docker-compose ps"
$DC ps

# ----------------------------
# B) DB schema checks (tables exist)
# ----------------------------
echo "\n[B] DB schema checks"
# psql is inside postgres image; use docker-compose exec
TABLES=$($DC exec -T db psql -U ultuser -d ultimabbs -Atc "SELECT tablename FROM pg_tables WHERE schemaname='public' ORDER BY tablename;")

echo "$TABLES" | sed 's/^/  /'

for t in boards messages file_areas users; do
  echo "$TABLES" | grep -qx "$t" || fail "DB table missing: $t (run migrations)"
done

# Check author column exists
AUTHOR_COL=$($DC exec -T db psql -U ultuser -d ultimabbs -Atc "SELECT 1 FROM information_schema.columns WHERE table_name='messages' AND column_name='author' LIMIT 1;")
[ "$AUTHOR_COL" = "1" ] || fail "DB column messages.author missing (apply 0003 migration)"

# ----------------------------
# C) Health endpoint
# ----------------------------
echo "\n[C] GET /health"
HEALTH=$(http_json GET "$BACKEND_URL/health")
echo "$HEALTH" | sed 's/^/  /'
assert_jq "$HEALTH" '.status=="ok" and .service=="ultimabbs" and (.db=="connected" or .db=="disconnected")' || fail "/health JSON mismatch"

# ----------------------------
# D) Boards endpoint
# ----------------------------
echo "\n[D] GET /api/boards"
BOARDS=$(http_json GET "$BACKEND_URL/api/boards")
echo "$BOARDS" | sed 's/^/  /'
assert_jq "$BOARDS" 'type=="array" and (length>=1)' || fail "/api/boards should return array"
assert_jq "$BOARDS" 'all(.[]; has("id") and has("name") and has("description") and has("type"))' || fail "/api/boards items missing keys"
# Grab a board id for message tests
BOARD_ID=$(echo "$BOARDS" | jq -r '.[0].id')
[ -n "$BOARD_ID" ] && [ "$BOARD_ID" != "null" ] || fail "Could not extract board id"
echo "  Using BOARD_ID=$BOARD_ID"

# ----------------------------
# E) File areas endpoint
# ----------------------------
echo "\n[E] GET /api/file-areas"
FA=$(http_json GET "$BACKEND_URL/api/file-areas")
echo "$FA" | sed 's/^/  /'
assert_jq "$FA" 'type=="array"' || fail "/api/file-areas should return array"
# If non-empty, validate keys
assert_jq "$FA" 'all(.[]; has("id") and has("board_id") and has("name") and has("description") and has("created_at"))' || fail "/api/file-areas items missing keys"

# ----------------------------
# F) Messages endpoints
# ----------------------------
echo "\n[F1] GET /api/messages?board_id=... (initial)"
MSGS1=$(http_json GET "$BACKEND_URL/api/messages?board_id=$BOARD_ID")
echo "$MSGS1" | sed 's/^/  /'
assert_jq "$MSGS1" 'type=="array"' || fail "messages GET should be array"

echo "\n[F2] POST /api/messages (create)"
POST_PAYLOAD=$(jq -nc --arg board_id "$BOARD_ID" --arg author "sysop" --arg subject "Final Test" --arg body "UltimaBBS DB-backed message" '{board_id:$board_id, author:$author, subject:$subject, body:$body}')
MSG_CREATED=$(http_json POST "$BACKEND_URL/api/messages" "$POST_PAYLOAD")
echo "$MSG_CREATED" | sed 's/^/  /'
assert_jq "$MSG_CREATED" --arg bid "$BOARD_ID" '.id and .board_id==$bid and .author=="sysop" and .subject=="Final Test" and (.created_at|type=="string")' || fail "POST /api/messages response mismatch"
CREATED_ID=$(echo "$MSG_CREATED" | jq -r '.id')

echo "\n[F3] GET /api/messages?board_id=... (after create)"
MSGS2=$(http_json GET "$BACKEND_URL/api/messages?board_id=$BOARD_ID")
echo "$MSGS2" | sed 's/^/  /'
assert_jq "$MSGS2" --arg cid "$CREATED_ID" 'type=="array" and any(.[]; .id==$cid)' || fail "Created message not found in GET"

echo "\n✅ ALL TESTS PASSED"
