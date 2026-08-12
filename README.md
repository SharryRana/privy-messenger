# Private Messenger Backend

A secure, privacy-first messaging backend written in Go. Designed for personal
use with a Flutter mobile client. Architecture is clean enough to grow into a
larger product without a rewrite.

- [AGENT.md](AGENT.md) — full implementation specification
- [PROGRESS.md](PROGRESS.md) — current phase completion status
- [docs/architecture.md](docs/architecture.md) — system design

## Stack

| Layer | Technology |
|---|---|
| HTTP | Go + Gin |
| Database | PostgreSQL 16 (pgx/v5) |
| Cache / Realtime | Redis 7 |
| Object storage | S3 / MinIO (Phase 6) |

## Prerequisites

- Go 1.23+
- Docker + Docker Compose
- `migrate` CLI:
  ```bash
  go install -tags 'postgres' \
    github.com/golang-migrate/migrate/v4/cmd/migrate@latest
  ```

## Quick Start

```bash
# 1. Copy and edit environment
cp .env.example .env

# 2. Install Go dependencies
go mod tidy

# 3. Start PostgreSQL + Redis + MinIO
make docker-up

# 4. Apply database migrations
make migrate-up

# 5. Start the API server
make run
```

The API listens on `http://localhost:8080` by default.

## Health Endpoints

```
GET /health/live   200 — process is running
GET /health/ready  200 — postgres + redis reachable; 503 otherwise
```

## Running Tests

```bash
make test        # all tests
make test-race   # with race detector (recommended for WS code)
```

## Makefile Reference

| Target | Description |
|---|---|
| `make run` | Start API server |
| `make build` | Compile binaries to `bin/` |
| `make test` | Run all tests |
| `make test-race` | Run with race detector |
| `make fmt` | Format all Go files |
| `make vet` | Run `go vet` |
| `make lint` | Run `golangci-lint` |
| `make migrate-up` | Apply pending migrations |
| `make migrate-down` | Roll back last migration |
| `make migrate-create name=X` | Create a new migration pair |
| `make docker-up` | Start Docker services |
| `make docker-down` | Stop Docker services |

## Environment Variables

See [`.env.example`](.env.example) for the full list with descriptions.

## Documentation

| Doc | Status |
|---|---|
| [docs/architecture.md](docs/architecture.md) | ✅ Phase 0 |
| [docs/api.md](docs/api.md) | 🔲 Phase 1+ |
| [docs/websocket.md](docs/websocket.md) | 🔲 Phase 3+ |
| [docs/security.md](docs/security.md) | ✅ Ongoing |
| [docs/encryption.md](docs/encryption.md) | 🔲 Phase 5 |
