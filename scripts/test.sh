#!/usr/bin/env bash
# test.sh — run all tests against real PostgreSQL and Redis.
set -euo pipefail

export DATABASE_URL="${DATABASE_URL:-postgres://postgres:postgres@localhost:5432/privatemessenger?sslmode=disable}"
export REDIS_ADDR="${REDIS_ADDR:-localhost:6379}"
export APP_ENV="test"
export LOG_LEVEL="warn"
export REGISTRATION_MODE="closed"

echo "▶  Starting Docker services..."
docker compose up -d postgres redis

echo "⏳  Waiting for PostgreSQL..."
until docker compose exec -T postgres pg_isready -U postgres > /dev/null 2>&1; do
  printf '.'
  sleep 1
done
echo " ready."

echo "⏫  Running migrations..."
make migrate-up DATABASE_URL="$DATABASE_URL"

echo "🧪  Running tests (with race detector)..."
go test -race ./...
