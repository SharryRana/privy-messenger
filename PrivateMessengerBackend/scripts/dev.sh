#!/usr/bin/env bash
# dev.sh — start dependencies and run the API server locally.
set -euo pipefail

if [ -f .env ]; then
  # shellcheck disable=SC2046
  export $(grep -v '^#' .env | xargs)
fi

echo "▶  Starting Docker services (postgres, redis)..."
docker compose up -d postgres redis

echo "⏳  Waiting for PostgreSQL to be ready..."
until docker compose exec -T postgres pg_isready -U postgres > /dev/null 2>&1; do
  printf '.'
  sleep 1
done
echo " ready."

echo "⏫  Running migrations..."
make migrate-up

echo "🚀  Starting API server..."
go run ./cmd/api
