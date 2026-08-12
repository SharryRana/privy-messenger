BEGIN;

DROP INDEX IF EXISTS idx_sessions_family;
ALTER TABLE sessions DROP COLUMN IF EXISTS token_family_id;

COMMIT;
