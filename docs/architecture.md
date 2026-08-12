# Architecture

## Overview

Modular monolith following a strict layered architecture. Module boundaries are
designed to allow extraction into separate services later without a rewrite.

```
Transport layer      (HTTP handlers, WebSocket handlers, middleware)
        ↓
Application layer    (services — orchestrate domain + infrastructure)
        ↓
Domain layer         (entities, value objects, domain errors)
        ↓
Repository layer     (PostgreSQL via pgx, Redis)
```

**Rules:**
- Handlers are thin; no business logic.
- SQL belongs in repository packages only.
- Redis operations belong in repository/infrastructure packages.
- Transport DTOs must not leak into domain types.

---

## Binaries

| Binary | Path | Description |
|---|---|---|
| `api` | `cmd/api` | HTTP + WebSocket server |
| `worker` | `cmd/worker` | Background job processor (Phase 7) |

---

## Internal Packages

| Package | Phase | Responsibility |
|---|---|---|
| `internal/config` | 0 | Typed, validated env-based configuration |
| `internal/app` | 0 | Server wiring, router, graceful shutdown |
| `internal/health` | 0 | `/health/live` and `/health/ready` probes |
| `internal/auth` | 1 | Registration, login, token issuance, middleware |
| `internal/users` | 1 | User profiles, `GET /me`, `PATCH /me` |
| `internal/devices` | 1 | Device registry, revocation |
| `internal/sessions` | 1 | Refresh token rotation, revocation |
| `internal/audit` | 1 | Security audit event persistence |
| `internal/conversations` | 2 | Direct conversations, membership |
| `internal/blocking` | 2 | Block enforcement |
| `internal/messages` | 3 | Durable idempotent message persistence + service |
| `internal/websocket` | 3 | Connection hub, read/write pumps |
| `internal/receipts` | 4 | Delivered/read receipts, read cursors |
| `internal/presence` | 4 | Online/offline/last_seen (Redis-backed) |
| `internal/typing` | 4 | Ephemeral typing indicators (Redis TTL) |
| `internal/crypto` | 5 | E2EE public key bundle distribution |
| `internal/media` | 6 | Attachment upload lifecycle, object storage |
| `internal/notifications` | 7 | Push token management, FCM/APNs adapters |

---

## Infrastructure

| Service | Role | Failure behaviour |
|---|---|---|
| **PostgreSQL** | Primary durable state store | API returns error; client retries with same `client_message_id` |
| **Redis** | Ephemeral: presence, typing TTL, rate limiting, pub/sub fanout | Realtime degrades; history recoverable from PostgreSQL |
| **S3/MinIO** | Encrypted media object storage (Phase 6) | Upload fails; client retries with same `client_upload_id` |

**Durability order:** PostgreSQL > Redis > WebSocket delivery > Push notification

---

## Boot Sequence

```
load config
    ↓
init logger
    ↓
connect PostgreSQL + ping
    ↓
connect Redis + ping
    ↓
init repositories        (Phase 1+)
    ↓
init services            (Phase 1+)
    ↓
init WebSocket hub       (Phase 3+)
    ↓
build Gin router
    ↓
start HTTP server
    ↓
await SIGINT / SIGTERM
    ↓
graceful shutdown
```

---

## Key Design Decisions

### Idempotency
Every `message.send` must include `client_message_id`. The database enforces
uniqueness on `(sender_device_id, client_message_id)`. Duplicate sends are
safe: the existing record is returned with the same `message_id`.

### E2EE Boundary
The server stores and routes opaque ciphertext. It never needs plaintext message
content. Private keys remain on user devices.

### WebSocket Connection Model
Each connection runs a `readPump` goroutine and a `writePump` goroutine with a
bounded outbound channel. A slow client that cannot drain its queue is
disconnected rather than allowing unbounded memory growth.

### Direct Conversation Uniqueness
A `canonical_participant_key` (sorted pair of user UUIDs, separated by `:`) with
a unique database constraint prevents duplicate direct conversations even under
concurrent creation by both participants simultaneously.
