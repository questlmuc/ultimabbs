#!/usr/bin/env bash
set -euo pipefail
ROOT="${1:-/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs}"
BACKEND="$ROOT/backend"

echo "[STEP 1] Backend preparation in: $BACKEND"
cd "$ROOT" >/dev/null
cd "$BACKEND" >/dev/null

# Ensure go.mod exists
if [ ! -f go.mod ]; then
  echo "go.mod not found in $BACKEND. Creating a minimal go.mod..."
  cat > go.mod <<'MOD'
module github.com/questlmuc/ultimabbs/backend

go 1.20
MOD
fi

echo "Running go mod tidy/download..."
GO_VERSION=$(go version | awk '{print $3}')
# tidy may fail if there are no dependencies; still run and ignore errors
go mod tidy || true
if [ -f go.sum ]; then
  echo "go.sum exists. Running go mod download..."
  go mod download
else
  echo "go.sum not present yet. Running go mod download (likely no deps)."
  go mod download || true
fi

echo DONE_STEP1
