CREATE TABLE google_identities (
    email text PRIMARY KEY,
    subject text NOT NULL UNIQUE
);

DELETE FROM sessions;
ALTER TABLE sessions ADD COLUMN local_login boolean NOT NULL DEFAULT false;
CREATE INDEX sessions_expires_at ON sessions(expires_at);
