DROP INDEX IF EXISTS payments_one_per_order;

ALTER TABLE orders
    DROP CONSTRAINT IF EXISTS orders_pending_payment_check,
    DROP COLUMN IF EXISTS pending_payment_method,
    DROP COLUMN IF EXISTS revision;