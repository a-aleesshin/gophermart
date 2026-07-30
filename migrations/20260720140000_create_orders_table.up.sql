CREATE TYPE order_status AS ENUM ('NEW', 'PROCESSING', 'INVALID', 'PROCESSED');

CREATE TABLE orders (
    id          BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    number      VARCHAR(255) NOT NULL UNIQUE,
    user_id     UUID         NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    status      order_status NOT NULL,
    accrual     BIGINT       NULL,
    uploaded_at TIMESTAMPTZ  NOT NULL,

    CONSTRAINT orders_number_digits CHECK (number ~ '^[0-9]+$')
);

CREATE INDEX idx_orders_user_uploaded ON orders (user_id, uploaded_at DESC, number DESC);

CREATE INDEX idx_orders_pending ON orders (status) WHERE status IN ('NEW', 'PROCESSING');
