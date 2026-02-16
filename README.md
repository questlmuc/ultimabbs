# ultimabbs
Old-Style BBS teleported into year 202X

# UltimaBBS

> *The ultimate BBS experience — reborn for the modern web.*

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

---

## Was ist UltimaBBS?

UltimaBBS ist eine Web-basierte Neuauflage klassischer Mailbox-Systeme der 90er und frühen 2000er — inspiriert von **ProBBS**, **Remote Access** und **SuperBBS**. Alle Features der alten Welt, gebaut mit der Technik von 2025.

ANSI-Terminal im Browser. Message Areas. File Areas mit Upload/Download-Ratio. Dupe-Checker. Door Games. Multi-Node. SysOp-Tools. Der ganze Underground-Vibe — aber als moderne Webapp.

## Features

### Klassisch (originalgetreu)
- 🖥️ ANSI/ASCII-Terminal-Look im Browser
- 💬 Message Areas (lokal, EchoMail, Netmail)
- 📁 File Areas mit Upload/Download & Beschreibungen
- 🎮 Door Games (Plugin-System)
- 👥 Multi-Node Support
- 🔐 User-Levels & Zugangsgruppen (SysOp, CoSysOp, User, Newuser)
- 📋 Bulletins, Oneliners, Last Callers, Statistiken
- 🗳️ Voting Booths
- 💬 Split-Screen Chat
- 🛠️ SysOp-Tools (User Editor, Config, Logs)

### Elite / Warez-Flair
- ⚖️ Upload/Download-Ratio pro User
- 🔍 Dupe-Checker (Hash-basiert, Byte-Compare Fallback)
- 🏆 Elite-Badges & Rang-System
- 📊 Detaillierte Transfer-Statistiken
- 🎨 Customizable ANSI-Themes (NFO-Style)

### Modern (2025)
- 🌐 Web-Frontend mit Terminal-Rendering (xterm.js)
- 🔌 WebSocket für Echtzeit-Chat & Live-Updates
- 🔗 REST API
- 🐘 PostgreSQL Backend
- 🐳 Docker-Deployment (`docker-compose up` und los)
- 🔑 Moderne Auth (JWT, optional OAuth2/2FA)
- 📱 Mobile-friendly (Retro-Look, aber responsive)
- 🧩 Plugin-System für Door Games & Erweiterungen

## Tech-Stack

| Komponente | Technologie |
|------------|-------------|
| Backend | Go (chi router, sqlx, gorilla/websocket) |
| Frontend | React + TypeScript + xterm.js |
| Datenbank | PostgreSQL |
| Auth | JWT (OAuth2/2FA geplant) |
| Deployment | Docker + docker-compose |
| Logging | Structured JSON (zap) |

## Quickstart

```bash
# Repo klonen
git clone https://github.com/questlmuc/ultimabbs.git
cd ultimabbs

# Starten (Docker erforderlich)
docker-compose up -d

# Frontend öffnen
open http://localhost:3000
```

## Projektstruktur

```
ultimabbs/
├── backend/
│   ├── cmd/ultimabbs/          # Hauptprogramm
│   ├── internal/
│   │   ├── auth/               # Authentifizierung (JWT)
│   │   ├── user/               # User-Management
│   │   ├── board/              # Message Boards
│   │   ├── message/            # Nachrichten-Logik
│   │   ├── files/              # File Areas & Transfers
│   │   ├── dupecheck/          # Dupe-Erkennung
│   │   ├── ratio/              # Upload/Download-Ratio
│   │   ├── stats/              # Statistiken & Last Callers
│   │   └── ws/                 # WebSocket-Handler
│   ├── pkg/
│   │   ├── db/                 # Datenbank-Layer
│   │   ├── api/                # HTTP-Router & Middleware
│   │   └── config/             # Konfiguration
│   └── migrations/             # SQL-Migrationen
├── frontend/
│   ├── src/
│   │   ├── components/         # React-Komponenten
│   │   ├── terminal/           # xterm.js Integration
│   │   └── themes/             # ANSI/Retro-Themes
│   └── public/
├── docker/
│   ├── backend.Dockerfile
│   ├── frontend.Dockerfile
│   └── postgres/
├── docker-compose.yml
├── README.md
├── PROJECT_NOTE.md
└── LICENSE
```

## Roadmap

- [x] **v0.0** — Projektstruktur & Dokumentation
- [ ] **v0.1** — MVP: Terminal-UI + Login + Message Board + Docker
- [ ] **v0.2** — File Areas + Upload/Download + Dupe-Checker + Ratio
- [ ] **v0.3** — Door Games Plugin-System + SysOp-Tools
- [ ] **v0.4** — Themes, Elite-Badges, ANSI-Art Engine
- [ ] **v1.0** — Production-ready Release

## Lizenz

MIT — siehe [LICENSE](LICENSE).

## Inspiration

Dieses Projekt ist eine Hommage an die goldene Ära der BBS-Kultur:
- ProBBS
- Remote Access
- SuperBBS
- Und all die SysOps, die ihre Telefonleitungen geopfert haben. 📞

---

*Built with 👾 by [questlmuc](https://github.com/questlmuc)*

