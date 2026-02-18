#!/usr/bin/env bash
set -euo pipefail

ROOT="/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs"
BACKEND_URL="http://localhost:8080"

# Prereqs
if ! command -v curl >/dev/null 2>&1; then
  echo "Error: curl not found" >&2; exit 1
fi
if ! command -v jq >/dev/null 2>&1; then
  echo "Error: jq not found. Install via 'brew install jq'." >&2; exit 1
fi

echo "== JWT End-to-End Test =="
echo "ROOT=$ROOT"
echo "BACKEND_URL=$BACKEND_URL"

function register() {
  local user="$1"
  local pass="$2"
  echo "Registering user: $user"
  resp=$(curl -s -X POST -H "Content-Type: application/json" -d "{\"username\":\"$user\",\"password\":\"$pass\"}" "$BACKEND_URL/api/auth/register")
  echo "$resp" | jq .
  echo "$resp" | jq -r '.user_id // empty'
}

function login() {
  local user="$1"
  local pass="$2"
  echo "Logging in: $user"
  resp=$(curl -s -X POST -H "Content-Type: application/json" -d "{\"username\":\"$user\",\"password\":\"$pass\"}" "$BACKEND_URL/api/auth/login")
  echo "$resp" | jq .
  echo "$resp" | jq -r '.token // empty'
}

function me() {
  local token="$1"
  echo "GET /api/auth/me"
  curl -s -H "Authorization: Bearer $token" "$BACKEND_URL/api/auth/me" | jq .
}

function postMessage() {
  local token="$1"
  local board_id="$2"
  local subject="$3"
  local body="$4"
  echo "POST /api/messages (auth)"
  curl -s -X POST -H "Authorization: Bearer $token" -H "Content-Type: application/json" \
    -d "{\"board_id\":\"$board_id\",\"subject\":\"$subject\",\"body\":\"$body\"}" \
    "$BACKEND_URL/api/messages" | jq .
}

function listBoards() {
  echo "GET /api/boards (public)"
  curl -s "$BACKEND_URL/api/boards" | jq .
}

function main() {
  local u1="testuser2"
  local p1="testpass2"

  # 1) Register
  reg_id=$(register "$u1" "$p1" )
  if [ -z "$reg_id" ]; then
    echo "Warning: user_id not returned on register; continuing..."
  fi

  # 2) Login
  token=$(login "$u1" "$p1")
  if [ -z "$token" ]; then
    echo "Error: login did not return a token" >&2
    exit 1
  fi
  echo "TOKEN=$token"

  # 3) Me
  me "$token"

  # 4) Post a message (authenticated)
  # Wir brauchen ein Board-ID; hol sie von /api/boards (Public)
  boards=$(curl -s "$BACKEND_URL/api/boards" | jq -r '.[0].id')
  if [ -z "$boards" ]; then
    echo "Error: could not fetch a board_id" >&2
    exit 1
  fi
  postMessage "$token" "$boards" "Hello from JWT test" "This message is from the end-to-end test"

  # 5) Boards public
  listBoards
  echo "END"
}

main "$@"
