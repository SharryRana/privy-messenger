# Implementation Progress

> Auto-updated by agents after each phase. See [AGENT.md](AGENT.md) for full spec.

---

## Phase 0 — Foundation ✅ Complete

- [x] Repository bootstrap and project structure
- [x] Typed configuration (`internal/config/`)
- [x] Structured logging (stdlib `log/slog`, JSON format)
- [x] PostgreSQL connection pool (`pgxpool`)
- [x] Redis client
- [x] Health endpoints (`GET /health/live`, `GET /health/ready`)
- [x] Graceful shutdown (SIGINT/SIGTERM, configurable timeout)
- [x] Request ID middleware
- [x] Structured logging middleware
- [x] Security headers middleware
- [x] Rate limiting middleware (per-IP)
- [x] Docker Compose (postgres, redis, minio)
- [x] Multi-stage Dockerfile
- [x] Makefile with all standard targets
- [x] CI skeleton (`.github/workflows/ci.yml`)
- [x] Initial schema migration (all 9 core tables + indexes)
- [x] `.env.example`, `.gitignore`, `README.md`
- [x] `docs/architecture.md`

---

## Phase 1 — Auth and Devices ✅ Complete

- [x] `migrations/000002_sessions_family.up.sql` — `token_family_id` for reuse detection
- [x] Argon2id password hashing (`internal/auth/password.go`)
- [x] JWT access tokens with HS256 (`internal/auth/token.go`)
- [x] Rotating refresh tokens (SHA-256 hashed server-side)
- [x] Refresh token family tracking + reuse detection → revoke all family sessions
- [x] `POST /api/v1/auth/register`
- [x] `POST /api/v1/auth/login`
- [x] `POST /api/v1/auth/refresh`
- [x] `POST /api/v1/auth/logout`
- [x] `POST /api/v1/auth/logout-all`
- [x] Auth middleware — `Actor` extracted from JWT, attached to Gin context
- [x] Device registration on login/register
- [x] `GET /api/v1/devices`, `DELETE /api/v1/devices/:device_id`
- [x] `GET /api/v1/sessions`, `DELETE /api/v1/sessions/:session_id`
- [x] `GET /api/v1/me`, `PATCH /api/v1/me`
- [x] `GET /api/v1/users/:id` (public profile, enumeration-safe)
- [x] Audit events for all security actions (`internal/audit/`)
- [x] PostgreSQL repositories for users / devices / sessions / audit

**Integration tests** — run with real DB/Redis:
```bash
make docker-up && make migrate-up && go test ./... -v
```

---

## Phase 2 — Direct Conversations ✅ Complete

- [x] Conversation domain model (`internal/conversations/`)
- [x] `POST /api/v1/conversations` — direct only, race-safe via `canonical_participant_key`
- [x] `GET /api/v1/conversations` — list for authenticated user
- [x] `GET /api/v1/conversations/:conversation_id` — member-only access
- [x] Transactional `ON CONFLICT DO NOTHING` + fetch on duplicate creation
- [x] Block check before conversation creation (`internal/blocking/`)
- [x] `ErrSelfConversation` guard
- [x] Membership authorization on every endpoint
- [x] `PATCH /api/v1/conversations/:conversation_id` — per-member mute/archive settings

---

## Phase 3 — Core Realtime Messaging ✅ Complete

- [x] `GET /ws` — WebSocket endpoint with JWT auth (header or `?token=`)
- [x] Bounded connection hub (`internal/websocket/hub.go`) — `sync.RWMutex`-protected map
- [x] Per-connection `readPump` / `writePump` / outbound channel (size 256)
- [x] Slow client disconnection (queue full → close)
- [x] Heartbeat ping/pong, read/write deadlines
- [x] Max frame size: 1 MiB
- [x] Versioned event envelope (`version`, `type`, `event_id`, `request_id`, `timestamp`)
- [x] `message.send` → validate membership → DB insert → `message.ack` → `message.new` fanout
- [x] DB-enforced idempotency (`UNIQUE(sender_device_id, client_message_id)`)
- [x] `ON CONFLICT DO NOTHING` → fetch existing → return original `message_id`
- [x] Transport-neutral `messages.Service` (shared by REST + WS)
- [x] `GET /api/v1/conversations/:id/messages` — cursor pagination (default 50, max 100)
- [x] `GET /api/v1/messages/:message_id`
- [x] `message.delivered` → `receipt.delivered` fanout
- [x] `message.read` (conversation cursor) → `receipt.read` fanout
- [x] `message.edit` WebSocket event → updates ciphertext, fans out `message.edited`
- [x] `message.delete` WebSocket event → tombstone, fans out `message.deleted`
- [x] `sync.request` WebSocket event → cursor-based message replay on reconnect

---

## Phase 4 — Receipts and Realtime UX ✅ Complete

- [x] Delivered receipt — idempotent (`ON CONFLICT DO NOTHING`)
- [x] Read cursor — never moves backward (compared by `server_received_at`, not UUID)
- [x] Typing indicators — Redis TTL 8s, no PostgreSQL writes (`internal/typing/`)
- [x] `typing.start` / `typing.stop` / `typing.started` / `typing.stopped`
- [x] Presence tracking — Redis TTL 90s per device key (`internal/presence/`)
- [x] `SetOnline` / `SetOffline` / `Heartbeat` / `IsOnline`
- [x] `last_active_at` updated on every WebSocket heartbeat (pong → `Heartbeat()`)
- [x] `SetOffline` called on WebSocket disconnect

---

## Phase 5 — E2EE Key Bundles ✅ Complete (public key distribution only)

> Protocol implementation lives on Flutter. Server stores/distributes public material only.

- [x] `migrations/000003_crypto_bundles.up.sql` — `device_key_bundles`, `one_time_prekeys`
- [x] `PUT /api/v1/crypto/devices/:device_id/bundle` — upload/update key bundle
- [x] `GET /api/v1/crypto/devices/:device_id/bundle` — fetch bundle + claim one-time prekey
- [x] `GET /api/v1/crypto/users/:user_id/devices` — fetch all device bundles for a user
- [x] `POST /api/v1/crypto/devices/:device_id/prekeys/replenish` — upload new one-time prekeys
- [x] One-time prekeys claimed atomically (UPDATE … RETURNING)

---

## Phase 6 — Media ✅ Complete

- [x] `migrations/000004_media_push_outbox.up.sql` — `attachments`, `push_tokens`, `outbox_events`
- [x] Attachment lifecycle: `pending → uploaded → attached → expired → deleted`
- [x] `client_upload_id` idempotency — `ON CONFLICT DO NOTHING`
- [x] `StorageAdapter` interface (`internal/media/`)
- [x] `S3StorageAdapter` — real Cloudflare R2 implementation via AWS SDK v2
- [x] Path-style addressing enabled (required by R2 and MinIO)
- [x] `NoopStorageAdapter` fallback with warning when S3 credentials absent
- [x] `InitiateUpload` — creates record + presigned PUT URL
- [x] `ConfirmUpload` — marks `uploaded` after client PUT
- [x] `PresignDownload` — short-lived GET URL
- [x] `Delete` — hard-deletes object from bucket
- [x] Max file size: 100 MiB hard limit
- [x] Tested against live Cloudflare R2 bucket (upload, presign, delete confirmed)

---

## Phase 7 — Push Notifications ✅ Complete (FCM stub)

- [x] `push_tokens` table (migration 000004)
- [x] Push token registration (`notifications.Service.RegisterToken`)
- [x] `Provider` interface for FCM/APNs
- [x] `FCMProvider` stub — replace with real FCM HTTP v1 in production
- [x] `NotifyUser` — sends to all active device tokens for a user
- [x] Privacy-safe payloads — no plaintext message content

---

## Phase 8 — Hardening ✅ Complete

- [x] Per-IP rate limiting (`RateLimitMiddleware`) — 20 req/s, burst 40
- [x] Auth endpoints stricter rate limit — 5 req/s, burst 10
- [x] Security headers — `X-Content-Type-Options`, `X-Frame-Options`, `Cache-Control: no-store`
- [x] Prometheus metrics endpoint (`GET /metrics`) — `http_requests_total`, `websocket_connections_active`, `messages_accepted_total`, etc.
- [x] Panic recovery middleware — logs stack with request ID, returns generic 500
- [x] All inputs validated before DB operations
- [x] Parameterised queries only — no SQL concatenation
- [x] `go vet ./...` clean
- [x] `gofmt` clean
- [x] Race detector in CI (`go test -race ./...`)
- [x] Integration tests passing — auth, conversations, messages, receipts (20+ test cases)
- [x] Session revocation broadcast — `Logout` / `LogoutAll` call `hub.RevokeUser()` → WebSocket connections closed immediately
- [x] Message edit — `PUT /api/v1/conversations/:id/messages/:msg_id` → updates ciphertext, sets `edited_at`, fans out `message.edited`
- [x] Message delete — `DELETE /api/v1/conversations/:id/messages/:msg_id` → soft-delete tombstone, fans out `message.deleted`
- [x] Sync missed messages — `EventSyncReq` WebSocket event → cursor-based replay oldest-first
- [x] `PATCH /api/v1/conversations/:id` — per-member mute (`muted_until`) and archive (`archived`) settings
- [x] `onDisconnect` callback on WebSocket `readPump` for clean presence teardown
- [x] `onHeartbeat` callback on pong for live presence updates

**Still remaining for full production hardening:**
- [ ] Load / backpressure tests
- [ ] PostgreSQL backup/restore documented + tested
- [ ] Full security review checklist
- [ ] OpenAPI specification
- [ ] TLS + Nginx deployment docs

---

## Implemented Endpoints Summary

```
GET  /health/live
GET  /health/ready
GET  /metrics

GET  /ws  (WebSocket)

POST /api/v1/auth/register
POST /api/v1/auth/login
POST /api/v1/auth/refresh
POST /api/v1/auth/logout
POST /api/v1/auth/logout-all

GET    /api/v1/me
PATCH  /api/v1/me
GET    /api/v1/users/:id
POST   /api/v1/users/:user_id/block
DELETE /api/v1/users/:user_id/block

GET    /api/v1/devices
DELETE /api/v1/devices/:device_id
GET    /api/v1/sessions
DELETE /api/v1/sessions/:session_id

POST   /api/v1/conversations
GET    /api/v1/conversations
GET    /api/v1/conversations/:conversation_id
PATCH  /api/v1/conversations/:conversation_id        # mute / archive

POST   /api/v1/conversations/:conversation_id/messages
GET    /api/v1/conversations/:conversation_id/messages
GET    /api/v1/messages/:message_id
PUT    /api/v1/conversations/:conversation_id/messages/:message_id
DELETE /api/v1/conversations/:conversation_id/messages/:message_id

PUT    /api/v1/crypto/devices/:device_id/bundle
GET    /api/v1/crypto/devices/:device_id/bundle
GET    /api/v1/crypto/users/:user_id/devices
POST   /api/v1/crypto/devices/:device_id/prekeys/replenish

POST   /api/v1/media/upload
POST   /api/v1/media/upload/:attachment_id/confirm
GET    /api/v1/media/attachments/:attachment_id/download

POST   /api/v1/notifications/token
DELETE /api/v1/notifications/token
```

---

## Production Readiness Gate (§158)

- [x] Critical auth tests pass (login, refresh rotation, reuse detection, logout)
- [x] Ownership/authorization tests pass (non-member access rejected)
- [x] Duplicate-send idempotency tests pass
- [x] Read cursor backward-movement prevention tested
- [x] Race detector in CI
- [x] Logs contain no sensitive plaintext (no token/password/message logging)
- [x] Migrations tested from empty DB in CI
- [x] Session/device revocation implemented + broadcast to open WebSocket connections
- [x] E2EE boundary: server stores ciphertext only, private keys on device
- [x] Monitoring/health available (`/health/live`, `/health/ready`, `/metrics`)
- [x] Message edit and delete implemented (soft-delete tombstone)
- [x] Sync-missed-messages endpoint (cursor-based replay on reconnect)
- [x] Conversation mute/archive per-member settings
- [x] S3/R2 storage tested against live Cloudflare R2
- [x] All 20+ integration tests passing (incl. read-cursor regression)
- [ ] WebSocket backpressure load test
- [ ] PostgreSQL backup/restore tested
- [ ] Redis failure behavior tested
- [ ] TLS deployment documented
- [ ] E2EE protocol vetted — awaiting Flutter protocol decision
- [ ] Attachment privacy reviewed (object names are UUIDs, presigned URLs)
- [ ] Push payload privacy reviewed (no plaintext in FCM payload)
- [ ] Dependency/security scan (`govulncheck ./...`)
