#!/usr/bin/env bash
set -euo pipefail
ROOT="${1:-/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs}"

echo "Schritt 1: Ordnerstruktur erstellen unter ${ROOT}"

# Root
mkdir -p "$ROOT"

# Backend Struktur
mkdir -p "$ROOT/backend/cmd/ultimabbs"
mkdir -p "$ROOT/backend/internal/auth"
mkdir -p "$ROOT/backend/internal/user"
mkdir -p "$ROOT/backend/internal/board"
mkdir -p "$ROOT/backend/internal/message"
mkdir -p "$ROOT/backend/internal/files"
mkdir -p "$ROOT/backend/internal/dupecheck"
mkdir -p "$ROOT/backend/internal/ratio"
mkdir -p "$ROOT/backend/internal/stats"
mkdir -p "$ROOT/backend/internal/ws"
mkdir -p "$ROOT/backend/pkg/db"
mkdir -p "$ROOT/backend/pkg/api"
mkdir -p "$ROOT/backend/pkg/config"
mkdir -p "$ROOT/backend/migrations"

# Frontend Struktur
mkdir -p "$ROOT/frontend/src/components"
mkdir -p "$ROOT/frontend/src/terminal"
mkdir -p "$ROOT/frontend/public"

# Docker-Verzeichnis
mkdir -p "$ROOT/docker"

echo "DONE_STEP1"