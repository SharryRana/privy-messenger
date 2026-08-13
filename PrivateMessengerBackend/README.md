# Private Messenger Backend

A secure, privacy-first messaging backend written in Go, designed for a Flutter mobile client with client-side end-to-end encryption, real-time WebSocket messaging, and Cloudflare R2 media storage.

- [AGENT.md](AGENT.md) — full implementation specification
- [docs/architecture.md](docs/architecture.md) — system design

## Stack

| Layer | Technology |
|---|---|
| Language | Go 1.23+ |
| HTTP | Gin |
| Database | PostgreSQL 16 (pgx/v5) |
| Cache / Realtime | Redis 7 |
| Object Storage | Cloudflare R2 / S3-compatible (AWS SDK v2) |
| WebSocket | gorilla/websocket |
| Auth | Argon2id passwords · HS256 JWT · refresh token rotation |
| Migrations | golang-migrate/v4 |
| Metrics | Prometheus |
| Container | Docker Compose |

## Features

- **Auth** — register, login, refresh, logout, logout-all with session revocation broadcast
- **Messaging** — send, edit, delete, sync missed messages; idempotent delivery
- **Conversations** — create direct, list, get, mute/archive (PATCH)
- **Real-time** — WebSocket hub with presence, typing indicators, read receipts
- **E2EE infrastructure** — device key bundles, signed prekeys, one-time prekey claiming/replenishment; message encryption/decryption is performed client-side
- **Media** — presigned R2 upload/download URLs, attachment confirmation
- **Push** — FCM and APNS token registration/revocation
- **Security** — rate limiting, security headers, audit log, user blocking

## Prerequisites

- Go 1.25+
- Docker + Docker Compose
- `migrate` CLI:
  ```bash
  go install -tags 'postgres' \
    github.com/golang-migrate/migrate/v4/cmd/migrate@latest
  ```

## Quick Start

```bash
# 1. Copy and fill in secrets
cp .env.example .env

# 2. Install Go dependencies
go mod tidy

# 3. Start PostgreSQL + Redis + MinIO
make docker-up

# 4. Apply all 4 database migrations
make migrate-up

# 5. Start the API server
make run
```

The API listens on `http://localhost:8080` by default.

## API Overview

```
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
POST   /api/v1/auth/logout
POST   /api/v1/auth/logout-all

GET    /api/v1/me
PATCH  /api/v1/me
GET    /api/v1/users/:id

GET    /api/v1/conversations
POST   /api/v1/conversations
GET    /api/v1/conversations/:id
PATCH  /api/v1/conversations/:id          # mute / archive

GET    /api/v1/conversations/:id/messages
POST   /api/v1/conversations/:id/messages
PUT    /api/v1/conversations/:id/messages/:msg_id
DELETE /api/v1/conversations/:id/messages/:msg_id

PUT    /api/v1/crypto/devices/:device_id/bundle
GET    /api/v1/crypto/devices/:device_id/bundle
GET    /api/v1/crypto/users/:user_id/devices
POST   /api/v1/crypto/devices/:device_id/prekeys/replenish

POST   /api/v1/media/upload
POST   /api/v1/media/upload/:id/confirm
GET    /api/v1/media/attachments/:id/download

POST   /api/v1/notifications/token
DELETE /api/v1/notifications/token

POST   /api/v1/users/:id/block
DELETE /api/v1/users/:id/block

GET    /api/v1/sessions
DELETE /api/v1/sessions/:id
GET    /api/v1/devices
DELETE /api/v1/devices/:id

GET    /ws
GET    /health/live
GET    /health/ready
GET    /metrics
```

## Health Endpoints

```
GET /health/live   200 — process is running
GET /health/ready  200 — postgres + redis reachable; 503 otherwise
```

## Running Tests

```bash
make test        # all tests
make test-race   # with race detector (recommended for WebSocket code)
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

See [`.env.example`](.env.example) for the full list. Key variables:

| Variable | Description |
|---|---|
| `DATABASE_URL` | PostgreSQL connection string |
| `REDIS_ADDR` | Redis address (default `localhost:6379`) |
| `ACCESS_TOKEN_SECRET` | HS256 signing secret (required) |
| `ACCESS_TOKEN_TTL` | JWT lifetime (default `15m`) |
| `REFRESH_TOKEN_TTL` | Refresh token lifetime (default `720h`) |
| `S3_ENDPOINT` | R2 / MinIO endpoint URL |
| `S3_BUCKET` | Bucket name for media attachments |
| `S3_ACCESS_KEY` / `S3_SECRET_KEY` | Storage credentials |
| `FCM_CREDENTIALS_FILE` | Path to Firebase service account JSON |
| `REGISTRATION_MODE` | `open` \| `invite_only` \| `closed` |

## Project Structure

```
cmd/
  api/        — HTTP + WebSocket server entrypoint
  worker/     — background job worker
internal/
  app/        — wiring & graceful shutdown
  auth/       — register, login, JWT, refresh tokens
  blocking/   — user block/unblock
  conversations/ — direct conversations
  crypto/     — E2EE key bundles & prekeys
  devices/    — device registry
  media/      — S3/R2 presigned URL flow
  messages/   — send, edit, delete, sync
  notifications/ — FCM/APNS token management
  presence/   — online/offline & last_active_at
  sessions/   — session listing & revocation
  typing/     — ephemeral typing indicators
  users/      — user profile
  websocket/  — hub, connections, event dispatch
migrations/   — 4 sequential SQL migrations
tests/
  integration/ — 20+ end-to-end tests
```
