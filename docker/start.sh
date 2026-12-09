#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ -n "${PORT:-}" ]; then
  export SERVER_PORT="$PORT"
fi
export SERVER_HOST="${SERVER_HOST:-0.0.0.0}"
./app migrate --force
./app db:seed --force
exec ./app
