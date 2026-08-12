BEGIN;

-- Required for rotating refresh token families (reuse detection).
ALTER TABLE sessions ADD COLUMN token_family_id UUID NOT NULL DEFAULT gen_random_uuid();

CREATE INDEX idx_sessions_family ON sessions (token_family_id);

COMMIT;
