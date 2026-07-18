#!/usr/bin/env bash
# Start Go API for Playwright / manual CI (blocks until server exits)
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [ ! -f .env ]; then
  cp .env.example .env
fi

export PATH="${PATH}:$(go env GOPATH 2>/dev/null)/bin"
export REDIS_ADDR="${REDIS_ADDR:-}"

bash "$ROOT/scripts/ci-setup-db.sh"

cd "$ROOT/backend-go"
echo "Starting Go server on :8088..."
exec go run ./cmd/server
