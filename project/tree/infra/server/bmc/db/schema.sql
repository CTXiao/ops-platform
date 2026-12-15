-- BMC incremental tables; shared asset table lives in platform/db/schema.
CREATE TABLE IF NOT EXISTS bmc_record (
  id TEXT PRIMARY KEY,
  asset_id TEXT,
  ip TEXT,
  manufacturer TEXT,
  model TEXT,
  serial TEXT,
  raw_json TEXT NOT NULL,
  filtered_json TEXT,
  refined_json TEXT,
  collected_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_bmc_record_asset ON bmc_record(asset_id);
CREATE INDEX IF NOT EXISTS idx_bmc_record_serial ON bmc_record(serial);
