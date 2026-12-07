CREATE TABLE IF NOT EXISTS purchases (
    purchase_id UUID PRIMARY KEY,
    customer_id UUID NOT NULL,
    merchant_id UUID NOT NULL,
    timestamp   TIMESTAMPTZ NOT NULL
);
