#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ "${APP_ENV:-production}" = "production" ]; then
  case "${ADMIN_PASSWORD:-}" in
    ""|changeme|CHANGEME)
      echo "Set ADMIN_PASSWORD to a unique secret before starting with APP_ENV=production." >&2
      exit 1
      ;;
  esac
fi
if [ -n "${PORT:-}" ]; then
  export SERVER_PORT="$PORT"
fi
export SERVER_HOST="${SERVER_HOST:-0.0.0.0}"
./app migrate --force
./app db:seed --force
exec ./app
