#!/usr/bin/env bash
set -euo pipefail
ROOT="${1:-/Users/thomasschuetz/.openclaw/workspace/projects/ultimabbs}"
cat > "$ROOT/docker-compose.yml" <<'YAML'
version: '3.8'
services:
  db:
    image: postgres:15
    environment:
      POSTGRES_USER: ultuser
      POSTGRES_PASSWORD: ultpass
      POSTGRES_DB: ultimabbs
    volumes:
      - db-data:/var/lib/postgresql/data
    ports:
      - '5432:5432'
  backend:
    build:
      context: ./backend
      dockerfile: ./backend/Dockerfile
    depends_on:
      - db
    environment:
      - DB_HOST=db
      - DB_USER=ultuser
      - DB_PASSWORD=ultpass
      - DB_NAME=ultimabbs
    ports:
      - '8080:8080'
  frontend:
    build:
      context: ./frontend
      dockerfile: ./frontend/Dockerfile
    ports:
      - '3000:3000'
volumes:
  db-data:
YAML
echo DONE_STEP2
