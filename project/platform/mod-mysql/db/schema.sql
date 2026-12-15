CREATE TABLE IF NOT EXISTS mysql_instance (
  instance_id TEXT PRIMARY KEY,
  asset_id TEXT NOT NULL,
  ip TEXT,
  port INTEGER,
  version TEXT,
  collected_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_mysql_instance_asset ON mysql_instance(asset_id);
