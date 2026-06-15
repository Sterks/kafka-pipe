-- Target tables for Kafka -> greenplum.Sink. PRIMARY KEY id enables idempotent
-- upsert (ON CONFLICT) so CDC updates don't duplicate. Columns mirror the JSON
-- value fields produced by pg.Source (extra keys are ignored).
CREATE TABLE IF NOT EXISTS public.orders    (id bigint PRIMARY KEY, name text);
CREATE TABLE IF NOT EXISTS public.customers (id bigint PRIMARY KEY, name text, email text, country text);
CREATE TABLE IF NOT EXISTS public.products  (id bigint PRIMARY KEY, title text, price_cents bigint, stock int);
CREATE TABLE IF NOT EXISTS public.payments  (id bigint PRIMARY KEY, order_id bigint, amount_cents bigint, status text);
CREATE TABLE IF NOT EXISTS public.shipments (id bigint PRIMARY KEY, order_id bigint, carrier text, status text);
CREATE TABLE IF NOT EXISTS public.reviews   (id bigint PRIMARY KEY, product_id bigint, rating int, body text);
