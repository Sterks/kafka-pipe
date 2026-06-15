-- Demo schema: 6 tables captured by pg.Source -> Kafka -> ch.Sink/s3.Sink.
-- Columns are int/text only so the JSON -> ClickHouse reflect-mapping is safe.

CREATE TABLE IF NOT EXISTS public.orders (
    id     bigint PRIMARY KEY,
    name   text   NOT NULL,
    amount numeric
);

CREATE TABLE IF NOT EXISTS public.customers (
    id      bigint PRIMARY KEY,
    name    text NOT NULL,
    email   text,
    country text
);

CREATE TABLE IF NOT EXISTS public.products (
    id          bigint PRIMARY KEY,
    title       text NOT NULL,
    price_cents bigint,
    stock       int
);

CREATE TABLE IF NOT EXISTS public.payments (
    id           bigint PRIMARY KEY,
    order_id     bigint,
    amount_cents bigint,
    status       text
);

CREATE TABLE IF NOT EXISTS public.shipments (
    id        bigint PRIMARY KEY,
    order_id  bigint,
    carrier   text,
    status    text
);

CREATE TABLE IF NOT EXISTS public.reviews (
    id         bigint PRIMARY KEY,
    product_id bigint,
    rating     int,
    body       text
);

-- REPLICA IDENTITY FULL so UPDATE/DELETE carry old values into the WAL.
ALTER TABLE public.orders    REPLICA IDENTITY FULL;
ALTER TABLE public.customers REPLICA IDENTITY FULL;
ALTER TABLE public.products  REPLICA IDENTITY FULL;
ALTER TABLE public.payments  REPLICA IDENTITY FULL;
ALTER TABLE public.shipments REPLICA IDENTITY FULL;
ALTER TABLE public.reviews   REPLICA IDENTITY FULL;

-- Small initial seed (generator continues from MAX(id)+1).
INSERT INTO public.orders (id, name, amount)
SELECT g, 'order-' || g, (g * 10)::numeric FROM generate_series(1, 20) g ON CONFLICT DO NOTHING;
INSERT INTO public.customers (id, name, email, country)
SELECT g, 'customer-' || g, 'user' || g || '@example.com', 'XX' FROM generate_series(1, 20) g ON CONFLICT DO NOTHING;
INSERT INTO public.products (id, title, price_cents, stock)
SELECT g, 'product-' || g, g * 100, 50 FROM generate_series(1, 20) g ON CONFLICT DO NOTHING;
INSERT INTO public.payments (id, order_id, amount_cents, status)
SELECT g, g, g * 100, 'paid' FROM generate_series(1, 20) g ON CONFLICT DO NOTHING;
INSERT INTO public.shipments (id, order_id, carrier, status)
SELECT g, g, 'dhl', 'created' FROM generate_series(1, 20) g ON CONFLICT DO NOTHING;
INSERT INTO public.reviews (id, product_id, rating, body)
SELECT g, g, 5, 'great' FROM generate_series(1, 20) g ON CONFLICT DO NOTHING;
