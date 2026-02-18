# UltimaBBS — MVP Runbook

> Komplettanleitung: Migration, Build, Run, Test

---

## Vorbedingungen

- Docker + docker-compose installiert und lauffähig
- Go >= 1.24 installiert (`go version`)
- `migrate` installiert (`brew install golang-migrate`)
- `jq` installiert (`brew install jq`)
- PostgreSQL läuft als Docker-Container (via docker-compose)

## Schnellstart

```bash
cd /Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs

# Alles in einem Schritt: Migration + Build + Run + Health-Check
bash scripts/step_run_all.sh

# Oder: Vollständige Test-Suite mit Assertions
bash scripts/test_suite.sh
```

---

## Step A — Migrationen

Migrationen liegen in `backend/migrations/`:

| Datei | Beschreibung |
|-------|-------------|
| 0001_init.up.sql | Users-Tabelle |
| 0002_init.up.sql | Boards, Messages, File Areas, Files |
| 0003_add_author_column.up.sql | `author TEXT` Spalte in messages |
| 0004_add_indexes_and_constraints.up.sql | Index auf board_id |
| 0005_add_indexes_and_constraints.up.sql | Unique Index users, FK messages→boards |
| 0006_refine_and_optimize.up.sql | Index auf file_areas.created_at |

### Manuell ausführen

```bash
cd /Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs
migrate -path backend/migrations \
  -database "postgres://ultuser:ultpass@localhost:5432/ultimabbs?sslmode=disable" up
```

### Tabellen prüfen

```bash
docker-compose exec db psql -U ultuser -d ultimabbs -c "\dt"
```

Erwartete Tabellen: `boards`, `file_areas`, `files`, `messages`, `schema_migrations`, `users`

---

## Step B — Backend Build

```bash
cd backend
go mod tidy
go mod download
go build -o ultimabbs ./cmd/ultimabbs
```

---

## Step C — Docker Run

```bash
cd /Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs
docker-compose down
docker-compose up -d --build
```

### Container prüfen

```bash
docker-compose ps
```

Erwartete Container:
- `ultimabbs-backend-1` (Port 8080)
- `ultimabbs-db-1` (Port 5432)
- `ultimabbs-frontend-1` (Port 3000)

---

## Step D — Health-Check & Endpoint-Tests

### Health

```bash
curl -s http://localhost:8080/health
```

Erwarteter Output:
```json
{"db":"connected","service":"ultimabbs","status":"ok"}
```

### Boards

```bash
curl -s http://localhost:8080/api/boards
```

Erwarteter Output: Array mit 4 Boards (General, Netmail, EchoMail, Elite Circle), UUIDs als IDs.

### Messages (GET)

```bash
# Board-UUID holen
BOARD_ID=$(curl -s http://localhost:8080/api/boards | jq -r '.[0].id')
curl -s "http://localhost:8080/api/messages?board_id=$BOARD_ID"
```

### Messages (POST)

```bash
BOARD_ID=$(curl -s http://localhost:8080/api/boards | jq -r '.[0].id')
curl -s -X POST http://localhost:8080/api/messages \
  -H "Content-Type: application/json" \
  -d "{\"board_id\":\"$BOARD_ID\",\"author\":\"sysop\",\"subject\":\"Test\",\"body\":\"Hallo BBS\"}"
```

### File Areas

```bash
curl -s http://localhost:8080/api/file-areas
```

### Automatisierte Test-Suite

```bash
bash scripts/test_suite.sh
```

Erwarteter Output: `✅ ALL TESTS PASSED`

---

## Troubleshooting

| Problem | Lösung |
|---------|--------|
| `migrate: command not found` | `brew install golang-migrate` |
| `jq: command not found` | `brew install jq` |
| DB Ping failed | `docker-compose up -d db` und warten |
| `relation "boards" does not exist` | Migrationen ausführen (Step A) |
| `column "author" does not exist` | Migration 0003 anwenden |
| `invalid input syntax for type uuid` | Echte Board-UUID verwenden (nicht "1") |
| Docker build fails (go.sum missing) | Dockerfile nutzt `golang:1.24-alpine` + `COPY go.mod go.sum ./` |

---

## Scripts-Übersicht

| Script | Beschreibung |
|--------|-------------|
| `scripts/step_run_all.sh` | Migration + Build + Run + Health (alles) |
| `scripts/test_suite.sh` | Automatisierte Tests mit jq-Assertions |
| `scripts/step-migrate.sh` | Nur Migrationen ausführen |
| `scripts/final_deploy_check.sh` | Deploy + Health + Endpoint-Check |

---

## Nächste Schritte

- [ ] Frontend UI: Terminal-Look mit xterm.js, Login-Screen
- [ ] Echte JWT-Auth (bcrypt, Token-Validierung)
- [ ] WebSocket für Live-Updates
- [ ] File Upload/Download mit Streaming
- [ ] Dupe-Checker (SHA-256)
- [ ] Upload/Download-Ratio Tracking
- [ ] Door Games Plugin-System

---

*Erstellt: 2026-02-17 | Projekt: UltimaBBS | Autor: Questl2000 👾*
