CREATE TABLE accounts (
    id            UUID         PRIMARY KEY,
    login         VARCHAR(32)  NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT accounts_login_length CHECK (char_length(login) BETWEEN 3 AND 32),
    CONSTRAINT accounts_password_hash_present CHECK (char_length(password_hash) > 0)
);

CREATE TYPE session_status AS ENUM ('active', 'used', 'invoke');

CREATE TABLE sessions (
    id          UUID           PRIMARY KEY,
    user_id     UUID           NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,

    secret_hash VARCHAR(64)    NOT NULL,
    status      session_status NOT NULL,
    expires_at  TIMESTAMPTZ    NOT NULL,
    used_at     TIMESTAMPTZ    NULL,
    created_at  TIMESTAMPTZ    NOT NULL,

    CONSTRAINT sessions_secret_hash_present CHECK (char_length(secret_hash) > 0)
);

CREATE INDEX idx_sessions_user_id ON sessions (user_id);
