CREATE TABLE app.order_items (
    id          bigserial PRIMARY KEY,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    order_id    bigint NOT NULL REFERENCES app.orders (id),
    title       text   NOT NULL,
    price       bigint NOT NULL DEFAULT 0
);

CREATE INDEX idx_order_items_order_id ON app.order_items (order_id);
