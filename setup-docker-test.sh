#!/usr/bin/env bash
set -euo pipefail

# UltimaBBS - Docker Setup + Smoke Test
# - Checks required components
# - Installs Docker Desktop via Homebrew (Option A) if missing
# - Starts Docker Desktop if daemon isn't running
# - Runs docker compose up -d and basic health checks

ROOT_DIR="/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs"
LOGFILE="${ROOT_DIR}/setup-docker-test.log"

log() { echo "[$(date +"%Y-%m-%d %H:%M:%S")] $*" | tee -a "$LOGFILE"; }
die() { log "ERROR: $*"; exit 1; }

ensure_brew() {
  if ! command -v brew >/dev/null 2>&1; then
    die "Homebrew ist nicht installiert. Bitte installiere Homebrew von https://brew.sh und starte das Skript erneut."
  fi
}

ensure_docker_cli() {
  if command -v docker >/dev/null 2>&1; then
    return 0
  fi

  # Docker Desktop may be installed but CLI symlinks not present yet.
  if [[ -d "/Applications/Docker.app" ]]; then
    # Try Docker Desktop embedded CLI
    if [[ -x "/Applications/Docker.app/Contents/Resources/bin/docker" ]]; then
      export PATH="/Applications/Docker.app/Contents/Resources/bin:$PATH"
    fi
  fi

  if command -v docker >/dev/null 2>&1; then
    return 0
  fi

  log "Docker CLI nicht gefunden. Installiere Docker Desktop via Homebrew Cask…"
  ensure_brew
  brew install --cask docker || die "Docker Desktop Installation via brew fehlgeschlagen."

  # After install, try again (may still require first app launch)
  if [[ -x "/Applications/Docker.app/Contents/Resources/bin/docker" ]]; then
    export PATH="/Applications/Docker.app/Contents/Resources/bin:$PATH"
  fi

  command -v docker >/dev/null 2>&1 || log "Docker CLI ist noch nicht im PATH. Das ist oft normal, bis Docker Desktop einmal gestartet wurde."
}

ensure_docker_daemon() {
  # If docker command still missing, we can't proceed.
  command -v docker >/dev/null 2>&1 || die "Docker CLI ist nach Installation/Prüfung nicht verfügbar. Bitte Docker Desktop einmal starten (Docker.app) und erneut ausführen."

  if docker info >/dev/null 2>&1; then
    return 0
  fi

  log "Docker Daemon scheint nicht zu laufen. Versuche Docker Desktop zu starten…"
  if [[ -d "/Applications/Docker.app" ]]; then
    open -a Docker || true
  else
    log "Docker.app nicht gefunden. Bitte Docker Desktop starten/installieren."
  fi

  log "Warte auf Docker Daemon (bis zu 180s)…"
  local i
  for i in $(seq 1 90); do
    if docker info >/dev/null 2>&1; then
      log "Docker Daemon läuft."
      return 0
    fi
    sleep 2
  done

  die "Docker Daemon ist nach 180s nicht verfügbar. Bitte Docker Desktop öffnen, Setup/EULA bestätigen und dann erneut ausführen."
}

compose_cmd() {
  # Prefer compose v2
  if docker compose version >/dev/null 2>&1; then
    echo "docker compose"
    return 0
  fi
  if command -v docker-compose >/dev/null 2>&1; then
    echo "docker-compose"
    return 0
  fi
  # On Docker Desktop, v2 is standard; if not present something is wrong.
  echo ""
}

main() {
  mkdir -p "$ROOT_DIR" 2>/dev/null || true
  : > "$LOGFILE"

  [[ -d "$ROOT_DIR" ]] || die "Projektverzeichnis nicht gefunden: $ROOT_DIR"
  cd "$ROOT_DIR"

  log "UltimaBBS - Docker Setup Test"

  # Basic tools
  command -v curl >/dev/null 2>&1 || die "curl fehlt (sollte auf macOS vorhanden sein)."

  ensure_docker_cli
  ensure_docker_daemon

  log "Docker version:"; docker version 2>&1 | tee -a "$LOGFILE" >/dev/null || true

  local cc
  cc="$(compose_cmd)"
  [[ -n "$cc" ]] || die "Weder 'docker compose' noch 'docker-compose' verfügbar. Bitte Docker Desktop aktualisieren."
  log "Compose command: $cc"

  [[ -f "docker-compose.yml" ]] || die "docker-compose.yml nicht gefunden im Repo-Root ($ROOT_DIR). (Noch nicht angelegt?)"

  log "Starte Services…"
  $cc up -d 2>&1 | tee -a "$LOGFILE"

  log "Services (ps):"
  $cc ps 2>&1 | tee -a "$LOGFILE"

  log "Backend-Logs (tail 120):"
  $cc logs --tail 120 backend 2>&1 | tee -a "$LOGFILE" || log "Hinweis: Service 'backend' existiert evtl. noch nicht in docker-compose.yml"

  log "Health-Check Backend (http://localhost:8080/health):"
  if curl -fsS http://localhost:8080/health >/tmp/ultimabbs_health.txt 2>/tmp/ultimabbs_health.err; then
    log "Health OK: $(cat /tmp/ultimabbs_health.txt)"
  else
    log "Health UNAVAILABLE: $(cat /tmp/ultimabbs_health.err)"
    log "Tipp: 'docker compose logs backend' checken oder Port-Konflikte prüfen."
  fi

  log "Frontend URL (wenn vorhanden): http://localhost:3000"
  log "Fertig. Logfile: $LOGFILE"
}

main "$@"
