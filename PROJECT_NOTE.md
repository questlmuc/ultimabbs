# UltimaBBS — Project Note

> Interne Projektdokumentation. Architektur, Entscheidungen, Roadmap.

---

## Vision

UltimaBBS bringt die BBS-Kultur der 90er/2000er ins Web — mit dem vollen Feature-Set klassischer Systeme (ProBBS, Remote Access, SuperBBS), modernisiert für 2025. Kein Museum-Stück, sondern ein lebendiges System: nutzbar, erweiterbar, deploybar.

Der "Warez/Elite"-Vibe ist bewusst Teil der Ästhetik: Upload/Download-Ratio, Dupe-Checker, Elite-Badges, NFO-Style Themes. Underground-Feeling, sauberer Code.

---

## Architektur

### Überblick

```
┌─────────────┐     WebSocket      ┌──────────────┐
│   Browser    │◄──────────────────►│   Go Backend │
│  (xterm.js)  │     REST API       │              │
│  React App   │◄──────────────────►│  chi router  │
└─────────────┘                     │  JWT auth    │
                                    │  WebSocket   │
                                    └──────┬───────┘
                                           │
                                    ┌──────▼───────┐
                                    │  PostgreSQL   │
                                    │              │
                                    └──────────────┘
```

### Backend (Go)

**Warum Go?**
- Hervorragende Concurrency (goroutines für Multi-Node/WebSocket)
- Einfaches Deployment (single binary)
- Schnelle Compile-Zeiten
- Gute Standard-Library für HTTP/WebSocket

**Packages:**
- `chi` — Lightweight HTTP Router mit Middleware-Support
- `sqlx` — SQL-Layer mit struct scanning
- `gorilla/websocket` — Battle-tested WebSocket-Implementierung
- `golang-migrate` — DB-Migrationen
- `zap` — Structured Logging
- `golang-jwt/jwt` — JWT-Token

### Frontend (React + TypeScript)

**Warum React + xterm.js?**
- xterm.js ist der de-facto Standard für Terminal-Emulation im Browser
- React ermöglicht saubere Komponentenstruktur
- TypeScript für Typsicherheit

**Kern-Komponenten:**
- `TerminalView` — xterm.js Wrapper, empfängt ANSI-Sequences vom Backend
- `LoginScreen` — Retro-Login (Username/Password ASCII-Art)
- `BoardList` — Message Area Übersicht
- `FileManager` — File Area mit Upload/Download
- `ChatPanel` — Split-Screen Chat via WebSocket
- `ThemeEngine` — Umschaltbare ANSI/Retro-Themes

### Datenbank (PostgreSQL)

**Warum PostgreSQL?**
- Robustes RDBMS für relationale Daten (Users, Boards, Messages, Files)
- JSON-Support für flexible Metadaten
- Bewährt für Multi-User-Szenarien

---

## Datenmodell

### users
| Feld | Typ | Beschreibung |
|------|-----|-------------|
| id | UUID | Primary Key |
| username | VARCHAR(32) | Einzigartig, Login-Name |
| password_hash | TEXT | bcrypt Hash |
| role | ENUM | user, co_sysop, sysop |
| access_level | INT | Numerisches Access-Level (0-255) |
| upload_bytes | BIGINT | Gesamte Upload-Menge |
| download_bytes | BIGINT | Gesamte Download-Menge |
| ratio | DECIMAL | Berechnetes Up/Down-Ratio |
| calls | INT | Anzahl Logins |
| last_call | TIMESTAMP | Letzter Login |
| created_at | TIMESTAMP | Registrierung |

### boards
| Feld | Typ | Beschreibung |
|------|-----|-------------|
| id | UUID | Primary Key |
| name | VARCHAR(64) | Board-Name |
| description | TEXT | Beschreibung |
| board_type | ENUM | local, echomail, netmail |
| access_level | INT | Mindest-Access-Level |
| created_at | TIMESTAMP | Erstellung |

### messages
| Feld | Typ | Beschreibung |
|------|-----|-------------|
| id | UUID | Primary Key |
| board_id | UUID | FK → boards |
| author_id | UUID | FK → users |
| recipient_id | UUID | FK → users (Netmail) |
| subject | VARCHAR(72) | Betreff |
| body | TEXT | Nachrichtentext |
| reply_to | UUID | FK → messages (Thread) |
| created_at | TIMESTAMP | Erstellung |

### files
| Feld | Typ | Beschreibung |
|------|-----|-------------|
| id | UUID | Primary Key |
| area_id | UUID | FK → file_areas |
| uploader_id | UUID | FK → users |
| filename | VARCHAR(255) | Dateiname |
| description | TEXT | FILE_ID.DIZ / Beschreibung |
| size_bytes | BIGINT | Dateigröße |
| sha256 | CHAR(64) | Hash für Dupe-Check |
| download_count | INT | Anzahl Downloads |
| is_dupe | BOOLEAN | Dupe-Flag |
| uploaded_at | TIMESTAMP | Upload-Zeitpunkt |

### file_areas
| Feld | Typ | Beschreibung |
|------|-----|-------------|
| id | UUID | Primary Key |
| name | VARCHAR(64) | Area-Name |
| description | TEXT | Beschreibung |
| access_level | INT | Mindest-Access-Level |
| created_at | TIMESTAMP | Erstellung |

### oneliners
| Feld | Typ | Beschreibung |
|------|-----|-------------|
| id | UUID | Primary Key |
| user_id | UUID | FK → users |
| text | VARCHAR(79) | One-Liner Text (max 79 Zeichen, klassisch) |
| created_at | TIMESTAMP | Erstellung |

---

## Warez/Elite Features — Design Notes

### Upload/Download-Ratio
- Jeder User hat ein berechnetes Ratio (upload_bytes / download_bytes)
- Konfigurierbar pro File Area: Mindest-Ratio für Download-Berechtigung
- SysOps können Ratio-Credits vergeben
- Leech-Protection: Downloads werden blockiert unter Mindest-Ratio
- Neue User bekommen initiales "Free Leech"-Kontingent (konfigurierbar)

### Dupe-Checker
- **Stufe 1:** SHA-256 Hash-Vergleich beim Upload (schnell)
- **Stufe 2:** Optional Byte-Compare bei Hash-Kollision (paranoid mode)
- **Stufe 3:** Filename-Fuzzy-Match (z.B. `file_v1.0.zip` vs `file_v1.0_fixed.zip`)
- Dupes werden geflaggt, nicht gelöscht (SysOp entscheidet)
- Dupe-Report für SysOps mit Statistiken

### Elite-Badges & Rang-System
- Badges basierend auf: Upload-Menge, Ratio, Messages, Calls, Dauer
- Rang-Titel (konfigurierbar): Newbie → User → Power User → Elite → SysOp
- ASCII-Art Badge neben Username im Board

### NFO/ANSI-Art
- ANSI-Art Viewer im Terminal
- FILE_ID.DIZ Parser für Datei-Beschreibungen
- Theme-Engine mit vordefinierten Retro-Paletten
- Custom ANSI-Screens pro Board/Area

---

## MVP-Roadmap (Detail)

### v0.0 — Foundation ✅
- [x] GitHub-Repo erstellt
- [x] README.md
- [x] PROJECT_NOTE.md
- [ ] Projektstruktur anlegen
- [ ] LICENSE (MIT)

### v0.1 — Minimal Viable BBS
- [ ] Go Backend Grundgerüst (main.go, chi router, health endpoint)
- [ ] PostgreSQL Schema + Migrationen (users, boards, messages)
- [ ] JWT Auth (Register, Login, Token Refresh)
- [ ] WebSocket Endpoint (Connection, Ping/Pong)
- [ ] React Frontend Grundgerüst
- [ ] xterm.js Terminal-Komponente
- [ ] Login-Screen (ANSI-Art)
- [ ] Message Board: List, Read, Write
- [ ] Docker-Compose (Backend + Frontend + PostgreSQL)

### v0.2 — File System & Elite
- [ ] File Areas CRUD
- [ ] File Upload/Download mit Streaming
- [ ] SHA-256 Dupe-Checker
- [ ] Upload/Download-Ratio Tracking
- [ ] Ratio-Enforcement (min ratio für Downloads)
- [ ] FILE_ID.DIZ Parser
- [ ] Transfer-Statistiken

### v0.3 — Community Features
- [ ] Oneliners
- [ ] Last Callers
- [ ] Voting Booths
- [ ] Bulletins (SysOp-managed)
- [ ] User-Profile Seiten
- [ ] Split-Screen Chat

### v0.4 — SysOp & Theming
- [ ] SysOp Panel (Web-UI)
- [ ] User Editor (Rollen, Access-Level, Ratio-Credits)
- [ ] Board/Area Editor
- [ ] Log Viewer
- [ ] ANSI Theme-Engine
- [ ] Vordefinierte Themes (Classic Blue, Elite Green, NFO Purple)
- [ ] Custom ANSI-Screen Upload

### v0.5 — Door Games
- [ ] Plugin-API für Door Games
- [ ] Sandbox-Umgebung pro Game
- [ ] Beispiel-Games: Trivia, Number Guess
- [ ] Game-Highscores

### v1.0 — Production Release
- [ ] Security Audit
- [ ] OAuth2 / 2FA
- [ ] Rate Limiting
- [ ] Dokumentation komplett
- [ ] Performance-Optimierung
- [ ] Optional: SSH-Zugang (ssh2 library)
- [ ] Optional: Federation (ActivityPub Experiment)

---

## Entscheidungslog

| Datum | Entscheidung | Begründung |
|-------|-------------|------------|
| 2026-02-16 | Name: UltimaBBS | Vom Auftraggeber festgelegt |
| 2026-02-16 | Backend: Go | Performance, Concurrency, simple Deployments |
| 2026-02-16 | Frontend: React + xterm.js | Standard für Terminal-im-Browser |
| 2026-02-16 | DB: PostgreSQL | Robust, relational, JSON-Support |
| 2026-02-16 | Warez/Elite-Flavor | Ästhetik-Entscheidung: Ratio, Dupes, Badges |
| 2026-02-16 | Public Repo | Open Source (MIT) |

---

## Referenzen & Inspiration

- [ProBBS](https://en.wikipedia.org/wiki/ProBBS) — Klassisches deutsches BBS
- [Remote Access](https://en.wikipedia.org/wiki/RemoteAccess) — Weit verbreitetes BBS-System
- [SuperBBS](https://en.wikipedia.org/wiki/SuperBBS) — Feature-reiches BBS
- [xterm.js](https://xtermjs.org/) — Terminal-Emulator für den Browser
- [chi](https://github.com/go-chi/chi) — Lightweight Go Router
- [The BBS Documentary](http://www.bbsdocumentary.com/) — Jason Scott's Doku über BBS-Kultur

---

*Erstellt: 2026-02-16 | Autor: Questl2000 👾 | Projekt: UltimaBBS*
