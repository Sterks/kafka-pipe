-- Target tables for Kafka -> ch.Sink. Columns mirror the JSON value fields
-- produced by pg.Source. ReplacingMergeTree(id) collapses CDC update duplicates.

CREATE TABLE IF NOT EXISTS pipe.orders
(id Int64, name String)
ENGINE = ReplacingMergeTree ORDER BY id;

CREATE TABLE IF NOT EXISTS pipe.customers
(id Int64, name String, email String, country String)
ENGINE = ReplacingMergeTree ORDER BY id;

CREATE TABLE IF NOT EXISTS pipe.products
(id Int64, title String, price_cents Int64, stock Int32)
ENGINE = ReplacingMergeTree ORDER BY id;

CREATE TABLE IF NOT EXISTS pipe.payments
(id Int64, order_id Int64, amount_cents Int64, status String)
ENGINE = ReplacingMergeTree ORDER BY id;

CREATE TABLE IF NOT EXISTS pipe.shipments
(id Int64, order_id Int64, carrier String, status String)
ENGINE = ReplacingMergeTree ORDER BY id;

CREATE TABLE IF NOT EXISTS pipe.reviews
(id Int64, product_id Int64, rating Int32, body String)
ENGINE = ReplacingMergeTree ORDER BY id;
