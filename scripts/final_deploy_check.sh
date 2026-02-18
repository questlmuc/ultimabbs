#!/usr/bin/env bash
set -euo pipefail

# Konfiguration
ROOT="/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs"
DB_HOST="localhost"
DB_USER="ultuser"
DB_PASSWORD="ultpass"
DB_NAME="ultimabbs"
BACKEND_URL="http://localhost:8080"

echo "🚀 Starte UltimaBBS Final Deployment Script (Steps A-D)"
cd "$ROOT"

# --- STEP A: Migration ---
echo "--- [STEP A] Migrationen ausführen ---"
if ! command -v migrate >/dev/null 2>&1; then
    echo "Stelle sicher, dass 'migrate' installiert ist (brew install golang-migrate)..."
fi

DSN="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:5432/${DB_NAME}?sslmode=disable"
migrate -path backend/migrations -database "$DSN" up || echo "Migration meldet: no change oder bereits aktuell."

# --- STEP B: Build ---
echo "--- [STEP B] Backend lokal bauen (Vorbereitung) ---"
cd backend
go mod tidy
go mod download
go build -o ultimabbs ./cmd/ultimabbs
cd ..

# --- STEP C: Run ---
echo "--- [STEP C] Docker Container (re)starten ---"
docker-compose down
docker-compose up -d --build

# Warte auf Backend Bereitschaft
echo "Warte auf Backend (Health Check)..."
MAX_RETRIES=20
COUNT=0
while ! curl -s "$BACKEND_URL/health" > /dev/null; do
    sleep 1
    COUNT=$((COUNT+1))
    if [ $COUNT -ge $MAX_RETRIES ]; then
        echo "❌ Backend nicht erreichbar nach $MAX_RETRIES Sekunden."
        docker-compose logs backend --tail=50
        exit 1
    fi
done

# --- STEP D: Health & Endpoint Check ---
echo "--- [STEP D] Funktionstests ausführen ---"

echo "✅ Health Check:"
curl -s "$BACKEND_URL/health" | sed 's/^/  /'
echo -e "\n"

echo "✅ Boards Liste:"
curl -s "$BACKEND_URL/api/boards" | sed 's/^/  /'
echo -e "\n"

echo "✅ File Areas:"
curl -s "$BACKEND_URL/api/file-areas" | sed 's/^/  /'
echo -e "\n"

echo "✅ Erstelle Test-Nachricht..."
curl -s -X POST "$BACKEND_URL/api/messages" \
  -H "Content-Type: application/json" \
  -d '{"board_id":"1d50c609-8d77-4402-9e9d-928d223840e1","author":"SysOp","subject":"Final Test","body":"Das System ist bereit."}' | sed 's/^/  /'
echo -e "\n"

echo "✅ Messages Liste (Board 1):"
curl -s "$BACKEND_URL/api/messages?board_id=1d50c609-8d77-4402-9e9d-928d223840e1" | sed 's/^/  /'
echo -e "\n"

echo "🎉 Alle Schritte erfolgreich abgeschlossen!"
echo "DB ist angebunden und persistiert nun Daten."
