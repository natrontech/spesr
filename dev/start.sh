#!/bin/sh
# Starts the mock, the backend and the frontend with hot reload, and stops all of them together
set -e
cd "$(dirname "$0")/.."
trap 'kill 0' EXIT

export PORT="${PORT:-8095}"
./dev/backend.sh &
BACKEND_URL="http://localhost:$PORT" pnpm --filter spesr-frontend dev
