BEGIN;

CREATE TABLE attachments (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id       UUID REFERENCES messages(id) ON DELETE SET NULL,
    uploader_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    client_upload_id UUID,
    storage_key      TEXT NOT NULL,
    encrypted_file_key TEXT,
    mime_type        VARCHAR(128) NOT NULL,
    size_bytes       BIGINT NOT NULL,
    sha256_ciphertext TEXT NOT NULL,
    width            INTEGER,
    height           INTEGER,
    duration_ms      BIGINT,
    upload_status    VARCHAR(16) NOT NULL DEFAULT 'pending',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ,
    CONSTRAINT attachments_status_check
        CHECK (upload_status IN ('pending', 'uploaded', 'attached', 'expired', 'deleted')),
    CONSTRAINT attachments_client_upload_unique UNIQUE (uploader_user_id, client_upload_id)
);

CREATE INDEX idx_attachments_message ON attachments (message_id) WHERE message_id IS NOT NULL;
CREATE INDEX idx_attachments_uploader ON attachments (uploader_user_id, created_at DESC);

CREATE TABLE push_tokens (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id    UUID NOT NULL REFERENCES devices(id) ON DELETE RESTRICT,
    provider     VARCHAR(16) NOT NULL,
    token_hash   TEXT NOT NULL UNIQUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at   TIMESTAMPTZ,
    CONSTRAINT push_tokens_provider_check CHECK (provider IN ('fcm', 'apns'))
);

CREATE INDEX idx_push_tokens_device ON push_tokens (device_id) WHERE revoked_at IS NULL;

CREATE TABLE outbox_events (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type   VARCHAR(64) NOT NULL,
    payload      JSONB NOT NULL DEFAULT '{}',
    attempt_count INTEGER NOT NULL DEFAULT 0,
    next_attempt  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_error   TEXT,
    completed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_outbox_pending ON outbox_events (next_attempt)
    WHERE completed_at IS NULL;

COMMIT;
