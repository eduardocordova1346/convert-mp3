#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_EXAMPLE_FILE="$ROOT_DIR/.env.example"
ENV_FILE="$ROOT_DIR/.env"

log() {
  printf '[setup] %s\n' "$1"
}

require_command() {
  if ! command -v "$1" >/dev/null 2>&1; then
    printf 'Erro: comando "%s" nao encontrado.\n' "$1" >&2
    exit 1
  fi
}

sync_env_file() {
  if [[ ! -f "$ENV_EXAMPLE_FILE" ]]; then
    printf 'Erro: arquivo %s nao encontrado.\n' "$ENV_EXAMPLE_FILE" >&2
    exit 1
  fi

  if [[ ! -f "$ENV_FILE" ]]; then
    cp "$ENV_EXAMPLE_FILE" "$ENV_FILE"
    log "Arquivo .env criado a partir de .env.example"
    return
  fi

  while IFS= read -r line || [[ -n "$line" ]]; do
    [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue
    [[ "$line" != *"="* ]] && continue

    key="${line%%=*}"
    if ! grep -qE "^${key}=" "$ENV_FILE"; then
      printf '\n%s\n' "$line" >>"$ENV_FILE"
      log "Variavel $key adicionada ao .env"
    fi
  done <"$ENV_EXAMPLE_FILE"
}

load_env_file() {
  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a
}

start_with_docker() {
  if docker compose version >/dev/null 2>&1; then
    log "Subindo containers com docker compose"
    docker compose up --build -d
    return
  fi

  if command -v docker-compose >/dev/null 2>&1; then
    log "Subindo containers com docker-compose"
    docker-compose up --build -d
    return
  fi

  printf 'Erro: docker compose nao esta disponivel neste ambiente.\n' >&2
  exit 1
}

require_command docker
sync_env_file
load_env_file

cd "$ROOT_DIR"
start_with_docker

log "Projeto iniciado."
log "Frontend: http://localhost:5173"
log "API: http://localhost:8050"
log "Para acompanhar logs: docker compose logs -f"
