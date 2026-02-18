# UltimaBBS

> *The ultimate BBS experience — reborn for the modern web.*

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

---

## Was ist UltimaBBS?

UltimaBBS ist eine Web-basierte Neuauflage klassischer Mailbox-Systeme der 90er und frühen 2000er — inspiriert von **ProBBS**, **Remote Access** und **SuperBBS**. ANSI-Terminal im Browser, Message Areas, File Areas, Door Games — der ganze Underground-Vibe, aber als moderne Webapp.

## Quick Start

```bash
git clone https://github.com/questlmuc/ultimabbs.git
cd ultimabbs

# Migrationen + Build + Run + Test — alles in einem:
bash scripts/step_run_all.sh
```

Danach erreichbar:
- **Backend API:** http://localhost:8080
- **Frontend:** http://localhost:3000
- **Health:** http://localhost:8080/health

## Vorbedingungen

| Tool | Installation |
|------|-------------|
| Docker + Compose | [docker.com](https://docker.com) |
| Go >= 1.24 | `brew install go` |
| migrate | `brew install golang-migrate` |
| jq | `brew install jq` |

## API Endpoints

| Methode | Endpoint | Beschreibung |
|---------|----------|-------------|
| GET | `/health` | Health-Check (inkl. DB-Status) |
| GET | `/api/boards` | Alle Boards auflisten |
| GET | `/api/messages?board_id=UUID` | Messages eines Boards |
| POST | `/api/messages` | Neue Message erstellen |
| GET | `/api/file-areas` | File Areas auflisten |
| POST | `/api/file-areas` | Neue File Area erstellen |
| POST | `/api/auth/login` | Login (Stub) |
| POST | `/api/auth/register` | Register (Stub) |

### Beispiele

```bash
# Health
curl -s http://localhost:8080/health | jq .

# Boards holen
curl -s http://localhost:8080/api/boards | jq .

# Board-UUID holen und Message posten
BOARD_ID=$(curl -s http://localhost:8080/api/boards | jq -r '.[0].id')
curl -s -X POST http://localhost:8080/api/messages \
  -H "Content-Type: application/json" \
  -d "{\"board_id\":\"$BOARD_ID\",\"author\":\"sysop\",\"subject\":\"Hallo\",\"body\":\"Willkommen!\"}" | jq .

# Messages lesen
curl -s "http://localhost:8080/api/messages?board_id=$BOARD_ID" | jq .
```

## Tech-Stack

| Komponente | Technologie |
|------------|-------------|
| Backend | Go (stdlib + lib/pq + google/uuid) |
| Frontend | React + TypeScript + Vite |
| Datenbank | PostgreSQL 15 |
| Deployment | Docker + docker-compose |

## Projektstruktur

```
ultimabbs/
├── backend/
│   ├── cmd/ultimabbs/main.go    # Backend-Server
│   ├── migrations/              # SQL-Migrationen (0001-0006)
│   ├── Dockerfile
│   └── go.mod / go.sum
├── frontend/
│   ├── src/                     # React-App
│   ├── Dockerfile
│   └── package.json
├── scripts/
│   ├── step_run_all.sh          # Alles: Migrate+Build+Run+Test
│   ├── test_suite.sh            # Automatisierte Tests
│   ├── step-migrate.sh          # Nur Migrationen
│   └── final_deploy_check.sh    # Deploy + Check
├── docker-compose.yml
├── PROJECT_NOTE.md              # Architektur & Entscheidungen
├── PROJECT_RUNBOOK.md           # Runbook (Step A-D)
└── README.md
```

## Scripts

| Script | Was es tut |
|--------|-----------|
| `bash scripts/step_run_all.sh` | Migrate → Build → Docker Run → Health + Endpoints |
| `bash scripts/test_suite.sh` | Automatisierte Tests mit jq-Assertions |

## Migrationen

| # | Datei | Beschreibung |
|---|-------|-------------|
| 1 | `0001_init.up.sql` | Users-Tabelle |
| 2 | `0002_init.up.sql` | Boards, Messages, File Areas, Files |
| 3 | `0003_add_author_column.up.sql` | author-Spalte in messages |
| 4 | `0004_add_indexes_and_constraints.up.sql` | Index auf board_id |
| 5 | `0005_add_indexes_and_constraints.up.sql` | Unique-Index users, FK |
| 6 | `0006_refine_and_optimize.up.sql` | Index auf created_at |

```bash
migrate -path backend/migrations \
  -database "postgres://ultuser:ultpass@localhost:5432/ultimabbs?sslmode=disable" up
```

## Roadmap

- [x] **v0.0** — Projektstruktur & Dokumentation
- [x] **v0.1** — MVP: Health + Boards + Messages + File Areas + Docker
- [x] **v0.2** — PostgreSQL-Anbindung, Migrationen, Test-Suite
- [ ] **v0.3** — Frontend: Terminal-UI (xterm.js) + Login
- [ ] **v0.4** — Echte JWT-Auth + WebSocket
- [ ] **v0.5** — File Upload/Download + Dupe-Checker
- [ ] **v0.6** — Door Games Plugin-System
- [ ] **v1.0** — Production Release

## Lizenz

MIT — siehe [LICENSE](LICENSE).

---

*Built with 👾 by [questlmuc](https://github.com/questlmuc)*
