#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
bin="$(mktemp -d)/api"

(cd "$root/server" && go build -o "$bin" ./cmd/api)

HTTP_PORT="${HTTP_PORT:-8080}"
GRPC_PORT="${GRPC_PORT:-9090}"
HTTP_PORT="$HTTP_PORT" GRPC_PORT="$GRPC_PORT" "$bin" &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT

url="http://127.0.0.1:${HTTP_PORT}/api/health"
for _ in $(seq 1 50); do
  if body="$(curl -fsS "$url" 2>/dev/null)" && [ "$body" = '{"status":"ok"}' ]; then
    echo "smoke: ok ($body)"
    exit 0
  fi
  sleep 0.2
done

echo "smoke: сервис не ответил на $url" >&2
exit 1
