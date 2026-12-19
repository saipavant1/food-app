-- Orders parsed from raw events
CREATE OR REPLACE VIEW main.foodapp.orders AS
SELECT
  event_id,
  created_at,
  get_json_object(payload, '$.order_id')::BIGINT      AS order_id,
  get_json_object(payload, '$.restaurant_id')::BIGINT AS restaurant_id,
  get_json_object(payload, '$.total_cents')::INT      AS total_cents,
  get_json_object(payload, '$.item_count')::INT       AS item_count
FROM main.foodapp.raw_events
WHERE event_type = 'order_placed';

-- Daily revenue per restaurant
CREATE OR REPLACE VIEW main.foodapp.daily_revenue AS
SELECT date(created_at) AS day, restaurant_id,
       count(*) AS orders, sum(total_cents) / 100.0 AS revenue, avg(total_cents) / 100.0 AS avg_order_value
FROM main.foodapp.orders
GROUP BY 1, 2;

-- Add-to-cart -> order conversion by day
CREATE OR REPLACE VIEW main.foodapp.daily_funnel AS
SELECT date(created_at) AS day,
       count_if(event_type = 'add_to_cart')  AS add_to_cart,
       count_if(event_type = 'order_placed') AS orders,
       count_if(event_type = 'order_placed') / nullif(count_if(event_type = 'add_to_cart'), 0) AS conversion
FROM main.foodapp.raw_events
GROUP BY 1;
