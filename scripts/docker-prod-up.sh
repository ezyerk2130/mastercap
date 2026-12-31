#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ ! -f .env ]]; then
  cp .env.example .env
  echo "Created .env from .env.example"
fi

if grep -q 'NEXT_PUBLIC_API_URL=http://localhost:8080' .env 2>/dev/null; then
  echo "Tip: for production compose behind nginx on port 80, set NEXT_PUBLIC_API_URL=http://localhost in .env"
fi

exec docker compose up --build "$@"