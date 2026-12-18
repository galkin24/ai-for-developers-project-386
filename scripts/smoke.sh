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

base="http://127.0.0.1:${HTTP_PORT}/api"

ready=""
for _ in $(seq 1 50); do
  if body="$(curl -fsS "$base/health" 2>/dev/null)" && [ "$body" = '{"status":"ok"}' ]; then
    ready=1
    echo "smoke: health ok ($body)"
    break
  fi
  sleep 0.2
done
if [ -z "$ready" ]; then
  echo "smoke: сервис не ответил на $base/health" >&2
  exit 1
fi

if ! body="$(curl -fsS "$base/meeting-types")"; then
  echo "smoke: $base/meeting-types ответил ошибкой" >&2
  exit 1
fi
case "$body" in
  *'"meetingTypes":[{'*) echo "smoke: meeting-types ok" ;;
  *)
    echo "smoke: каталог типов встреч пуст или в неожиданном формате: $body" >&2
    exit 1
    ;;
esac
