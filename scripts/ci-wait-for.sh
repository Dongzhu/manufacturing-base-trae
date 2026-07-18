#!/usr/bin/env bash
# Wait until URL returns HTTP 2xx
set -euo pipefail
URL="${1:?URL required}"
MAX="${2:-60}"
for ((i = 1; i <= MAX; i++)); do
  if curl -sf "$URL" >/dev/null 2>&1; then
    echo "ready: $URL"
    exit 0
  fi
  sleep 2
done
echo "timeout waiting for $URL" >&2
exit 1
