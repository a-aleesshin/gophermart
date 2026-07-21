CREATE TABLE orders (
    number      TEXT        PRIMARY KEY,
    user_id     UUID        NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    status      TEXT        NOT NULL,
    accrual     BIGINT,
    uploaded_at TIMESTAMPTZ NOT NULL
);

-- Покрывает выдачу списка заказов пользователя целиком: и фильтр, и сортировку.
CREATE INDEX idx_orders_user_uploaded ON orders (user_id, uploaded_at DESC, number DESC);

-- Частичный индекс под будущий поллинг воркером: терминальные статусы
-- (INVALID, PROCESSED) больше не опрашиваются, поэтому в индексе им не место.
CREATE INDEX idx_orders_pending ON orders (status) WHERE status IN ('NEW', 'PROCESSING');
