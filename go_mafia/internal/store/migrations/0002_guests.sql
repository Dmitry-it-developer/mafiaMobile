-- Anonymous (guest) accounts: created on first app launch without any
-- personal data. A guest can later attach a username/password, keeping
-- the same id and history.
ALTER TABLE users ALTER COLUMN username DROP NOT NULL;
ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;
ALTER TABLE users ADD COLUMN is_guest BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE users ADD CONSTRAINT users_credentials_chk
    CHECK (is_guest OR (username IS NOT NULL AND password_hash IS NOT NULL));
