CREATE TABLE IF NOT EXISTS block_storage_order (
  order_id TEXT PRIMARY KEY,
  status TEXT NOT NULL,
  workflow_instance TEXT,
  created_at TEXT,
  updated_at TEXT
);
