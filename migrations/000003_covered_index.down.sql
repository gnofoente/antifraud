CREATE INDEX idx_purchases_timestamp ON purchases (timestamp);
DROP INDEX idx_purchases_timestamp_incl_customer_id;