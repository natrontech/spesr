#!/bin/sh
# Starts the mock and a backend that uses it, and stops both together
set -e
cd "$(dirname "$0")/.."
trap 'kill 0' EXIT

export MOCK_PORT="${MOCK_PORT:-9100}" PORT="${PORT:-8095}"
mock="http://localhost:$MOCK_PORT"

# Values from the environment win, so a real tenant or AI provider can take the mock's place
export ENTRA_TENANT_ID="${ENTRA_TENANT_ID:-11111111-1111-4111-8111-111111111111}"
export ENTRA_CLIENT_ID="${ENTRA_CLIENT_ID:-spesr-dev}"
export ENTRA_AUTHORITY="${ENTRA_AUTHORITY-$mock/entra}"
export GRAPH_URL="${GRAPH_URL-$mock}"
export AI_PROVIDER="${AI_PROVIDER-anthropic}"
export AI_BASE_URL="${AI_BASE_URL-$mock/anthropic}"
export AI_API_KEY="${AI_API_KEY:-mock}"
export RATES_URL="${RATES_URL:-$mock/rates}"

node dev/mock.ts &
cd backend && go run ./cmd/spesr
