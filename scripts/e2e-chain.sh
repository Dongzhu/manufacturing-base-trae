#!/usr/bin/env bash
# API 全链路 E2E — Linux/macOS/CI 使用。Windows 本地请用 e2e-chain.ps1
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8088/api/v1}"
USERNAME="${USERNAME:-admin}"
PASSWORD="${PASSWORD:-admin123}"
FULL="${FULL:-0}"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
exec python3 "$ROOT/scripts/e2e_chain.py" \
  --base-url "$BASE_URL" \
  --username "$USERNAME" \
  --password "$PASSWORD" \
  $( [ "$FULL" = "1" ] || [ "${1:-}" = "-Full" ] || [ "${1:-}" = "--full" ] && echo --full )
