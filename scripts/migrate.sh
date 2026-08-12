#!/usr/bin/env bash
# migrate.sh — apply or roll back database migrations.
# Usage: ./scripts/migrate.sh [up|down]
set -euo pipefail

DIRECTION="${1:-up}"
DATABASE_URL="${DATABASE_URL:-postgres://postgres:postgres@localhost:5432/privatemessenger?sslmode=disable}"

if ! command -v migrate &> /dev/null; then
  echo "ERROR: migrate CLI not found."
  echo "Install with:"
  echo "  go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest"
  exit 1
fi

echo "Running migrations ($DIRECTION)..."
migrate -path ./migrations -database "$DATABASE_URL" "$DIRECTION"
echo "Done."
