DO $$
BEGIN
    CREATE TYPE order_status AS ENUM(
        'EXPECT_PAYMENT',
        'PAID',
        'IN_PROGRESS',
        'COMPLETED',
        'CANCELLED'
);
EXCEPTION
    WHEN duplicate_object THEN
        NULL;
END
$$;

CREATE TABLE IF NOT EXISTS orders(
    uuid uuid PRIMARY KEY,
    user_uuid uuid,
    component_uuids uuid[] NOT NULL DEFAULT '{}',
    total_price numeric(12, 2) NOT NULL CHECK (total_price >= 0),
    status order_status NOT NULL DEFAULT 'EXPECT_PAYMENT',
    updated_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payments(
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_uuid uuid NOT NULL REFERENCES orders(uuid) ON DELETE CASCADE,
    transaction_uuid uuid NOT NULL UNIQUE,
    payment_method varchar(20) NOT NULL CHECK (payment_method IN ('UNDEFINED', 'CASH', 'CARD', 'SBP')),
    payment_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz
);

CREATE OR REPLACE FUNCTION set_updated_at()
    RETURNS TRIGGER
    AS $$
BEGIN
    NEW.updated_at := NOW();
    RETURN NEW;
END;
$$
LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER trg_orders_updated_at
    BEFORE UPDATE OR INSERT ON orders
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

CREATE OR REPLACE TRIGGER trg_payments_updated_at
    BEFORE UPDATE OR INSERT ON payments
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

CREATE INDEX IF NOT EXISTS idx_orders_user_uuid ON orders(user_uuid);

CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);

CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);

CREATE INDEX IF NOT EXISTS idx_payments_order_uuid ON payments(order_uuid);

