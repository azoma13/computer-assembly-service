ALTER TABLE orders
    ADD COLUMN revision bigint NOT NULL DEFAULT 0,
    ADD COLUMN pending_payment_method varchar(20),
    ADD CONSTRAINT orders_pending_payment_check CHECK (
        pending_payment_method IS NULL OR (
            status = 'EXPECT_PAYMENT'
            AND pending_payment_method IN ('CASH', 'CARD', 'SBP')
        )
    );
    
CREATE UNIQUE INDEX payments_one_per_order ON payments(order_uuid);