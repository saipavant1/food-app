CREATE TABLE IF NOT EXISTS users (
  id         BIGSERIAL PRIMARY KEY,
  google_sub TEXT NOT NULL UNIQUE,
  email      TEXT NOT NULL,
  name       TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE orders ADD COLUMN IF NOT EXISTS user_id BIGINT REFERENCES users(id);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS payment_intent_id TEXT UNIQUE;
ALTER TABLE orders ALTER COLUMN status SET DEFAULT 'pending_payment';
CREATE INDEX IF NOT EXISTS idx_orders_user ON orders(user_id);
