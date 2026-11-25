
DROP TRIGGER IF EXISTS trg_orders_updated_at ON orders;
DROP TRIGGER IF EXISTS trg_payments_updated_at ON payments;
DROP FUNCTION IF EXISTS set_updated_at;
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS orders;
DROP TYPE IF EXISTS order_status;