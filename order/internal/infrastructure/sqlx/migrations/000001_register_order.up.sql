CREATE TYPE order_status AS ENUM (
    'EXPECT_PAYMENT',
    'PAID',
    'IN_PROGRESS',
    'COMPLETED',
    'CANCELLED'
);

CREATE TABLE orders (
    uuid UUID PRIMARY KEY,
    user_uuid UUID,
    component_uuids UUID[] NOT NULL DEFAULT '{}',
    total_price NUMERIC(12,2) NOT NULL CHECK (total_price >= 0),
    status order_status NOT NULL DEFAULT 'EXPECT_PAYMENT',
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE payments (
    id BIGSERIAL PRIMARY KEY,
    order_uuid UUID NOT NULL REFERENCES orders(uuid) ON DELETE CASCADE,
    transaction_uuid UUID NOT NULL UNIQUE,
    payment_method VARCHAR(20) NOT NULL CHECK (payment_method IN ('UNDEFINED','CASH','CARD','SBP')),
    payment_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
  NEW.updated_at := now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER trg_orders_updated_at
BEFORE UPDATE OR INSERT ON orders
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE INDEX idx_orders_user_uuid ON orders(user_uuid);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_created_at ON orders(created_at);
CREATE INDEX idx_payments_order_uuid ON payments(order_uuid);
CREATE INDEX idx_payments_transaction_uuid ON payments(transaction_uuid);