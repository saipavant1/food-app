-- Run once in a Databricks SQL warehouse.
CREATE CATALOG IF NOT EXISTS main;
CREATE SCHEMA  IF NOT EXISTS main.foodapp;

-- Landing table written by the Go exporter (internal/analytics).
CREATE TABLE IF NOT EXISTS main.foodapp.raw_events (
  event_id   BIGINT,
  event_type STRING,
  payload    STRING,      -- raw JSON
  created_at TIMESTAMP
) USING DELTA;
