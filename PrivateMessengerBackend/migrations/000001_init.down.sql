BEGIN;

-- Drop in reverse dependency order.
DROP TABLE IF EXISTS audit_events;
DROP TABLE IF EXISTS user_blocks;
DROP TABLE IF EXISTS message_receipts;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversation_members;
DROP TABLE IF EXISTS conversations;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS users;

COMMIT;
