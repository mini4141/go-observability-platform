CREATE TABLE IF NOT EXISTS spans (
  trace_id String,
  span_id String,
  parent_span_id String,
  service LowCardinality(String),
  name String,
  duration_ms Float64,
  ts DateTime64(3)
) ENGINE = MergeTree ORDER BY (trace_id, ts);

CREATE TABLE IF NOT EXISTS metrics (
  service LowCardinality(String),
  name LowCardinality(String),
  value Float64,
  ts DateTime64(3)
) ENGINE = MergeTree ORDER BY (service, name, ts);
