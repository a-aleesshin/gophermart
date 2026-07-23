CREATE TABLE balances (
    user_id   UUID   PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
    current   BIGINT NOT NULL DEFAULT 0,
    withdrawn BIGINT NOT NULL DEFAULT 0,

    CONSTRAINT balances_current_non_negative CHECK (current >= 0),
    CONSTRAINT balances_withdrawn_non_negative CHECK (withdrawn >= 0)
);

CREATE TABLE withdrawals (
    id           BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      UUID        NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    order_number TEXT        NOT NULL,
    sum          BIGINT      NOT NULL CHECK (sum > 0),
    processed_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_withdrawals_user_processed ON withdrawals (user_id, processed_at DESC, id DESC);
