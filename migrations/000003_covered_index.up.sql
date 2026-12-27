CREATE INDEX idx_purchases_timestamp_incl_customer_id ON purchases (timestamp) INCLUDE (customer_id);
DROP INDEX idx_purchases_timestamp;