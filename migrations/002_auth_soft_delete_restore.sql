BEGIN;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS password_hash TEXT,
    ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'user';

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_email_unique;

DROP INDEX IF EXISTS users_email_active_idx;
DROP INDEX IF EXISTS users_email_unique_active;

CREATE UNIQUE INDEX IF NOT EXISTS users_email_unique_active
    ON users (email)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS users_deleted_at_idx
    ON users (deleted_at);

COMMIT;
