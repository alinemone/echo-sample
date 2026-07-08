CREATE SCHEMA IF NOT EXISTS app;

CREATE TABLE app.orders (
    id          bigserial PRIMARY KEY,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    deleted_at  timestamptz,
    user_id     bigint      NOT NULL,
    status      text        NOT NULL DEFAULT 'pending',
    amount      bigint      NOT NULL DEFAULT 0
);

CREATE INDEX idx_orders_user_id ON app.orders (user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_orders_status_created_at ON app.orders (status, created_at) WHERE deleted_at IS NULL;
