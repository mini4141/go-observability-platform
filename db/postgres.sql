CREATE TABLE IF NOT EXISTS services (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  env TEXT NOT NULL DEFAULT 'local',
  last_seen TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (name, env)
);
CREATE TABLE IF NOT EXISTS maintenance_runs (
  id SERIAL PRIMARY KEY,
  workflow TEXT NOT NULL,
  status TEXT NOT NULL,
  started_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
