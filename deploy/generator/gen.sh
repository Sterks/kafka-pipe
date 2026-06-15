#!/bin/sh
# Continuous data generator across all demo tables. Drives INSERT/UPDATE traffic
# so pg.Source captures CDC -> Kafka -> ch.Sink/s3.Sink. Watch per-table flow in
# the panel (Tables view).
#
# Tunables via env:
#   BATCH  rows inserted per table per tick (default 300)
#   UPD    rows updated per tick             (default 100)
#   SLEEP  seconds between ticks             (default 1)
set -eu

export PGPASSWORD="${PG_PASSWORD:-pipe}"
PSQL="psql -h postgres -U ${PG_USER:-pipe} -d pipe -v ON_ERROR_STOP=1 -qtA"

BATCH="${BATCH:-300}"
UPD="${UPD:-100}"
SLEEP="${SLEEP:-1}"

# Shared id cursor: each table keeps its own PK space but advances in lockstep,
# resuming past the current global max so restarts don't collide on PKs.
next=$($PSQL -c "SELECT GREATEST(
  (SELECT COALESCE(MAX(id),0) FROM public.orders),
  (SELECT COALESCE(MAX(id),0) FROM public.customers),
  (SELECT COALESCE(MAX(id),0) FROM public.products),
  (SELECT COALESCE(MAX(id),0) FROM public.payments),
  (SELECT COALESCE(MAX(id),0) FROM public.shipments),
  (SELECT COALESCE(MAX(id),0) FROM public.reviews)
) + 1")
echo "generator: start id=$next batch=$BATCH upd=$UPD sleep=${SLEEP}s"

while true; do
  lo=$next
  hi=$((next + BATCH - 1))
  $PSQL <<SQL
INSERT INTO public.orders (id, name, amount)
SELECT g, 'order-' || g, round((random()*1000)::numeric, 2)
FROM generate_series($lo, $hi) g ON CONFLICT DO NOTHING;

INSERT INTO public.customers (id, name, email, country)
SELECT g, 'customer-' || g, 'user' || g || '@example.com',
       (ARRAY['RU','US','DE','FR','GB'])[1 + (g % 5)]
FROM generate_series($lo, $hi) g ON CONFLICT DO NOTHING;

INSERT INTO public.products (id, title, price_cents, stock)
SELECT g, 'product-' || g, (random()*100000)::bigint, (random()*500)::int
FROM generate_series($lo, $hi) g ON CONFLICT DO NOTHING;

INSERT INTO public.payments (id, order_id, amount_cents, status)
SELECT g, g, (random()*100000)::bigint,
       (ARRAY['paid','pending','failed','refunded'])[1 + (g % 4)]
FROM generate_series($lo, $hi) g ON CONFLICT DO NOTHING;

INSERT INTO public.shipments (id, order_id, carrier, status)
SELECT g, g, (ARRAY['dhl','ups','fedex','usps'])[1 + (g % 4)],
       (ARRAY['created','in_transit','delivered'])[1 + (g % 3)]
FROM generate_series($lo, $hi) g ON CONFLICT DO NOTHING;

INSERT INTO public.reviews (id, product_id, rating, body)
SELECT g, g, 1 + (g % 5), 'review body ' || g
FROM generate_series($lo, $hi) g ON CONFLICT DO NOTHING;

UPDATE public.orders SET amount = round((random()*1000)::numeric, 2)
WHERE id IN (SELECT id FROM public.orders ORDER BY random() LIMIT $UPD);

UPDATE public.payments SET status = (ARRAY['paid','pending','failed','refunded'])[1 + (floor(random()*4))::int]
WHERE id IN (SELECT id FROM public.payments ORDER BY random() LIMIT $UPD);

UPDATE public.shipments SET status = (ARRAY['created','in_transit','delivered'])[1 + (floor(random()*3))::int]
WHERE id IN (SELECT id FROM public.shipments ORDER BY random() LIMIT $UPD);
SQL
  next=$((next + BATCH))
  sleep "$SLEEP"
done
