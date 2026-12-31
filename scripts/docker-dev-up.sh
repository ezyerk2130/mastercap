#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ ! -f .env ]]; then
  cp .env.example .env
  echo "Created .env from .env.example — review secrets before production."
fi

exec docker compose -f docker-compose.dev.yml up --build "$@"