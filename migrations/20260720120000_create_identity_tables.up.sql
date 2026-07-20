CREATE TABLE accounts (
    id            UUID        PRIMARY KEY,
    login         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    id          UUID        PRIMARY KEY,
    user_id     UUID        NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    secret_hash TEXT        NOT NULL,
    status      TEXT        NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL,
    used_at     TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_sessions_user_id ON sessions (user_id);
