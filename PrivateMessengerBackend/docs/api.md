# API Documentation

> **Status:** Phase 0 — only health endpoints are implemented.
> This document will be expanded in each subsequent phase.

Base path: `/api/v1`

## Response envelope

```json
{
  "data": {},
  "meta": {}
}
```

## Error envelope

```json
{
  "error": {
    "code": "conversation_not_found",
    "message": "Conversation not found.",
    "request_id": "uuid"
  }
}
```

---

## Health

### `GET /health/live`

Liveness probe. Returns `200` if the process is running.

**Response**
```json
{ "status": "ok" }
```

---

### `GET /health/ready`

Readiness probe. Returns `200` when PostgreSQL and Redis are reachable; `503`
otherwise.

**Response (ready)**
```json
{
  "status": "ready",
  "checks": {
    "postgres": "ok",
    "redis": "ok"
  }
}
```

**Response (not ready)**
```json
{
  "status": "not ready",
  "checks": {
    "postgres": "ok",
    "redis": "unavailable"
  }
}
```

---

## Planned endpoints (Phase 1+)

```
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
POST   /api/v1/auth/logout
POST   /api/v1/auth/logout-all

GET    /api/v1/me
PATCH  /api/v1/me
GET    /api/v1/users/:id

GET    /api/v1/devices
DELETE /api/v1/devices/:device_id
GET    /api/v1/sessions
DELETE /api/v1/sessions/:session_id

POST   /api/v1/conversations
GET    /api/v1/conversations
GET    /api/v1/conversations/:conversation_id
PATCH  /api/v1/conversations/:conversation_id

GET    /api/v1/conversations/:conversation_id/messages
GET    /api/v1/messages/:message_id
POST   /api/v1/conversations/:conversation_id/messages  (optional REST fallback)

PUT    /api/v1/crypto/devices/:device_id/bundle
GET    /api/v1/crypto/users/:user_id/devices
GET    /api/v1/crypto/devices/:device_id/bundle
POST   /api/v1/crypto/devices/:device_id/prekeys/replenish
```
