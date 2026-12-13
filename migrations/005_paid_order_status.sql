UPDATE orders SET status = 'paid' WHERE status = 'pending';
ALTER TABLE orders ALTER COLUMN status SET DEFAULT 'paid';
ALTER TABLE orders ADD CONSTRAINT orders_status_check CHECK (status IN ('paid', 'shipped', 'cancelled'));
