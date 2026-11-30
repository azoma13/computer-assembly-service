BEGIN;

ALTER TABLE orders ADD COLUMN name varchar(120);

ALTER TABLE orders DISABLE TRIGGER trg_orders_updated_at;

UPDATE orders
SET name = 'Заказ ' || uuid::text
WHERE name IS NULL;

ALTER TABLE orders
    ENABLE TRIGGER trg_orders_updated_at,
    ALTER COLUMN name SET NOT NULL,
    ADD CONSTRAINT orders_name_not_blank CHECK (btrim(name) <> '');

COMMIT;
