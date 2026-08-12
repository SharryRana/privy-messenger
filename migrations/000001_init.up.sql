BEGIN;

-- Enable pgcrypto for gen_random_uuid() and crypto functions.
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ── users ─────────────────────────────────────────────────────────────────────
-- At least one of username / email / phone must be non-null (identity check).
-- Passwords are never stored in plaintext; password_hash holds the Argon2id hash.
CREATE TABLE users (
    id               UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    username         VARCHAR(64)  UNIQUE,
    email            VARCHAR(320) UNIQUE,
    phone            VARCHAR(32)  UNIQUE,
    display_name     VARCHAR(128) NOT NULL,
    avatar_key       TEXT,
    password_hash    TEXT,
    account_status   VARCHAR(16)  NOT NULL DEFAULT 'active',
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    last_active_at   TIMESTAMPTZ,

    CONSTRAINT users_account_status_check
        CHECK (account_status IN ('active', 'disabled', 'deleted')),

    -- Enforce at least one login identity.
    CONSTRAINT users_identity_check
        CHECK (username IS NOT NULL OR email IS NOT NULL OR phone IS NOT NULL)
);

CREATE INDEX idx_users_email         ON users (lower(email))  WHERE email   IS NOT NULL;
CREATE INDEX idx_users_phone         ON users (phone)          WHERE phone   IS NOT NULL;
CREATE INDEX idx_users_account_status ON users (account_status);

-- ── devices ───────────────────────────────────────────────────────────────────
-- Each user may own multiple devices. Revoking a device does not delete it;
-- historical sender_device_id references in messages remain intact.
CREATE TABLE devices (
    id                   UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id              UUID         NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    device_name          VARCHAR(128) NOT NULL,
    platform             VARCHAR(32)  NOT NULL,
    device_public_key    TEXT         NOT NULL,
    identity_key_version INTEGER      NOT NULL DEFAULT 1,
    trusted_at           TIMESTAMPTZ,
    revoked_at           TIMESTAMPTZ,
    last_seen_at         TIMESTAMPTZ,
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT devices_platform_check
        CHECK (platform IN ('android', 'ios', 'web', 'desktop', 'other'))
);

CREATE INDEX idx_devices_user_id      ON devices (user_id);
CREATE INDEX idx_devices_user_revoked ON devices (user_id, revoked_at);

-- ── sessions ──────────────────────────────────────────────────────────────────
-- Refresh tokens are stored only as an Argon2id hash. Raw tokens are never
-- persisted. The unique constraint on refresh_token_hash enables reuse detection.
CREATE TABLE sessions (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID        NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    device_id           UUID        NOT NULL REFERENCES devices(id) ON DELETE RESTRICT,
    refresh_token_hash  TEXT        NOT NULL UNIQUE,
    expires_at          TIMESTAMPTZ NOT NULL,
    revoked_at          TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at        TIMESTAMPTZ,
    ip_hash             TEXT,
    user_agent          TEXT
);

CREATE INDEX idx_sessions_user_id    ON sessions (user_id);
CREATE INDEX idx_sessions_user_active ON sessions (user_id, revoked_at, expires_at);

-- ── conversations ─────────────────────────────────────────────────────────────
-- canonical_participant_key is set by the application to prevent duplicate
-- direct conversations. It is derived from LEAST(a::text, b::text) || ':' ||
-- GREATEST(a::text, b::text) for direct conversations.
CREATE TABLE conversations (
    id                        UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    type                      VARCHAR(32) NOT NULL DEFAULT 'direct',
    created_by                UUID        NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    canonical_participant_key TEXT        UNIQUE,
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_message_at           TIMESTAMPTZ,

    CONSTRAINT conversations_type_check
        CHECK (type IN ('direct'))
        -- 'group' will be added in a future migration when group chat is built.
);

CREATE INDEX idx_conversations_created_by  ON conversations (created_by);
CREATE INDEX idx_conversations_last_message ON conversations (last_message_at DESC NULLS LAST);

-- ── conversation_members ──────────────────────────────────────────────────────
-- (conversation_id, user_id) is the primary key.
-- last_read_message_id tracks the read cursor; updates must not move it backward.
CREATE TABLE conversation_members (
    conversation_id      UUID        NOT NULL REFERENCES conversations(id) ON DELETE RESTRICT,
    user_id              UUID        NOT NULL REFERENCES users(id)          ON DELETE RESTRICT,
    joined_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    left_at              TIMESTAMPTZ,
    last_read_message_id UUID,
    last_read_at         TIMESTAMPTZ,
    archived_at          TIMESTAMPTZ,
    muted_until          TIMESTAMPTZ,

    PRIMARY KEY (conversation_id, user_id)
);

CREATE INDEX idx_conversation_members_user ON conversation_members (user_id, conversation_id);

-- ── messages ──────────────────────────────────────────────────────────────────
-- ciphertext is stored as TEXT (base64-encoded E2EE payload from the client).
-- The UNIQUE constraint on (sender_device_id, client_message_id) is the
-- database-level idempotency guard; application logic alone is not sufficient.
CREATE TABLE messages (
    id                    UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    client_message_id     UUID        NOT NULL,
    conversation_id       UUID        NOT NULL REFERENCES conversations(id) ON DELETE RESTRICT,
    sender_user_id        UUID        NOT NULL REFERENCES users(id)          ON DELETE RESTRICT,
    sender_device_id      UUID        NOT NULL REFERENCES devices(id)        ON DELETE RESTRICT,
    message_type          VARCHAR(32) NOT NULL,
    ciphertext            TEXT        NOT NULL,
    encryption_version    INTEGER     NOT NULL DEFAULT 1,
    envelope_metadata     JSONB       NOT NULL DEFAULT '{}',
    reply_to_message_id   UUID        REFERENCES messages(id) ON DELETE SET NULL,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    server_received_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    edited_at             TIMESTAMPTZ,
    deleted_at            TIMESTAMPTZ,
    expires_at            TIMESTAMPTZ,

    CONSTRAINT messages_type_check CHECK (
        message_type IN ('text', 'image', 'video', 'audio', 'voice', 'file', 'system')
    ),

    -- Primary idempotency constraint: one durable record per (device, client_id).
    CONSTRAINT messages_idempotency UNIQUE (sender_device_id, client_message_id)
);

CREATE INDEX idx_messages_conversation_created   ON messages (conversation_id, created_at DESC);
CREATE INDEX idx_messages_conversation_id        ON messages (conversation_id, id);
CREATE INDEX idx_messages_sender_user            ON messages (sender_user_id,  created_at DESC);
CREATE INDEX idx_messages_sender_device_client   ON messages (sender_device_id, client_message_id);

-- ── message_receipts ──────────────────────────────────────────────────────────
-- Unique per (message, user, receipt_type) to make duplicate receipt submissions
-- safe (idempotent INSERT ON CONFLICT DO NOTHING).
CREATE TABLE message_receipts (
    message_id    UUID        NOT NULL REFERENCES messages(id) ON DELETE RESTRICT,
    user_id       UUID        NOT NULL REFERENCES users(id)    ON DELETE RESTRICT,
    device_id     UUID        REFERENCES devices(id)           ON DELETE SET NULL,
    receipt_type  VARCHAR(16) NOT NULL,
    occurred_at   TIMESTAMPTZ NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT message_receipts_type_check
        CHECK (receipt_type IN ('delivered', 'read')),

    CONSTRAINT message_receipts_unique
        UNIQUE (message_id, user_id, receipt_type)
);

CREATE INDEX idx_message_receipts_message ON message_receipts (message_id, user_id, receipt_type);

-- ── user_blocks ───────────────────────────────────────────────────────────────
CREATE TABLE user_blocks (
    blocker_user_id  UUID        NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    blocked_user_id  UUID        NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (blocker_user_id, blocked_user_id),

    CONSTRAINT user_blocks_no_self
        CHECK (blocker_user_id <> blocked_user_id)
);

CREATE INDEX idx_user_blocks_blocker ON user_blocks (blocker_user_id);
CREATE INDEX idx_user_blocks_blocked ON user_blocks (blocked_user_id);

-- ── audit_events ──────────────────────────────────────────────────────────────
-- Security-sensitive events only. Metadata must NEVER contain plaintext messages,
-- passwords, tokens, private keys, or raw credentials.
CREATE TABLE audit_events (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID        REFERENCES users(id)   ON DELETE SET NULL,
    device_id    UUID        REFERENCES devices(id) ON DELETE SET NULL,
    event_type   VARCHAR(64) NOT NULL,
    target_type  VARCHAR(64),
    target_id    UUID,
    metadata     JSONB       NOT NULL DEFAULT '{}',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_events_user ON audit_events (user_id, created_at DESC);
CREATE INDEX idx_audit_events_type ON audit_events (event_type, created_at DESC);

COMMIT;
