#!/usr/bin/env bash
set -euo pipefail

# Defaults
DB_HOST="${DB_HOST:-localhost}"
DB_USER="${DB_USER:-ultuser}"
DB_PASSWORD="${DB_PASSWORD:-ultpass}"
DB_NAME="${DB_NAME:-ultimabbs}"
MIGRATE_BIN="${MIGRATE_BIN:-migrate}"

echo "=== STEP: migrate-init ==="

# Ensure migrations directory exists
if [ ! -d "backend/migrations" ]; then
  echo "Error: backend/migrations directory not found"
  exit 1
fi

# Install migrate if not available (best effort)
if ! command -v "$MIGRATE_BIN" >/dev/null 2>&1; then
  echo "migrate not found. Installing..."
  if command -v go >/dev/null 2>&1; then
    GO111MODULE=on go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
    export PATH="$PATH:$(go env GOPATH)/bin"
  else
    echo "Error: go not installed. Please install Go or provide a migrate binary."
    exit 1
  fi
fi

DSN="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:5432/${DB_NAME}?sslmode=disable"

echo "Running migration..."
"${MIGRATE_BIN}" -path backend/migrations -database "$DSN" up

# Step to apply 0003 (author)
if [ -f backend/migrations/0003_add_author_column.up.sql ]; then
  echo "Applying additional migration 0003..."
  "${MIGRATE_BIN}" -path backend/migrations -database "$DSN" up
fi

# Step to apply 0004
if [ -f backend/migrations/0004_add_indexes_and_constraints.up.sql ]; then
  echo "Applying additional migration 0004..."
  "${MIGRATE_BIN}" -path backend/migrations -database "$DSN" up
fi

 echo "Migration completed."
