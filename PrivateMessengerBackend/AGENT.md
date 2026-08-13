# AGENT.md — Private Messenger Backend

> **Purpose:** This file is the authoritative implementation guide for AI coding agents and human contributors working on the backend of the private messaging application.
>
> **Primary goal:** Build a secure, reliable, maintainable, production-quality messaging backend for a Flutter client. The system is initially intended for private/personal use, but the architecture must be clean enough to evolve into a larger product without a rewrite.
>
> **Core principle:** Privacy, correctness, reliability, and maintainability are more important than feature count or premature scale.

---

# 1. Agent Operating Rules

Any coding agent working in this repository MUST follow these rules.

## 1.1 Read before changing

Before implementing or modifying anything:

1. Read this `AGENT.md` completely.
2. Inspect the existing project structure.
3. Inspect existing migrations.
4. Inspect existing API contracts.
5. Inspect existing tests.
6. Inspect existing configuration.
7. Reuse existing patterns instead of creating parallel abstractions.
8. Do not replace working architecture without a documented technical reason.

## 1.2 Never silently change contracts

Do not change any of the following without updating all affected code, tests, documentation, and migrations:

- REST routes
- request payloads
- response payloads
- WebSocket event names
- WebSocket event payloads
- database constraints
- message state transitions
- authentication behavior
- encryption envelope format
- media metadata
- idempotency behavior
- error codes

Backward compatibility should be preserved whenever reasonably possible.

## 1.3 No fake implementations

Do not:

- leave security-sensitive TODO implementations
- return hardcoded success responses
- mock production code paths
- bypass authorization
- disable validation to make tests pass
- swallow errors
- use insecure fallback encryption
- log plaintext messages
- put secrets in source code
- create migrations that silently destroy user data

Mocks are allowed only inside tests and explicitly marked local-development adapters.

## 1.4 Definition of done

A backend change is not complete until all relevant items are satisfied:

- implementation finished
- validation added
- authorization verified
- database constraints considered
- tests added/updated
- error behavior defined
- logs safe
- race conditions considered
- migrations provided when needed
- API/WebSocket documentation updated
- formatting/linting passes
- `go test ./...` passes
- Docker/local environment remains usable

---

# 2. Product Scope

The backend powers a WhatsApp-style private messenger with a Flutter mobile client.

The initial application focuses on:

- private 1-to-1 conversations
- realtime messaging
- strong authentication
- multiple devices per user
- end-to-end encrypted message payloads
- message history synchronization
- reliable retry/idempotency
- sent/delivered/read receipts
- typing indicators
- online presence
- media attachments
- push notifications
- session/device management
- account security
- blocking
- message reply/edit/delete behavior
- auditability of security-sensitive account actions

The server MUST be designed so that plaintext private message contents are not required by backend business logic.

---

# 3. Non-Goals for Initial Backend

Do not implement these until the core messaging system is stable unless explicitly requested:

- public social feed
- advertising
- recommendation algorithms
- channels
- communities
- stories/status
- bots
- payments
- group chats
- voice/video calling
- livestreaming
- public user discovery
- contact-book uploading
- server-side message content search

The architecture should not block these permanently, but they are outside the initial MVP.

---

# 4. Technology Stack

Use the following default stack.

## Backend

- Go
- Gin HTTP framework
- PostgreSQL
- `pgx/v5` and `pgxpool`
- Redis
- WebSockets
- structured logging
- SQL migrations
- Docker / Docker Compose
- Nginx or another reverse proxy at deployment edge

Use the current supported Go toolchain selected by the repository. At project bootstrap, prefer a currently supported stable Go version rather than an obsolete version.

## Recommended Go libraries

Prefer focused libraries instead of large frameworks.

Suggested responsibilities:

- HTTP routing: Gin
- PostgreSQL: `github.com/jackc/pgx/v5`
- Redis: `github.com/redis/go-redis/v9`
- UUIDs: maintained UUID package or database-generated UUIDs
- JWT/JWS where required: maintained standards-compliant JOSE/JWT library
- password hashing: Argon2id or bcrypt through trusted Go crypto libraries
- configuration: environment-based configuration with a small typed loader
- WebSocket implementation: maintained RFC-compatible Go WebSocket library
- validation: explicit domain validation; a validation library may supplement but must not replace business validation

Do not introduce ORMs unless explicitly approved. Prefer explicit SQL because messaging correctness and query control matter.

---

# 5. Architectural Style

Use a modular monolith.

Do NOT prematurely split the system into microservices.

The application should have clear module boundaries that can later be extracted if required.

Recommended layers:

```text
Transport
    ↓
Application / Service
    ↓
Domain
    ↓
Repository / Infrastructure
```

Rules:

- HTTP handlers must remain thin.
- WebSocket handlers must remain thin.
- Business decisions belong in services/domain logic.
- SQL belongs in repositories.
- Redis operations belong in infrastructure/repository components.
- Transport DTOs must not become the domain model by accident.
- Cross-cutting concerns belong in middleware or dedicated services.

---

# 6. Recommended Repository Structure

```text
.
├── AGENT.md
├── README.md
├── Makefile
├── go.mod
├── go.sum
├── .env.example
├── .gitignore
├── Dockerfile
├── docker-compose.yml
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
│
├── internal/
│   ├── app/
│   │   ├── app.go
│   │   ├── dependencies.go
│   │   └── shutdown.go
│   │
│   ├── config/
│   │   ├── config.go
│   │   └── validation.go
│   │
│   ├── auth/
│   │   ├── domain.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── postgres.go
│   │   ├── handler.go
│   │   └── middleware.go
│   │
│   ├── users/
│   ├── devices/
│   ├── sessions/
│   ├── conversations/
│   ├── messages/
│   ├── receipts/
│   ├── presence/
│   ├── typing/
│   ├── websocket/
│   ├── media/
│   ├── notifications/
│   ├── blocking/
│   ├── crypto/
│   ├── health/
│   └── audit/
│
├── pkg/
│   └── ...
│
├── migrations/
│   ├── 000001_init.up.sql
│   ├── 000001_init.down.sql
│   └── ...
│
├── docs/
│   ├── api.md
│   ├── websocket.md
│   ├── security.md
│   ├── encryption.md
│   └── architecture.md
│
├── scripts/
│   ├── dev.sh
│   ├── test.sh
│   └── migrate.sh
│
└── tests/
    ├── integration/
    └── fixtures/
```

Avoid unnecessary generic folders such as `helpers`, `utils`, or `common` containing unrelated logic.

---

# 7. Domain Model

The minimum backend domain consists of:

- User
- Device
- Session
- Conversation
- ConversationMember
- Message
- MessageReceipt
- MessageRevision
- Attachment
- EncryptionDeviceBundle
- PushToken
- UserBlock
- AuditEvent

Future models may include:

- Group
- GroupMember
- Call
- Contact
- DisappearingMessagePolicy

---

# 8. Database Requirements

Use PostgreSQL as the source of truth for durable application state.

Use:

- UUID primary keys unless a compelling reason requires another strategy
- UTC timestamps
- explicit foreign keys
- unique constraints
- useful indexes
- check constraints where appropriate
- transactions for multi-record state changes

Do not rely solely on application validation for invariants that the database can safely enforce.

---

# 9. Initial Database Schema

The exact migration syntax can evolve, but the following model must be represented.

## 9.1 users

```text
id                    uuid primary key
username              varchar unique nullable
email                  varchar unique nullable
phone                  varchar unique nullable
display_name           varchar
avatar_key             text nullable
password_hash          text nullable
account_status         varchar
created_at             timestamptz
updated_at             timestamptz
last_active_at         timestamptz nullable
```

Rules:

- At least one supported login identity must exist.
- Passwords must never be stored directly.
- Normalized email/phone uniqueness must be enforced.
- `account_status` should support at minimum `active`, `disabled`, `deleted`.

## 9.2 devices

```text
id                    uuid primary key
user_id               uuid references users
device_name           varchar
platform              varchar
device_public_key     text
identity_key_version  integer
trusted_at            timestamptz nullable
revoked_at            timestamptz nullable
last_seen_at          timestamptz nullable
created_at            timestamptz
updated_at            timestamptz
```

A user may own multiple devices.

Revoking one device must not require deleting the user.

## 9.3 sessions

```text
id                    uuid primary key
user_id               uuid references users
device_id             uuid references devices
refresh_token_hash    text
expires_at            timestamptz
revoked_at            timestamptz nullable
created_at            timestamptz
last_used_at           timestamptz nullable
ip_hash                text nullable
user_agent             text nullable
```

Never store raw refresh tokens.

## 9.4 conversations

```text
id                    uuid primary key
type                  varchar
created_by            uuid references users
created_at            timestamptz
updated_at            timestamptz
last_message_at       timestamptz nullable
```

For MVP:

```text
type = direct
```

## 9.5 conversation_members

```text
conversation_id       uuid references conversations
user_id               uuid references users
joined_at             timestamptz
left_at               timestamptz nullable
last_read_message_id  uuid nullable
last_read_at           timestamptz nullable
archived_at            timestamptz nullable
muted_until            timestamptz nullable
```

Primary/unique constraint:

```text
(conversation_id, user_id)
```

For direct conversations, prevent multiple duplicate active conversations for the same two users using a canonical participant key or equivalent transactional constraint.

## 9.6 messages

```text
id                    uuid primary key
client_message_id     uuid not null
conversation_id       uuid references conversations
sender_user_id        uuid references users
sender_device_id      uuid references devices
message_type          varchar
ciphertext            bytea/text
encryption_version    integer
envelope_metadata     jsonb
reply_to_message_id   uuid nullable
created_at            timestamptz
server_received_at    timestamptz
edited_at             timestamptz nullable
deleted_at            timestamptz nullable
expires_at            timestamptz nullable
```

Critical uniqueness:

```text
unique(sender_device_id, client_message_id)
```

This protects message idempotency.

The server must not require plaintext message content.

## 9.7 message_receipts

```text
message_id            uuid references messages
user_id               uuid references users
device_id             uuid references devices nullable
receipt_type          varchar
occurred_at           timestamptz
created_at            timestamptz
```

Receipt types:

```text
delivered
read
```

Do not persist `sent` as a user receipt if it simply means server acceptance; that can be derived from message creation/acknowledgement.

## 9.8 message_revisions

If editing is supported while maintaining audit/history metadata:

```text
id                    uuid primary key
message_id            uuid references messages
ciphertext            bytea/text
encryption_version    integer
envelope_metadata     jsonb
revision_number       integer
created_at            timestamptz
```

The server still stores encrypted revisions only.

## 9.9 attachments

```text
id                    uuid primary key
message_id            uuid references messages
uploader_user_id      uuid references users
storage_key           text
encrypted_file_key    text nullable
mime_type             varchar
size_bytes            bigint
sha256_ciphertext     text
width                 integer nullable
height                integer nullable
duration_ms           bigint nullable
created_at            timestamptz
deleted_at            timestamptz nullable
```

Media should be encrypted client-side before upload when E2EE media support is enabled.

## 9.10 push_tokens

```text
id                    uuid primary key
device_id             uuid references devices
provider              varchar
token_ciphertext      text
created_at            timestamptz
updated_at            timestamptz
revoked_at            timestamptz nullable
```

## 9.11 user_blocks

```text
blocker_user_id       uuid references users
blocked_user_id       uuid references users
created_at            timestamptz
```

Unique:

```text
(blocker_user_id, blocked_user_id)
```

## 9.12 audit_events

```text
id                    uuid primary key
user_id               uuid nullable
device_id             uuid nullable
event_type            varchar
target_type           varchar nullable
target_id             uuid nullable
metadata              jsonb
created_at            timestamptz
```

Audit metadata must never contain plaintext private messages, passwords, tokens, private encryption keys, or raw sensitive credentials.

---

# 10. Database Index Strategy

At minimum evaluate indexes for:

```text
messages(conversation_id, created_at desc)
messages(conversation_id, id)
messages(sender_user_id, created_at desc)
messages(sender_device_id, client_message_id)
conversation_members(user_id, conversation_id)
sessions(user_id, revoked_at, expires_at)
devices(user_id, revoked_at)
message_receipts(message_id, user_id, receipt_type)
audit_events(user_id, created_at desc)
```

Use query plans before adding speculative indexes.

---

# 11. Migration Rules

Every schema change requires a migration.

Migration rules:

1. Migrations are immutable after they have been shared/applied.
2. Never edit an old production migration to represent a new change.
3. Create a new migration instead.
4. Destructive operations require explicit consideration.
5. Large backfills should be separated from blocking schema migrations.
6. Index creation on large tables should use production-safe techniques.
7. Up/down behavior must be documented.
8. Migration ordering must be deterministic.
9. CI must test migrations from an empty database.
10. CI should test upgrade paths when practical.

---

# 12. Authentication

The backend must support secure authenticated access.

Recommended flow:

```text
Login
   ↓
Verify credentials
   ↓
Verify device
   ↓
Issue short-lived access token
   ↓
Issue long-lived rotating refresh token
   ↓
Store only hash of refresh token
```

## 12.1 Access tokens

Access tokens should:

- expire quickly
- contain minimum required claims
- identify user
- identify session/device when useful
- be validated on every protected request
- never contain private data

## 12.2 Refresh tokens

Refresh tokens must:

- be cryptographically random
- be stored hashed server-side
- rotate after use
- support revocation
- detect suspicious reuse where feasible

If refresh token reuse is detected, revoke the affected session/token family.

## 12.3 Password security

If password login exists:

- use Argon2id where practical
- otherwise a strong bcrypt configuration
- use unique salts as provided by the hashing scheme
- never encrypt passwords
- never log passwords
- rate-limit login attempts

## 12.4 Future MFA

Architecture should permit:

- TOTP
- passkeys/WebAuthn
- recovery codes

Do not mix MFA implementation into message encryption logic.

---

# 13. Authorization

Authentication answers:

> Who are you?

Authorization answers:

> Are you allowed to perform this action?

Every protected resource must perform authorization.

Examples:

A user may read a conversation only if they are an active member.

A user may fetch a message only if they can access its conversation.

A user may mark a message read only if they belong to its conversation.

A user may revoke only their own devices unless an admin capability explicitly exists.

A blocked relationship must be considered when creating conversations or sending messages.

Never trust:

- user ID from request body
- conversation membership claimed by client
- sender ID supplied by client
- device ownership supplied by client

Derive authenticated identity from the access token/session.

---

# 14. REST API Conventions

Base path:

```text
/api/v1
```

Use JSON for normal request/response APIs.

Use standard HTTP status codes.

Recommended response envelope:

```json
{
  "data": {},
  "meta": {}
}
```

Error envelope:

```json
{
  "error": {
    "code": "conversation_not_found",
    "message": "Conversation not found",
    "request_id": "..."
  }
}
```

Do not expose:

- SQL errors
- stack traces
- infrastructure credentials
- crypto material
- internal filesystem paths

---

# 15. REST API — Authentication

Initial endpoints:

```text
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
POST   /api/v1/auth/logout
POST   /api/v1/auth/logout-all
```

Optional when password recovery is introduced:

```text
POST   /api/v1/auth/password/forgot
POST   /api/v1/auth/password/reset
```

Device/session endpoints:

```text
GET    /api/v1/devices
DELETE /api/v1/devices/:device_id

GET    /api/v1/sessions
DELETE /api/v1/sessions/:session_id
```

---

# 16. REST API — Users

```text
GET    /api/v1/me
PATCH  /api/v1/me
GET    /api/v1/users/:id
```

For personal/private usage, avoid unrestricted public search.

If user discovery is required later, implement privacy controls before exposing it.

---

# 17. REST API — Conversations

```text
POST   /api/v1/conversations
GET    /api/v1/conversations
GET    /api/v1/conversations/:conversation_id
PATCH  /api/v1/conversations/:conversation_id
```

Example create direct conversation:

```json
{
  "type": "direct",
  "participant_user_id": "uuid"
}
```

The server must:

1. reject self-conversation unless explicitly allowed
2. check blocking rules
3. look for an existing direct conversation
4. create one transactionally if needed
5. return the existing conversation on an idempotent duplicate request

---

# 18. REST API — Messages

Use WebSocket as the preferred realtime send path.

REST remains useful for history and synchronization.

```text
GET /api/v1/conversations/:conversation_id/messages
GET /api/v1/messages/:message_id
```

Optional fallback:

```text
POST /api/v1/conversations/:conversation_id/messages
```

The REST send path, if provided, must share the exact same message service and idempotency logic as WebSocket sending.

Do not build duplicate send implementations.

---

# 19. Message Pagination

Use cursor pagination rather than offset pagination.

Example:

```text
GET /api/v1/conversations/:id/messages?before=<cursor>&limit=50
```

Cursor should be stable and based on:

- server timestamp + ID
- or another deterministic ordered key

Define a maximum page size.

Suggested:

```text
default = 50
max = 100
```

Never return an unbounded conversation history.

---

# 20. Message Types

Initial message types:

```text
text
image
video
audio
voice
file
system
```

Server should validate allowed types.

Because content is E2EE, message semantics that require plaintext inspection must not be enforced by reading message content.

Metadata must be minimized.

---

# 21. Message Lifecycle

Client-side visible lifecycle:

```text
local_pending
      ↓
sending
      ↓
sent
      ↓
delivered
      ↓
read
```

Meaning:

### local_pending

Stored locally by Flutter but not yet accepted by server.

### sending

Network delivery attempt in progress.

### sent

Server durably accepted and acknowledged the message.

### delivered

Recipient device/user confirmed receipt.

### read

Recipient confirmed message/conversation was read.

The backend must never claim `delivered` merely because a WebSocket publish was attempted.

---

# 22. Message Idempotency

This is mandatory.

Every outgoing message must include a client-generated UUID:

```text
client_message_id
```

Uniqueness scope:

```text
sender_device_id + client_message_id
```

When the same authenticated device retries the same message:

- do not insert a duplicate
- return/emit the existing server message ID
- preserve original server receive timestamp
- return equivalent acknowledgement

Idempotency must be enforced by a database unique constraint, not only in application memory.

---

# 23. Message Ordering

Do not rely solely on device clocks.

Use server-created ordering metadata.

Messages should have:

- client timestamp if useful for UX
- authoritative server receive timestamp
- immutable server ID

Clients may optimistically render local pending messages and reconcile when server acknowledgement arrives.

Do not promise total global ordering across unrelated conversations.

Ordering is conversation-scoped.

---

# 24. WebSocket Endpoint

Recommended endpoint:

```text
GET /ws
```

Authentication options:

- access token during upgrade using an approved secure mechanism
- avoid leaking long-lived secrets in URLs/logs

Connection setup:

```text
HTTP Upgrade
    ↓
Authenticate
    ↓
Validate session/device
    ↓
Register connection
    ↓
Send connection.ready
```

---

# 25. WebSocket Event Envelope

All WebSocket events must use a stable versioned envelope.

Example:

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

Fields:

- `version`: protocol version
- `type`: event name
- `event_id`: unique event identity
- `request_id`: correlation to client operation when applicable
- `timestamp`: server timestamp for outgoing server events
- `data`: event-specific payload

Unknown event types must produce a structured protocol error rather than crashing the connection.

---

# 26. WebSocket Events — Client to Server

Initial events:

```text
ping
message.send
message.delivered
message.read
message.edit
message.delete
typing.start
typing.stop
presence.subscribe
sync.request
```

Not all events need persistence.

---

# 27. WebSocket Events — Server to Client

Initial server events:

```text
connection.ready
pong

message.ack
message.new
message.updated
message.deleted

receipt.delivered
receipt.read

typing.started
typing.stopped

presence.updated

sync.result

error
session.revoked
```

---

# 28. message.send Contract

Example:

```json
{
  "version": 1,
  "type": "message.send",
  "request_id": "b4bb...",
  "data": {
    "client_message_id": "uuid",
    "conversation_id": "uuid",
    "message_type": "text",
    "ciphertext": "...",
    "encryption_version": 1,
    "envelope_metadata": {},
    "reply_to_message_id": null,
    "attachment_ids": []
  }
}
```

Server processing sequence:

```text
validate envelope
    ↓
authenticate connection
    ↓
validate device/session
    ↓
validate conversation membership
    ↓
validate block/security rules
    ↓
validate payload size/type
    ↓
check idempotency
    ↓
transactionally persist message
    ↓
commit
    ↓
ack sender
    ↓
publish delivery event
    ↓
notify connected recipients
    ↓
schedule push notification if required
```

Persistence MUST happen before `message.ack` with status `sent`.

---

# 29. message.ack Contract

Example:

```json
{
  "version": 1,
  "type": "message.ack",
  "request_id": "b4bb...",
  "data": {
    "client_message_id": "uuid",
    "message_id": "uuid",
    "conversation_id": "uuid",
    "status": "sent",
    "server_received_at": "2026-08-12T07:00:01Z"
  }
}
```

If idempotent replay occurred, response should still contain the original `message_id`.

---

# 30. Delivery Receipts

A recipient sends:

```text
message.delivered
```

Only after the client has actually received and accepted the message locally.

The backend:

1. validates recipient membership
2. verifies the message belongs to the conversation
3. ignores duplicate receipt submissions safely
4. persists receipt if needed
5. emits `receipt.delivered` to relevant sender devices

Receipt updates must be idempotent.

---

# 31. Read Receipts

Prefer conversation-level batching where practical instead of one request per message.

Possible event:

```json
{
  "type": "message.read",
  "data": {
    "conversation_id": "uuid",
    "up_to_message_id": "uuid"
  }
}
```

This updates the member's read cursor.

The backend may derive read status for earlier messages from the cursor where ordering guarantees permit.

This avoids excessive writes.

---

# 32. Typing Indicators

Typing indicators are ephemeral.

Do not persist them in PostgreSQL.

Flow:

```text
typing.start
    ↓
verify membership
    ↓
broadcast to recipient
```

Auto-expire typing status after a short TTL even if `typing.stop` is never received.

Recommended concept:

```text
TTL ≈ 5–10 seconds
```

Client should refresh while actively typing.

Do not send push notifications for typing.

---

# 33. Presence

Presence is best-effort, not financial-grade truth.

Possible states:

```text
online
offline
last_seen
```

A user may have multiple devices.

A user is `online` if at least one valid device connection is active.

Use Redis for ephemeral connection/presence state when running multiple API instances.

Persist coarse `last_active_at` to PostgreSQL with write throttling instead of updating the database on every heartbeat.

---

# 34. WebSocket Connection Management

Implement a connection hub with clear concurrency ownership.

Never allow concurrent uncontrolled writes to the same WebSocket connection.

Recommended per-connection model:

```text
readPump
writePump
outbound buffered channel
context cancellation
```

Requirements:

- bounded outbound queue
- heartbeat/ping-pong
- read deadline
- write deadline
- maximum message size
- clean shutdown
- unregister on disconnect
- backpressure policy

If a client cannot consume messages and its outbound queue remains full, disconnect it rather than allowing unbounded memory growth.

---

# 35. Reconnection and Synchronization

Mobile networks disconnect frequently.

The system must assume:

- brief offline periods
- duplicated sends
- out-of-order network events
- app process termination
- network switching
- token expiration while connected

Flutter should reconnect automatically.

Backend must support synchronization after reconnect.

Suggested sync parameters:

```text
last_event_cursor
last_known_message_id
conversation cursors
```

Do not make reliable history depend on WebSocket delivery.

PostgreSQL remains the durable source for conversation messages.

WebSocket is the realtime transport.

---

# 36. Redis Responsibilities

Redis should be treated as ephemeral infrastructure, not the canonical message database.

Possible responsibilities:

- WebSocket instance routing
- presence
- typing TTLs
- rate limiting
- short-lived caches
- distributed coordination
- realtime fanout between API instances

Important reliability distinction:

Plain Redis Pub/Sub is at-most-once. Do not treat Pub/Sub delivery as durable message persistence.

If backend event processing requires replay/consumer acknowledgement, use an appropriate durable mechanism such as Redis Streams or a transactional outbox pattern.

For the initial modular monolith, keep this simple.

---

# 37. Transactional Outbox

If asynchronous actions must be guaranteed after a database commit, use a transactional outbox.

Examples:

- push notification jobs
- cross-instance durable event dispatch
- webhook/event integrations in future

Pattern:

```text
DB transaction
  ├── insert message
  └── insert outbox event
          ↓
commit
          ↓
worker reads outbox
          ↓
process
          ↓
mark completed/retry
```

Do not perform a required durable external action before the database transaction commits.

---

# 38. End-to-End Encryption Boundary

Privacy is a primary architectural requirement.

The backend should be designed so:

```text
Sender Flutter
    ↓
encrypt
    ↓
ciphertext
    ↓
Go server
    ↓
stores ciphertext
    ↓
Recipient Flutter
    ↓
decrypt
```

The server must not need plaintext private messages.

---

# 39. Cryptography Rules

CRITICAL:

Do not invent a custom cryptographic protocol.

Do not create a homemade substitute for Signal Protocol, Double Ratchet, X3DH/PQXDH, or another reviewed protocol.

Do not implement cryptographic primitives manually unless there is an exceptional audited reason.

Use:

- reviewed protocols
- maintained libraries
- platform-secure key storage
- explicit protocol versioning

Never store users' private identity keys server-side in plaintext.

---

# 40. Encryption Data the Server May Store

Depending on the selected E2EE protocol, the backend may need to store public material such as:

- device identity public keys
- signed prekeys
- one-time prekeys
- key IDs
- device identifiers
- protocol versions

The server may distribute public key bundles.

Private keys remain on user devices.

---

# 41. Device Key Bundle API

The crypto module should expose transport-neutral service methods.

Possible REST endpoints:

```text
PUT  /api/v1/crypto/devices/:device_id/bundle
GET  /api/v1/crypto/users/:user_id/devices
GET  /api/v1/crypto/devices/:device_id/bundle
POST /api/v1/crypto/devices/:device_id/prekeys/replenish
```

Actual schema must be finalized after selecting a proven protocol/library.

Do not finalize an incompatible custom E2EE schema before that decision.

---

# 42. Encryption Versioning

Every encrypted payload must include enough metadata to identify how it should be processed.

Example:

```text
encryption_version
sender_device_id
recipient device envelope information
key/session identifier if protocol requires
```

Never assume one encryption format will exist forever.

---

# 43. Metadata Minimization

E2EE does not automatically hide metadata.

Minimize collection of:

- IP history
- device fingerprints
- user-agent history
- contact relationships
- message timing beyond operational need
- notification content
- media metadata

Define retention intentionally.

Do not collect analytics by default for a personal private messenger.

---

# 44. Media Upload Architecture

Do not store large binary files inside PostgreSQL.

Use object storage.

Production pattern:

```text
Flutter
    ↓
request upload authorization
    ↓
Go backend validates
    ↓
signed upload / controlled upload
    ↓
object storage
    ↓
message references attachment
```

Recommended object storage:

- AWS S3
- or compatible private object storage

For development, MinIO is acceptable.

---

# 45. Media Encryption

For E2EE attachments:

1. Flutter generates a random file key.
2. Flutter encrypts media locally.
3. Flutter uploads ciphertext.
4. Backend stores encrypted object only.
5. Encrypted file-key material is included in recipient message envelope.
6. Recipient downloads ciphertext.
7. Recipient decrypts locally.

Backend should validate:

- object size
- claimed MIME category
- ownership
- attachment state
- upload expiry

Do not inspect plaintext encrypted media.

---

# 46. Attachment Upload State

Possible state model:

```text
pending
uploaded
attached
expired
deleted
```

An orphaned upload cleanup worker should delete uploads that were never attached to a message after a configured retention period.

---

# 47. Push Notifications

Push notifications are for wake-up/user awareness, not the source of truth for messages.

Flutter can use:

- Firebase Cloud Messaging for Android
- APNs path for iOS, directly or through a supported abstraction

Privacy rule:

By default, do not put plaintext private message bodies in push payloads.

Prefer generic notifications such as:

```text
New message
```

The app should fetch/decrypt content after waking.

---

# 48. Push Delivery Flow

```text
message committed
    ↓
recipient online?
    ├── yes → WebSocket delivery
    └── no / background → enqueue push
```

Do not block message acknowledgement waiting for external push provider response.

Push retries must be bounded.

Invalid push tokens should be deactivated.

---

# 49. Blocking

Blocking must be enforced server-side.

If User A blocks User B, define behavior clearly.

MVP recommended behavior:

- B cannot create a new conversation with A
- B cannot send new messages to A
- existing history remains locally/server accessible according to policy
- presence/typing leakage should be minimized

Do not reveal unnecessary information indicating that a user has been blocked.

---

# 50. Message Reply

`reply_to_message_id` must:

- refer to an existing message
- belong to the same conversation
- be visible to the sender

Do not permit cross-conversation message references.

---

# 51. Message Editing

If enabled:

- sender only
- within defined policy/window if desired
- same conversation
- message type must support editing
- new ciphertext replaces or creates revision
- emit `message.updated`
- preserve audit metadata without plaintext

Edit request must be idempotent where retry could occur.

---

# 52. Message Deletion

Support explicit semantics.

Suggested:

```text
delete_for_me
delete_for_everyone
```

`delete_for_me` can remain a client/local feature initially.

For server-side `delete_for_everyone`:

- authorize sender
- enforce optional time policy
- tombstone message
- do not reuse ID
- emit delete event
- handle attachments according to retention policy

Avoid physical row deletion immediately unless policy explicitly requires it.

---

# 53. Disappearing Messages

Do not implement until core reliability is stable.

When implemented:

- conversation policy defines expiry
- each eligible message gets `expires_at`
- worker removes/tombstones expired server content
- clients independently enforce local deletion
- do not market expiry as forensic destruction

---

# 54. Rate Limiting

Rate-limit sensitive operations.

At minimum:

- login
- registration
- password reset
- token refresh abuse
- conversation creation
- message send
- media upload
- key bundle requests
- WebSocket connection attempts

Rate limiting keys may combine:

- account
- device
- session
- coarse IP

Avoid permanently blocking legitimate mobile users behind shared networks.

---

# 55. Input Validation

Validate all external input.

Examples:

- UUID format
- string lengths
- allowed enums
- JSON body size
- WebSocket frame size
- attachment size
- MIME category
- pagination limit
- timestamps
- usernames
- email normalization
- encryption envelope structure

Never trust a mobile client simply because it is your own Flutter app.

---

# 56. Size Limits

Define explicit limits in configuration.

Initial examples to finalize:

```text
HTTP JSON body               1 MiB
WebSocket event              1 MiB
text ciphertext envelope     sensible capped size
avatar                       5 MiB
image                        25 MiB
voice/audio                  50 MiB
video                        configurable
generic file                 configurable
```

Do not copy these blindly into production without product decisions.

Reject oversized payloads early.

---

# 57. Error Model

Use stable machine-readable error codes.

Examples:

```text
invalid_request
unauthenticated
token_expired
session_revoked
forbidden
user_not_found
conversation_not_found
not_conversation_member
message_not_found
message_not_editable
blocked
duplicate_request
rate_limited
payload_too_large
unsupported_message_type
invalid_encryption_envelope
internal_error
service_unavailable
```

Client behavior should depend on `code`, not fragile human-readable messages.

---

# 58. Request IDs and Correlation

Every HTTP request must have a request/correlation ID.

If the client supplies a safe valid correlation ID, it may be propagated.

Otherwise generate one.

Include it in:

- logs
- error responses
- downstream worker event metadata

WebSocket operations should use `request_id`.

---

# 59. Logging

Use structured logs.

Recommended fields:

```text
timestamp
level
message
request_id
user_id
device_id
session_id
conversation_id when safe
message_id when safe
event_type
duration_ms
error_code
```

Never log:

- plaintext messages
- decrypted media
- passwords
- access tokens
- refresh tokens
- private encryption keys
- full authorization headers
- raw key bundles containing private material
- database passwords

Use identifiers instead of private content.

---

# 60. Audit Logging

Security-sensitive events should be auditable.

Examples:

```text
auth.login_success
auth.login_failure
auth.refresh_reuse_detected
auth.logout
auth.logout_all

device.registered
device.revoked

password.changed
mfa.enabled
mfa.disabled

user.blocked
user.unblocked

account.disabled
account.deleted
```

Normal message content does not belong in security audit logs.

---

# 61. Metrics

Expose application metrics suitable for monitoring.

Possible metrics:

```text
http_requests_total
http_request_duration
websocket_connections_active
websocket_connections_total
websocket_disconnects_total
messages_accepted_total
messages_idempotent_replays_total
message_delivery_events_total
db_query_duration
db_pool_connections
redis_errors_total
push_attempts_total
push_failures_total
outbox_pending
worker_job_failures_total
```

Do not label metrics with unbounded high-cardinality values such as user IDs or message IDs.

---

# 62. Health Endpoints

Provide:

```text
GET /health/live
GET /health/ready
```

`live`:

- process is running

`ready`:

- required dependencies needed to serve traffic are available

Do not expose sensitive infrastructure details publicly.

---

# 63. Graceful Shutdown

On shutdown:

1. stop accepting new traffic
2. mark readiness false
3. stop new WebSocket upgrades
4. notify/cancel connection contexts
5. drain HTTP requests
6. stop workers
7. close Redis
8. close PostgreSQL pool
9. exit within configured deadline

Use Go contexts and OS signals.

---

# 64. Configuration

All environment-specific values must come from configuration.

Examples:

```text
APP_ENV
HTTP_ADDR
DATABASE_URL
REDIS_ADDR
REDIS_PASSWORD
ACCESS_TOKEN_SECRET / signing configuration
ACCESS_TOKEN_TTL
REFRESH_TOKEN_TTL
S3_ENDPOINT
S3_REGION
S3_BUCKET
S3_ACCESS_KEY
S3_SECRET_KEY
FCM credentials
LOG_LEVEL
```

Provide `.env.example`.

Never commit real secrets.

Production secrets should use a proper secret manager.

---

# 65. Dependency Injection

Use explicit constructors.

Example:

```go
repo := messages.NewPostgresRepository(db)
service := messages.NewService(repo, ...)
handler := messages.NewHandler(service)
```

Avoid global mutable application state.

Dependencies should be visible and testable.

---

# 66. Context Usage

Every request/service/repository method doing I/O should accept `context.Context`.

Propagate cancellation and deadlines.

Do not:

- create `context.Background()` deep inside request flows to avoid cancellation
- store contexts in structs
- ignore context cancellation during long operations

Background workers should have their own lifecycle context.

---

# 67. Transactions

Use PostgreSQL transactions when state changes must be atomic.

Examples:

- creating direct conversation + members
- sending message + outbox event
- rotating refresh token
- revoking session family
- attachment finalization + message association

Transaction boundaries belong in service/application orchestration, not randomly spread across handlers.

---

# 68. SQL Rules

Prefer:

- explicit column lists
- parameterized queries
- deterministic ordering
- bounded queries
- appropriate indexes

Never concatenate untrusted user input into SQL.

Avoid `SELECT *` in production repository code.

Handle `pgx.ErrNoRows` deliberately.

Map database errors to domain errors rather than exposing them directly.

---

# 69. Concurrency

Go makes concurrency easy to start and easy to misuse.

Rules:

- every goroutine must have an ownership/lifetime strategy
- goroutines must be cancellable where appropriate
- do not launch unbounded goroutines per event
- protect shared maps
- avoid holding locks during network/database I/O
- use bounded worker pools where workloads may spike
- run race detection in CI or regularly

WebSocket connection maps must be concurrency-safe.

---

# 70. Backpressure

The server must protect itself from slow clients.

Use:

- bounded queues
- payload limits
- rate limits
- write deadlines
- disconnect policy

Never allow:

```text
client slow → queue grows forever → process OOM
```

---

# 71. Retry Strategy

Retries are appropriate only for failures likely to be transient.

Use exponential backoff + jitter.

Never blindly retry:

- validation errors
- authorization failures
- malformed events
- permanent push token errors

All retryable durable jobs need:

- attempt count
- next attempt time
- last error category
- maximum attempts
- terminal/dead-letter behavior

---

# 72. Timeouts

Every external operation needs a timeout.

Examples:

- database queries
- Redis calls
- S3 calls
- FCM/APNs calls
- graceful shutdown

Do not use one global timeout for every operation.

---

# 73. Security Headers

For HTTP API responses, configure appropriate security headers at application or reverse proxy level.

Examples to evaluate:

- HSTS for production HTTPS
- `X-Content-Type-Options`
- restrictive CORS
- no unnecessary browser embedding
- appropriate cache headers for private APIs

Do not use `Access-Control-Allow-Origin: *` with credentials.

---

# 74. TLS

Production traffic must use TLS.

Use:

```text
Flutter
   ↓ HTTPS/WSS
Reverse Proxy / Load Balancer
   ↓
Go API
```

Internal encryption configuration depends on deployment topology, but public plaintext HTTP is not acceptable.

---

# 75. CORS

Mobile native applications do not require browser CORS in the same way a browser frontend does.

If a web client/admin UI is later added, allow only known origins.

Do not open broad CORS unnecessarily.

---

# 76. CSRF

Token-based native mobile API usage typically does not need cookie-style CSRF mitigation.

If authentication is later moved to browser cookies, reassess CSRF requirements.

Do not disable CSRF protections on a browser-cookie system merely because the original client was Flutter.

---

# 77. Account Deletion

Define deliberate behavior.

Recommended flow:

- authenticate strongly
- require recent login/re-authentication
- revoke sessions
- revoke devices
- tombstone account
- apply retention policy
- eventually remove/anonymize eligible metadata

E2EE messages already stored on other users' devices cannot be remotely guaranteed to disappear.

---

# 78. Privacy Retention

Document retention for:

- messages
- attachment ciphertext
- audit logs
- access/security logs
- session history
- deleted accounts
- push tokens
- IP-related metadata

Collect the minimum needed.

---

# 79. API Versioning

Initial API:

```text
/api/v1
```

WebSocket envelope:

```json
{
  "version": 1
}
```

Breaking protocol changes require a new supported version or backwards-compatible transition plan.

---

# 80. OpenAPI

Maintain an OpenAPI specification for REST endpoints.

The spec should include:

- auth requirements
- schemas
- enums
- examples
- status codes
- error responses
- pagination

Generated documentation must not replace contract tests.

---

# 81. WebSocket Documentation

Maintain `docs/websocket.md`.

For every event document:

- direction
- authentication requirement
- payload
- validation
- acknowledgement
- persistence behavior
- authorization
- errors
- idempotency
- example

---

# 82. Testing Strategy

Testing is mandatory.

Use several levels.

## Unit tests

Test domain/service behavior without external infrastructure where useful.

Examples:

- message validation
- authorization decisions
- idempotency behavior
- state transitions
- token rotation logic
- block behavior

## Repository integration tests

Run against real PostgreSQL.

Test:

- constraints
- transactions
- pagination
- duplicate client message IDs
- membership queries

## API integration tests

Test actual routes with realistic auth.

## WebSocket integration tests

Test actual upgrade/send/receive flows.

## End-to-end tests

Test complete workflows across PostgreSQL/Redis when relevant.

---

# 83. Critical Test Cases — Authentication

At minimum:

- valid login
- invalid password
- disabled account
- refresh success
- expired refresh token
- revoked session
- refresh rotation
- refresh token replay/reuse
- logout
- logout all
- revoked device cannot continue
- expired access token rejected

---

# 84. Critical Test Cases — Conversations

At minimum:

- create direct conversation
- existing direct conversation returned instead of duplicated
- unauthorized user cannot access conversation
- member can list conversation
- blocked user cannot create/send according to policy
- pagination works
- archived/muted state belongs to correct user

---

# 85. Critical Test Cases — Messaging

At minimum:

- authenticated member sends message
- non-member send rejected
- valid message persists
- acknowledgement occurs after durable persistence
- duplicate client message ID does not duplicate message
- same client ID from different devices behaves according to uniqueness scope
- message order pagination stable
- reply target from another conversation rejected
- invalid message type rejected
- oversized event rejected
- revoked device rejected

---

# 86. Critical Test Cases — Receipts

At minimum:

- delivered receipt accepted
- duplicate delivered receipt safe
- read receipt accepted
- non-member cannot submit receipt
- receipt for foreign conversation rejected
- sender receives relevant receipt event
- read cursor cannot incorrectly move backward unless policy explicitly permits it

---

# 87. Critical Test Cases — WebSocket

At minimum:

- successful connection
- invalid token
- expired token
- revoked session
- duplicate device connections
- heartbeat timeout
- malformed JSON
- unknown event type
- oversized frame
- slow consumer
- reconnect
- message send/ack
- recipient delivery
- server shutdown disconnect

Run concurrency-sensitive code with:

```bash
go test -race ./...
```

where practical.

---

# 88. Test Data Rules

Tests must be deterministic.

Avoid:

- sleeps as synchronization when channels/events can be awaited
- dependency on execution order
- shared mutable global fixtures
- production credentials

Generate unique IDs.

Use fixed clocks where time-sensitive state is tested.

---

# 89. Mocking Rules

Mock interfaces at meaningful boundaries.

Do not mock every function.

Prefer real PostgreSQL integration tests for SQL.

Possible mocks/fakes:

- push provider
- object storage
- external notification provider
- clock
- random/token generator where deterministic behavior is required

---

# 90. Development Environment

`docker-compose.yml` should provide at minimum:

```text
postgres
redis
minio (if media functionality enabled)
```

The API may run:

- locally with `go run`
- or inside Docker

Developer startup should be simple and documented.

Example goal:

```bash
docker compose up -d
make migrate-up
make run
```

---

# 91. Dockerfile

Use multi-stage builds.

Goals:

- reproducible build
- small runtime image
- non-root process where practical
- no compiler in runtime image
- health support
- graceful signals

Do not bake secrets into images.

---

# 92. Makefile Commands

Provide useful commands such as:

```text
make run
make test
make test-race
make lint
make fmt
make vet
make migrate-up
make migrate-down
make migrate-create name=...
make docker-up
make docker-down
make generate
```

Do not create commands that silently destroy developer data.

---

# 93. CI Pipeline

CI should include:

```text
checkout
    ↓
Go setup
    ↓
dependency verification
    ↓
format check
    ↓
go vet
    ↓
lint
    ↓
unit tests
    ↓
integration tests
    ↓
race-sensitive tests where feasible
    ↓
build
```

Also validate migrations.

No merge should be considered production-ready with failing tests.

---

# 94. Code Style

Follow idiomatic Go.

Rules:

- `gofmt` always
- small focused packages
- names should express domain meaning
- avoid excessive abstraction
- return errors explicitly
- wrap errors with useful context
- use `errors.Is` / `errors.As`
- avoid panic for normal request failures
- comments explain why, not obvious syntax
- exported identifiers need appropriate documentation when they form package APIs

---

# 95. Error Handling in Go

Bad:

```go
if err != nil {
    return err
}
```

when context is lost.

Prefer contextual wrapping:

```go
if err != nil {
    return fmt.Errorf("store message: %w", err)
}
```

At transport boundary, map known domain errors to stable API codes.

Unexpected errors:

- log internally with request ID
- return generic `internal_error`

---

# 96. Domain Errors

Define reusable errors or typed errors.

Example concepts:

```text
ErrNotFound
ErrForbidden
ErrUnauthenticated
ErrConversationMemberRequired
ErrBlocked
ErrInvalidMessage
ErrSessionRevoked
ErrConflict
```

Do not make handlers parse error strings.

---

# 97. Dependency Policy

Before adding a dependency:

1. determine whether standard library is sufficient
2. verify maintenance status
3. verify license suitability
4. verify security reputation
5. avoid duplicate libraries solving the same problem
6. avoid large dependency trees for tiny functionality

Keep dependencies updated deliberately.

---

# 98. Secrets and Key Management

Do not commit:

- JWT signing secrets
- database credentials
- Redis passwords
- S3 keys
- FCM service credentials
- APNs keys
- private TLS keys

Encryption-related server secrets must support rotation.

Client E2EE private identity keys are not server secrets because they should never be uploaded to the server in plaintext.

---

# 99. Security Review Checklist

Before considering production release:

- [ ] HTTPS/WSS enforced
- [ ] authentication tested
- [ ] refresh rotation tested
- [ ] authorization on every resource
- [ ] device revocation tested
- [ ] rate limiting enabled
- [ ] payload limits enabled
- [ ] WebSocket origin/auth strategy reviewed
- [ ] SQL injection protections verified
- [ ] password hashing reviewed
- [ ] secrets externalized
- [ ] logs inspected for sensitive data
- [ ] E2EE protocol reviewed
- [ ] private keys remain client-side
- [ ] media encryption behavior reviewed
- [ ] object storage private
- [ ] signed URLs short-lived
- [ ] database backups encrypted
- [ ] restore procedure tested
- [ ] dependency vulnerabilities reviewed
- [ ] account/session abuse cases tested
- [ ] race tests executed
- [ ] load/backpressure behavior tested

---

# 100. Backup and Recovery

PostgreSQL needs automated backups.

Object storage needs appropriate durability/backup policy.

Redis should not be the only place durable message state exists.

Define:

- backup schedule
- retention
- encryption
- restore test procedure
- recovery point expectations

A backup that has never been restored in testing is not a verified backup strategy.

---

# 101. Observability

Production should make it possible to answer:

- Is the API healthy?
- Can it reach PostgreSQL?
- Can it reach Redis?
- How many WebSocket users are connected?
- Are message writes failing?
- Are sends becoming slow?
- Are push notifications failing?
- Is the database pool exhausted?
- Is Redis unavailable?
- Are worker retries increasing?

Do this without exposing private message contents.

---

# 102. Performance Targets

Do not optimize without measurements.

Initial technical goals:

- efficient DB connection pooling
- no N+1 queries in conversation lists
- bounded WebSocket memory
- cursor pagination
- batched receipt operations
- low allocation in hot realtime paths
- predictable query indexes

Use benchmarks/profiling if a bottleneck is observed.

---

# 103. Conversation List Query

Conversation listing should eventually provide enough metadata for Flutter to render:

```text
conversation_id
type
participant summary
last_message metadata/ciphertext envelope if needed
last_message_at
unread count or read cursor metadata
mute state
archive state
```

Be careful: the server cannot generate plaintext previews for E2EE messages.

The Flutter client may decrypt locally and cache previews.

---

# 104. Unread Counts

Possible approaches:

1. derive from last-read cursor
2. maintain counters transactionally

Start with correctness over optimization.

For modest personal usage, derive with indexed queries if performance is acceptable.

Avoid counters that can silently drift without reconciliation.

---

# 105. Multi-Device Behavior

Each user may have multiple devices.

Requirements:

- each device has identity
- each device can have its own E2EE key bundle
- device may be independently revoked
- sender may need encrypted envelopes for each recipient device
- sender's other devices may require synchronization
- device list changes must be visible to clients

Security UI should eventually let users inspect active devices.

---

# 106. Device Revocation

When device is revoked:

- active sessions for device revoked
- future token refresh rejected
- active WebSocket disconnected
- device removed from encryption destination set
- public prekeys no longer distributed
- push token disabled

Do not delete historical message sender-device references.

---

# 107. Sender Multi-Device Sync

If User A sends from Device A1, Device A2 may need the message for consistent history.

The encryption design must account for sender's own linked devices.

Do not assume `sender == one physical device`.

---

# 108. WebSocket Horizontal Scaling

Single instance:

```text
Flutter → Go instance
```

Multiple instances:

```text
User A → Go A
             ↘
              Redis routing/fanout
             ↗
User B → Go B
```

Each instance owns its local sockets.

Cross-instance event routing uses Redis or another broker.

Durable messages remain PostgreSQL-backed.

---

# 109. Presence Horizontal Scaling

Maintain ephemeral presence keyed by device/connection with TTL.

A user is online while at least one valid device lease exists.

Use heartbeats/TTL so crashed servers do not leave users online forever.

---

# 110. Worker Process

A worker binary may handle:

- transactional outbox
- push notification delivery
- attachment cleanup
- expired messages
- token/session cleanup
- audit retention
- future background jobs

The worker must use bounded concurrency and graceful shutdown.

---

# 111. Scheduled Cleanup Jobs

Potential jobs:

```text
expire sessions
remove obsolete refresh tokens
cleanup orphan media
expire typing/presence automatically via Redis TTL
cleanup expired messages
cleanup stale upload intents
prune obsolete one-time prekeys if protocol requires
```

Every cleanup operation must be safe to retry.

---

# 112. Message Sending Transaction

Recommended internal pseudoflow:

```text
SendMessage(ctx, actor, input)

1. Validate input
2. Load conversation
3. Verify actor membership
4. Verify actor device
5. Apply block policy
6. Validate reply target
7. Check existing by (device_id, client_message_id)
8. Begin transaction
9. Re-check/create idempotently under DB constraint
10. Insert message
11. Attach finalized attachments
12. Update conversation last_message_at
13. Insert outbox event if needed
14. Commit
15. Return message
```

Database uniqueness remains the final race-condition guard.

---

# 113. Idempotent Race Handling

Two duplicate requests can arrive simultaneously.

Correct design:

```text
request A ─┐
           ├─ both attempt insert
request B ─┘
           ↓
unique constraint
           ↓
one succeeds
one detects conflict
           ↓
load existing message
           ↓
return same result
```

Do not implement:

```text
SELECT exists
then INSERT
```

as the only protection because it races.

---

# 114. REST/WebSocket Shared Services

Transport logic must call the same application service.

Bad:

```text
HTTP message service
WebSocket message service
```

Good:

```text
messages.Service.Send(...)
        ↑          ↑
      REST         WS
```

This avoids inconsistent authorization/idempotency.

---

# 115. Presence Privacy Settings

Later support per-user settings such as:

```text
last_seen_visibility
online_visibility
read_receipts_enabled
```

Do not tightly couple presence storage to public visibility.

Store actual ephemeral state separately from policy deciding who may see it.

---

# 116. Notification Privacy Settings

Possible settings:

```text
push_enabled
show_sender
show_preview
mute_conversation
```

Because backend does not know plaintext with correct E2EE, message previews should normally be generated locally.

---

# 117. API Response Timestamps

Use RFC 3339 UTC.

Example:

```text
2026-08-12T07:22:15.123Z
```

Do not return server-local timezone timestamps.

Flutter is responsible for local display formatting.

---

# 118. Soft Delete

Use soft delete/tombstone when historical references matter.

Do not break:

- replies
- receipts
- audit references
- sync cursors

A deleted message may return minimal tombstone metadata:

```json
{
  "id": "...",
  "deleted": true
}
```

---

# 119. Data Ownership

Every query must be designed with ownership in mind.

For example:

Bad:

```sql
SELECT * FROM messages WHERE id = $1
```

followed by forgotten authorization.

Better repository/service flow ensures conversation ownership/membership is checked before returning data.

Defense in depth is preferred.

---

# 120. Admin Access

Initial personal messenger should avoid a broad content admin panel.

If admin functionality is introduced:

- admin authentication separated logically
- least privilege
- no ability to decrypt E2EE conversations
- security actions audited
- admin APIs not exposed unnecessarily

Server operators should not gain plaintext message access simply because they are administrators.

---

# 121. Moderation Implications

For a personal private messenger, server-side content moderation is not part of MVP.

If the product later becomes public/multi-user at scale, E2EE abuse-reporting design must be considered separately.

Do not weaken encryption by quietly adding server plaintext access.

---

# 122. Protocol Compatibility

Flutter and Go must share a documented protocol.

Every contract change should answer:

- Will old clients keep working?
- What does an old client do with a new field?
- What does the server do with an unknown optional field?
- Is an app upgrade required?

Prefer additive changes.

---

# 123. Feature Flags

Use feature flags sparingly for risky staged features.

Examples:

```text
ENABLE_MESSAGE_EDIT
ENABLE_MEDIA_UPLOAD
ENABLE_READ_RECEIPTS
ENABLE_E2EE_V2
```

Flags must not become permanent architecture branches.

Security requirements cannot be disabled casually via flags in production.

---

# 124. Development Phases

Implementation should proceed in phases.

## Phase 0 — Foundation

- repository bootstrap
- configuration
- logging
- PostgreSQL
- Redis
- migrations
- health endpoints
- graceful shutdown
- Docker
- CI skeleton

## Phase 1 — Auth and devices

- users
- registration/login
- access tokens
- refresh tokens
- sessions
- device registration
- revocation
- auth middleware
- tests

## Phase 2 — Direct conversations

- conversation schema
- conversation members
- create/reuse direct conversation
- list/detail
- authorization
- tests

## Phase 3 — Core realtime messaging

- WebSocket auth
- connection hub
- message.send
- PostgreSQL persistence
- message.ack
- recipient message.new
- idempotency
- message history
- reconnect handling
- tests

## Phase 4 — Receipts and realtime UX

- delivered
- read
- typing
- presence
- multi-device connections
- tests

## Phase 5 — E2EE integration

- choose vetted protocol/library
- device identity public keys
- prekey bundle APIs
- encryption envelope schema
- device-change handling
- client encryption/decryption
- backend ciphertext-only validation
- protocol tests

## Phase 6 — Media

- object storage
- upload authorization
- attachment schema
- client-side media encryption
- finalize upload
- cleanup
- tests

## Phase 7 — Notifications

- push token registration
- FCM/APNs adapter
- outbox/background delivery
- privacy-safe payloads
- retries
- tests

## Phase 8 — Hardening

- rate limiting
- security review
- load tests
- backpressure tests
- observability
- backup/restore test
- dependency audit
- deployment docs

Do not jump directly to advanced features while core send/reconnect/idempotency remains unreliable.

---

# 125. MVP Acceptance Flow

The first meaningful milestone is successful only when this complete scenario works:

```text
User A registers/logs in
        ↓
User B registers/logs in
        ↓
A creates direct conversation with B
        ↓
A opens WebSocket
        ↓
B opens WebSocket
        ↓
A sends encrypted message
        ↓
backend stores ciphertext exactly once
        ↓
A receives sent acknowledgement
        ↓
B receives message in realtime
        ↓
B confirms delivered
        ↓
A sees delivered
        ↓
B reads conversation
        ↓
B submits read cursor
        ↓
A sees read
        ↓
A disconnects/reconnects
        ↓
history remains consistent
```

The scenario must also work when A retries the same send because the acknowledgement was lost.

---

# 126. Offline Acceptance Flow

Required later in core MVP:

```text
B offline
    ↓
A sends message
    ↓
server durably stores
    ↓
A receives sent
    ↓
push/wakeup may be scheduled
    ↓
B reconnects
    ↓
B syncs missed messages
    ↓
B acknowledges delivered/read
```

WebSocket absence must never cause message loss.

---

# 127. Security Acceptance Flow

Required:

```text
User C obtains conversation UUID for A/B
    ↓
C requests history
    ↓
403 / safe not-found behavior
```

Also:

```text
revoked device tries WebSocket reconnect
    ↓
rejected
```

And:

```text
attacker replays same refresh token after rotation
    ↓
reuse detected
    ↓
affected session/token family revoked
```

---

# 128. Failure Scenarios to Design Explicitly

The system must handle:

- PostgreSQL unavailable
- Redis unavailable
- object storage unavailable
- push provider unavailable
- WebSocket disconnect mid-send
- sender retries after lost ack
- recipient disconnects before receive
- duplicate receipt
- stale access token
- revoked device
- message insert succeeds but async notification fails
- API instance crashes after DB commit but before ack
- slow recipient
- malformed encryption envelope
- attachment uploaded but message not sent
- app reinstalled/new device introduced

No scenario should produce silent duplicate durable messages.

---

# 129. Redis Failure Policy

Core durable message sending should remain understandable if Redis fails.

Preferred behavior:

- PostgreSQL persistence is authoritative.
- Realtime cross-instance delivery may degrade.
- Client reconnect/sync recovers missed messages.
- API should not falsely claim durable message failure after a successful DB commit solely because optional realtime fanout failed.

Exact behavior depends on final topology and outbox design.

---

# 130. PostgreSQL Failure Policy

If message persistence cannot be confirmed:

- do not emit `sent` acknowledgement
- return/send retryable server error
- client retains local pending message
- client retries using same `client_message_id`

This is why idempotency is mandatory.

---

# 131. Event Delivery Semantics

Define semantics explicitly:

### Client → message service

At-least-once attempts are expected because the client may retry.

Database idempotency converts duplicate attempts into exactly-one durable message record from the user's perspective.

### Server → online socket

Best-effort realtime delivery.

Durable recovery is through history synchronization.

Do not incorrectly claim exactly-once network delivery.

---

# 132. Sync API

A later explicit sync endpoint may be:

```text
GET /api/v1/sync?cursor=...
```

It may return:

- conversation changes
- message changes
- receipt changes
- device/key changes

Do not introduce a complex global sync protocol until basic per-conversation sync is stable.

---

# 133. Local Flutter Responsibilities

Backend agents must understand client boundaries.

Flutter is responsible for:

- local encrypted database/cache
- optimistic UI
- generating `client_message_id`
- E2EE encryption/decryption
- secure storage of private keys
- reconnect logic
- local message status
- local notifications where appropriate
- rendering decrypted previews
- upload encryption
- device key generation

Go backend is responsible for durable coordination and authorization, not client private-key custody.

---

# 134. Server Responsibilities

Go backend is responsible for:

- identity/authentication
- sessions
- device registry
- access control
- conversation membership
- durable ciphertext storage
- message idempotency
- realtime routing
- receipts
- presence infrastructure
- encrypted attachment coordination
- public crypto key bundle distribution
- push wakeups
- audit/security controls

---

# 135. Naming Conventions

Use consistent names across:

- DB
- JSON
- Go
- docs

JSON:

```text
snake_case
```

Go:

```text
PascalCase exported
camelCase internal
```

SQL:

```text
snake_case
```

WebSocket event types:

```text
domain.action
```

Examples:

```text
message.send
message.new
receipt.read
typing.started
presence.updated
```

---

# 136. Time and Clock Abstraction

Time-sensitive services should be testable.

Where useful, define:

```go
type Clock interface {
    Now() time.Time
}
```

This helps test:

- token expiry
- message edit windows
- disappearing messages
- retry schedules

Do not abstract time everywhere without need.

---

# 137. ID Generation

Prefer UUIDs generated securely.

For messages, distinguish:

```text
client_message_id — generated by Flutter
message_id        — authoritative backend ID
```

Never replace one with the other.

The pair enables optimistic UI reconciliation and retry.

---

# 138. Attachment Idempotency

Uploads should also have idempotency.

The client may provide:

```text
client_upload_id
```

Retrying initialization should not create uncontrolled duplicate orphan objects.

Finalize attachment only after expected object metadata is verified.

---

# 139. API Authentication Middleware

Middleware responsibilities:

- parse credential
- verify signature
- verify expiry
- extract session/device identity
- optionally validate session security state
- attach typed actor to context

Handlers should retrieve an authenticated `Actor`, not reparse tokens.

Example concept:

```go
type Actor struct {
    UserID    uuid.UUID
    DeviceID  uuid.UUID
    SessionID uuid.UUID
}
```

---

# 140. WebSocket Authentication

A WebSocket connection is long-lived.

Token validity can change after connection.

The system must support:

- session revocation disconnect
- device revocation disconnect
- token expiry policy
- reauthentication/reconnect as necessary

Do not assume successful initial upgrade authorizes a connection forever.

---

# 141. Session Revocation Broadcast

When logout/revoke happens:

```text
DB session revoked
    ↓
Redis/local event
    ↓
find active socket(s)
    ↓
send session.revoked
    ↓
close connection
```

Even if immediate socket notification fails, future requests/refreshes must reject the revoked session.

---

# 142. Direct Conversation Uniqueness

Direct conversation creation is prone to race conditions.

If A and B simultaneously create a chat, the database must prevent two active direct conversations if product rules require one.

A canonical pair identifier can be derived from sorted participant IDs and uniquely constrained.

Do not rely only on application-level `find then insert`.

---

# 143. Database Privacy

Use separate database credentials by environment.

Production DB:

- not publicly exposed
- encrypted connections where topology requires
- least-privileged app user
- migrations may use a separate privileged role
- backups protected

---

# 144. Object Storage Privacy

Bucket/container must be private.

Do not expose predictable public media URLs.

Use:

- authenticated proxy
- or short-lived signed URLs

Encrypted object names should be non-guessable.

Never include user plaintext message content in object names.

---

# 145. Push Token Protection

Push tokens are credentials-like identifiers.

Do not expose them through APIs.

Store them securely.

Only the owning device may register/update its push token.

---

# 146. User Enumeration Protection

Login/recovery endpoints should avoid unnecessary confirmation that a particular private account exists.

Rate limits and generic responses should be considered.

For a personal deployment with manually provisioned users, registration can be disabled entirely.

---

# 147. Personal-Only Deployment Mode

Because the app is initially for private use, support an optional configuration:

```text
REGISTRATION_MODE=closed
```

Modes might be:

```text
open
invite_only
closed
```

For maximum privacy, `closed` or `invite_only` is preferred initially.

Do not hardcode a single user into business logic.

---

# 148. Invite System — Optional

If invite-only mode is implemented:

```text
invites
id
code_hash
created_by
expires_at
max_uses
uses
revoked_at
created_at
```

Store invite codes hashed when feasible.

This is optional and should not delay messaging MVP.

---

# 149. No Server-Side Plaintext Search

Because the backend should not know message plaintext, do not add a normal server endpoint like:

```text
GET /messages/search?q=hello
```

Plaintext search belongs in Flutter's local decrypted index unless a privacy-preserving approach is deliberately designed later.

---

# 150. No Plaintext AI Processing

Do not send private message plaintext to AI APIs or analytics services from the backend.

Any future AI feature must be explicitly designed with user consent and privacy boundaries.

---

# 151. Data Export

Future user export should contain only data the server legitimately possesses.

Do not pretend server can export decrypted conversation bodies if E2EE is correctly designed.

Client-assisted export may be required.

---

# 152. Code Generation

Generated code is allowed for:

- OpenAPI clients/types
- SQL query tooling if adopted
- mocks
- protobuf if introduced later

Generated files must be clearly marked.

Do not manually edit generated files.

Generation commands must be reproducible.

---

# 153. Pull Request / Agent Change Summary

Every substantial agent change should leave a concise summary containing:

```text
What changed
Why
Schema/migrations
API changes
WebSocket changes
Security impact
Tests added
Commands run
Known limitations
```

This may be in commit/PR output rather than source code.

---

# 154. Commit Discipline

Prefer focused commits.

Examples:

```text
feat(auth): add rotating refresh sessions
feat(chat): add idempotent message persistence
feat(ws): add authenticated connection hub
feat(receipts): add conversation read cursors
feat(media): add encrypted upload lifecycle
test(chat): cover duplicate send retry
fix(ws): bound outbound connection queue
```

Avoid massive unrelated commits.

---

# 155. Agent Must Not Over-Engineer

Do not introduce:

- Kubernetes for local MVP
- Kafka without demonstrated need
- event sourcing for normal chat persistence
- dozens of microservices
- CQRS layers with no benefit
- custom crypto
- generic plugin architecture
- complex service mesh

The desired result is a clean production-quality modular monolith.

---

# 156. Agent Must Not Under-Engineer

Also do not simplify away:

- authorization
- idempotency
- DB constraints
- graceful shutdown
- retries
- WebSocket backpressure
- device revocation
- secure token storage
- E2EE boundary
- migrations
- testing
- observability

These are core correctness requirements.

---

# 157. Initial Implementation Priority

When starting from an empty repository, implement in this exact general priority:

```text
1. Foundation
2. Database migrations
3. Users/auth/sessions/devices
4. Direct conversations
5. Message persistence
6. WebSocket transport
7. Message acknowledgement + retry
8. Reconnect/history
9. Delivered/read
10. Presence/typing
11. E2EE protocol integration
12. Media
13. Push notifications
14. Hardening
```

Authentication can be implemented before the final E2EE protocol because they solve different trust problems.

---

# 158. Production Readiness Gate

Do not describe the backend as production-ready until:

- [ ] all critical auth tests pass
- [ ] all ownership tests pass
- [ ] duplicate-send tests pass
- [ ] reconnect tests pass
- [ ] WebSocket backpressure tested
- [ ] race detector reviewed
- [ ] logs contain no sensitive plaintext
- [ ] migrations tested
- [ ] PostgreSQL backup/restore tested
- [ ] Redis failure behavior understood
- [ ] TLS deployment documented
- [ ] session/device revocation works
- [ ] E2EE protocol is vetted
- [ ] private keys stay on device
- [ ] attachment privacy reviewed
- [ ] push payload privacy reviewed
- [ ] monitoring/health available
- [ ] dependency/security scan reviewed

---

# 159. Suggested First API Contract

Minimum first REST surface:

```text
POST /api/v1/auth/register
POST /api/v1/auth/login
POST /api/v1/auth/refresh
POST /api/v1/auth/logout

GET  /api/v1/me

GET  /api/v1/devices
DELETE /api/v1/devices/:id

POST /api/v1/conversations
GET  /api/v1/conversations
GET  /api/v1/conversations/:id

GET  /api/v1/conversations/:id/messages
```

WebSocket:

```text
GET /ws

C→S message.send
S→C message.ack
S→C message.new

C→S message.delivered
S→C receipt.delivered

C→S message.read
S→C receipt.read

C→S typing.start
C→S typing.stop
S→C typing.started
S→C typing.stopped
```

This surface is enough for the first Flutter chat implementation.

---

# 160. Suggested First Database Migration Scope

First migrations should create:

```text
users
devices
sessions
conversations
conversation_members
messages
message_receipts
user_blocks
audit_events
```

Crypto/prekey and attachment tables may be separate migrations once those modules begin.

---

# 161. Example Backend Boot Sequence

```text
load config
    ↓
initialize logger
    ↓
connect PostgreSQL
    ↓
verify PostgreSQL
    ↓
connect Redis
    ↓
initialize repositories
    ↓
initialize services
    ↓
initialize WebSocket hub
    ↓
initialize HTTP router
    ↓
start workers
    ↓
start HTTP server
    ↓
wait for signal
    ↓
graceful shutdown
```

Application wiring belongs in `internal/app` / `cmd`, not scattered across domain packages.

---

# 162. Example Message Service Interface

Conceptual only:

```go
type Service interface {
    Send(ctx context.Context, actor Actor, input SendMessageInput) (Message, error)
    List(ctx context.Context, actor Actor, conversationID uuid.UUID, page PageRequest) (MessagePage, error)
    MarkDelivered(ctx context.Context, actor Actor, input DeliveryInput) error
    MarkRead(ctx context.Context, actor Actor, input ReadInput) error
    Edit(ctx context.Context, actor Actor, input EditMessageInput) (Message, error)
    Delete(ctx context.Context, actor Actor, input DeleteMessageInput) error
}
```

Do not force an interface if only one concrete consumer exists and no test boundary benefits. Interfaces should live near the consumer that needs abstraction.

---

# 163. Example Repository Responsibilities

Message repository may support:

```text
FindByClientMessageID
Insert
GetByID
ListConversationMessages
InsertReceipt
UpdateReadCursor
InsertRevision
Tombstone
```

Repository should not decide whether a user is allowed to send a message.

That is service/domain responsibility.

---

# 164. Pagination Response

Example:

```json
{
  "data": [
    {
      "id": "uuid",
      "client_message_id": "uuid",
      "conversation_id": "uuid",
      "sender_user_id": "uuid",
      "sender_device_id": "uuid",
      "message_type": "text",
      "ciphertext": "...",
      "encryption_version": 1,
      "server_received_at": "..."
    }
  ],
  "meta": {
    "next_cursor": "...",
    "has_more": true
  }
}
```

Do not include sensitive server internals.

---

# 165. Conversation Authorization Example

Service sequence:

```text
actor authenticated
    ↓
conversation exists
    ↓
membership exists and active
    ↓
operation permitted
```

Depending on privacy policy, unauthorized access can return a generic not-found instead of revealing conversation existence.

Choose a consistent policy.

---

# 166. Development Logging vs Production Logging

Development may include more diagnostic fields.

Production must remain privacy-safe.

Never enable logging that prints full request bodies for message/crypto/auth endpoints.

HTTP body logging middleware is forbidden unless it has strict endpoint-specific redaction.

---

# 167. Panic Recovery

Gin/server should recover from unexpected panics at the request boundary.

Requirements:

- log request ID and stack internally
- return generic error
- do not expose stack to client

Panic recovery is not a substitute for normal error handling.

---

# 168. WebSocket Panic/Error Isolation

One bad connection/event must not crash the process.

Each connection loop should:

- validate
- recover appropriately if necessary
- close malformed/broken client
- preserve server stability

Do not catch and ignore systemic failures.

---

# 169. Rate-Limited Error

For rate limits:

HTTP:

```text
429 Too Many Requests
```

Error code:

```text
rate_limited
```

Include retry hints where safe and useful.

WebSocket can send structured error and optionally close on sustained abuse.

---

# 170. Abuse Resource Limits

Protect server from:

- connection floods
- oversized frames
- rapid connect/disconnect loops
- huge conversation pagination
- attachment upload spam
- typing event floods
- receipt floods
- expensive key-bundle scraping

Personal-use deployment still requires basic resource safety.

---

# 171. Reverse Proxy Requirements

Proxy must support WebSocket upgrades.

Configure:

- HTTPS
- forwarding headers
- WebSocket upgrade
- idle timeouts compatible with heartbeat
- request size limits
- rate limit where useful

Only trust forwarded IP headers from known proxies.

---

# 172. Deployment Topology — Initial

Recommended:

```text
Internet
   ↓
Cloudflare or DNS/TLS edge (optional)
   ↓
Nginx
   ↓
Go API
   ├── PostgreSQL
   ├── Redis
   └── S3/MinIO
```

Push provider is outbound only.

Database and Redis should not be directly exposed to the public internet.

---

# 173. Environment Separation

Use separate:

```text
development
test
staging
production
```

Do not share production database/object bucket with development.

Use separate cryptographic/server secrets by environment.

---

# 174. Staging

Before production, staging should test:

- migrations
- TLS
- WebSocket proxy
- push provider
- object storage
- reconnect behavior
- mobile background/foreground behavior

---

# 175. Load Testing

Before wider usage, simulate:

- concurrent WebSockets
- burst message sends
- reconnect storm
- recipient offline backlog
- slow consumers
- large history pagination
- media upload initialization

Measure before tuning.

---

# 176. Profiling

When performance problems exist, use Go's profiling/diagnostic tooling rather than guessing.

Do not expose profiling endpoints publicly in production.

---

# 177. Data Consistency Principles

Durable order of importance:

```text
PostgreSQL state
    >
Redis ephemeral state
    >
WebSocket transient delivery
    >
push notification
```

If components disagree, clients should be able to reconcile from durable server history.

---

# 178. Message Privacy Principle

The backend must be useful even if message content is opaque.

Any feature proposal requiring server plaintext must be challenged and documented before implementation.

---

# 179. Threat Model — Minimum

Consider threats from:

- stolen access token
- stolen refresh token
- compromised old device
- malicious authenticated user
- database leak
- Redis leak
- object storage leak
- server log leak
- network attacker
- replayed requests
- enumeration
- brute-force login
- compromised push token
- accidental admin access

E2EE reduces impact of some server-side leaks but does not replace secure authentication or metadata protection.

---

# 180. Security Model Boundaries

Protect against:

### Network observer

TLS.

### Database leak

Password hashing, hashed refresh tokens, E2EE ciphertext, protected secrets.

### Server operator reading messages

E2EE with device-held private keys.

### Stolen logged-in device

Device lock/secure storage/client protections; server provides revocation.

### Malicious conversation participant

Cryptography cannot prevent an intended recipient from copying plaintext after decryption.

Document these boundaries honestly.

---

# 181. Future Group Chat Compatibility

Do not implement groups now, but avoid assumptions such as:

```text
conversation always has exactly 2 members
```

Only direct-conversation-specific services should assume two participants.

Generic message tables should remain conversation-based.

---

# 182. Future Calls Compatibility

Voice/video calling will likely use WebRTC and separate signaling.

Current WebSocket infrastructure may later carry signaling events, but do not contaminate message persistence with call signaling now.

---

# 183. Future Web Client Compatibility

Keep API standards-based.

Do not make backend depend on Flutter-specific serialization quirks.

Protocol should be usable by:

- Flutter Android
- Flutter iOS
- future web
- future desktop

---

# 184. Formatting and Static Analysis

At minimum run:

```bash
gofmt
go vet ./...
go test ./...
```

Add a maintained linter configuration as the repository matures.

Do not silence lint issues globally to avoid fixing code.

---

# 185. Race Detection

Realtime connection code is high-risk for races.

Run:

```bash
go test -race ./...
```

regularly and in CI where feasible.

Any reported race must be understood, not ignored.

---

# 186. Security Tests Must Fail Closed

If authorization dependency fails unexpectedly, do not default to allowing access.

If session validation cannot be completed, reject.

If encryption envelope cannot be validated structurally, reject malformed payload.

If object ownership cannot be confirmed, reject.

---

# 187. API Compatibility Tests

For important contracts, snapshot/schema tests can ensure fields are not accidentally renamed.

Flutter and Go development should use shared documented examples.

---

# 188. Documentation Must Stay Current

When changing:

- route → update OpenAPI/docs
- WS event → update `docs/websocket.md`
- DB behavior → migration/schema docs
- auth → `docs/security.md`
- E2EE → `docs/encryption.md`
- architecture → `docs/architecture.md`

Outdated docs are considered a defect.

---

# 189. README Expectations

`README.md` should explain:

- project purpose
- prerequisites
- environment setup
- starting dependencies
- migrations
- running server
- running tests
- main architecture links

Do not duplicate the entirety of `AGENT.md`.

---

# 190. Agent Decision Hierarchy

When implementation choices conflict, prioritize:

```text
1. Security
2. Privacy
3. Data correctness
4. Reliability
5. Maintainability
6. Simplicity
7. Performance
8. Developer convenience
```

Performance can move higher only when measured requirements justify it.

---

# 191. Questions an Agent Must Resolve Before E2EE Coding

Before implementing actual encryption protocol code, explicitly determine:

- which reviewed protocol is used?
- which maintained Flutter library supports it?
- which server-side public-key bundle format is required?
- how are device identity changes verified?
- how are prekeys replenished?
- how are multiple recipient devices handled?
- how are sender-linked devices handled?
- how are backups/key recovery handled?
- what is the device verification UX?
- how is protocol migration/versioning handled?

Until these are resolved, backend crypto code should only create clean interfaces/data boundaries, not homemade algorithms.

---

# 192. Recommended Privacy-Friendly MVP Deployment

For initial personal use:

```text
registration = invite_only or closed
admin surface = minimal
analytics = disabled
message plaintext logs = impossible/forbidden
DB = private network
Redis = private network
object storage = private
TLS = mandatory
E2EE = enabled before sensitive real conversations
backups = encrypted
```

---

# 193. First Agent Assignment

If this repository is empty, the first coding assignment should be:

> Bootstrap the Go backend foundation only. Create the modular project structure, typed configuration, structured logging, PostgreSQL pool, Redis client, health endpoints, graceful shutdown, Docker Compose, migrations framework, Makefile, test setup, and CI-ready commands. Do not implement messaging business features yet. Keep dependencies minimal and document how to run the service.

After that, implement authentication/devices.

---

# 194. Second Agent Assignment

> Implement users, secure password authentication, rotating refresh sessions, device registration/revocation, authentication middleware, audit events for security actions, PostgreSQL migrations, integration tests, and API documentation. Do not implement conversations yet.

---

# 195. Third Agent Assignment

> Implement direct conversations with transactional duplicate prevention, membership authorization, list/detail endpoints, pagination, block checks, migrations, and integration tests. Do not implement group chat.

---

# 196. Fourth Agent Assignment

> Implement durable idempotent message persistence and history APIs. Every send must use `client_message_id` scoped to sender device. Add database uniqueness, message authorization, cursor pagination, reply validation, tests for retries/races, and a transport-neutral `messages.Service`.

---

# 197. Fifth Agent Assignment

> Implement authenticated WebSocket connectivity with a bounded connection hub, heartbeat, read/write pumps, graceful shutdown, payload limits, `message.send`, `message.ack`, and `message.new`. Reuse the existing message service; never create separate WebSocket business logic. Add realtime integration tests and reconnect tests.

---

# 198. Sixth Agent Assignment

> Implement delivered/read receipts, conversation read cursor, typing indicators, presence, multi-device connection behavior, Redis-backed cross-instance realtime routing where required, and tests. Preserve PostgreSQL as durable truth and Redis as ephemeral infrastructure.

---

# 199. Seventh Agent Assignment

> Finalize and integrate a vetted E2EE protocol. The Flutter client generates/holds private keys and encrypts/decrypts messages. The Go backend stores and distributes only required public key material and ciphertext envelopes. Do not invent cryptography. Add protocol versioning and multi-device handling.

---

# 200. Final Principle

This project is not successful because it visually resembles WhatsApp.

It is successful when:

- messages are not lost
- retries do not create duplicates
- unauthorized users cannot access conversations
- compromised/revoked sessions stop working
- reconnects recover correctly
- slow clients cannot crash the server
- sensitive logs remain clean
- the server does not require private plaintext
- the architecture remains understandable
- tests prove the critical behavior

**Build the smallest system that satisfies these guarantees, then add features deliberately.**
