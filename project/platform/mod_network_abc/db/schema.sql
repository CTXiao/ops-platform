-- ABC vendor incremental fields; shared tables live in platform/db/schema.
CREATE TABLE IF NOT EXISTS abc_interface (
  id TEXT PRIMARY KEY,
  asset_id TEXT NOT NULL,
  name TEXT NOT NULL,
  status TEXT NOT NULL,
  speed TEXT,
  vlan TEXT,
  collected_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_abc_interface_asset ON abc_interface(asset_id);
