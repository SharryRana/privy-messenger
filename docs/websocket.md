# WebSocket Documentation

> **Status:** Phase 3 — not yet implemented.
> This document will be completed when `internal/websocket` is built.

## Endpoint

```
GET /ws
```

Authentication: Bearer access token supplied during the HTTP upgrade via a
header or protocol-negotiated mechanism. Avoid leaking long-lived secrets in
query parameters that may appear in logs.

---

## Event Envelope

All events (both directions) use a stable versioned envelope:

```json
{
  "version": 1,
  "type": "message.send",
  "event_id": "uuid",
  "request_id": "uuid",
  "timestamp": "2026-08-12T07:00:00Z",
  "data": {}
}
```

| Field | Description |
|---|---|
| `version` | Protocol version; currently `1` |
| `type` | Event name (`domain.action`) |
| `event_id` | Unique identity for this event emission |
| `request_id` | Client-supplied correlation ID for request/response matching |
| `timestamp` | Server-generated UTC timestamp (server→client events) |
| `data` | Event-specific payload |

---

## Client → Server Events

| Event | Persistence | Description |
|---|---|---|
| `ping` | No | Heartbeat |
| `message.send` | Yes | Send an encrypted message |
| `message.delivered` | Yes | Confirm local receipt |
| `message.read` | Yes | Update conversation read cursor |
| `message.edit` | Yes | Edit a sent message |
| `message.delete` | Yes | Delete for everyone |
| `typing.start` | No (Redis TTL) | User is typing |
| `typing.stop` | No | User stopped typing |
| `presence.subscribe` | No | Subscribe to presence updates |
| `sync.request` | No | Request missed events after reconnect |

---

## Server → Client Events

| Event | Description |
|---|---|
| `connection.ready` | Connection established and authenticated |
| `pong` | Heartbeat response |
| `message.ack` | Server durably accepted the message (`status: sent`) |
| `message.new` | New message for this user |
| `message.updated` | Message was edited |
| `message.deleted` | Message was deleted |
| `receipt.delivered` | A recipient confirmed delivery |
| `receipt.read` | A recipient read up to a message |
| `typing.started` | Remote user is typing |
| `typing.stopped` | Remote user stopped typing |
| `presence.updated` | A subscribed user's presence changed |
| `sync.result` | Response to a `sync.request` |
| `error` | Structured protocol error |
| `session.revoked` | This session was revoked; client must re-authenticate |

---

## `message.send` Contract

```json
{
  "version": 1,
  "type": "message.send",
  "request_id": "client-uuid",
  "data": {
    "client_message_id": "uuid",
    "conversation_id": "uuid",
    "message_type": "text",
    "ciphertext": "<base64-encoded-E2EE-payload>",
    "encryption_version": 1,
    "envelope_metadata": {},
    "reply_to_message_id": null,
    "attachment_ids": []
  }
}
```

## `message.ack` Contract

```json
{
  "version": 1,
  "type": "message.ack",
  "request_id": "client-uuid",
  "data": {
    "client_message_id": "uuid",
    "message_id": "uuid",
    "conversation_id": "uuid",
    "status": "sent",
    "server_received_at": "2026-08-12T07:00:01Z"
  }
}
```

Persistence occurs **before** `message.ack` is sent. If the server crashes after
commit but before ACK, the client retries with the same `client_message_id` and
receives the original `message_id` back.
