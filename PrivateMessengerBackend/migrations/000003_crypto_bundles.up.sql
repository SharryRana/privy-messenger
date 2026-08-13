BEGIN;

-- Stores public key material for E2EE protocol (e.g. Signal/Double Ratchet).
-- Private keys never reach the server.

CREATE TABLE device_key_bundles (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id          UUID NOT NULL REFERENCES devices(id) ON DELETE RESTRICT,
    user_id            UUID NOT NULL REFERENCES users(id)   ON DELETE RESTRICT,
    identity_key       TEXT NOT NULL,
    signed_prekey_id   INTEGER NOT NULL,
    signed_prekey      TEXT NOT NULL,
    signed_prekey_sig  TEXT NOT NULL,
    protocol_version   INTEGER NOT NULL DEFAULT 1,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (device_id)
);

CREATE TABLE one_time_prekeys (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id   UUID NOT NULL REFERENCES devices(id) ON DELETE RESTRICT,
    key_id      INTEGER NOT NULL,
    public_key  TEXT NOT NULL,
    claimed_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (device_id, key_id)
);

CREATE INDEX idx_one_time_prekeys_device ON one_time_prekeys (device_id) WHERE claimed_at IS NULL;

COMMIT;
