#!/usr/bin/env bash
set -euo pipefail
ROOT="${1:-/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs}"
FRONTEND="$ROOT/frontend"

cd "$ROOT" >/dev/null
cd "$FRONTEND" >/dev/null

# Ensure frontend npm environment exists
if [ -f package.json ]; then
  npm install --silent || true
fi

# Start frontend dev server if desired (commented out by default)
# npm run dev -- --host &

echo DONE_STEP3
