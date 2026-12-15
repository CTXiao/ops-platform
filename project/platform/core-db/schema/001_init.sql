-- Ops Platform V4 initial schema (SQLite, WAL).
-- Runtime database lives in data/ops-platform.db; this file is the source of truth.

PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS schema_migration (
  version TEXT PRIMARY KEY,
  applied_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS task (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  title TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('pending','running','success','failed','timeout','blocked','skipped','cancelled')),
  created_at TEXT NOT NULL,
  started_at TEXT,
  finished_at TEXT,
  parent_task_id TEXT,
  requested_by TEXT,
  input_json TEXT,
  error_json TEXT
);
CREATE INDEX IF NOT EXISTS idx_task_status ON task(status);
CREATE INDEX IF NOT EXISTS idx_task_created ON task(created_at);

CREATE TABLE IF NOT EXISTS task_node (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL REFERENCES task(id) ON DELETE CASCADE,
  path TEXT NOT NULL,
  title TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('pending','running','success','failed','timeout','blocked','skipped','cancelled')),
  started_at TEXT,
  finished_at TEXT,
  heartbeat_at TEXT,
  stuck INTEGER NOT NULL DEFAULT 0,
  message TEXT
);
CREATE INDEX IF NOT EXISTS idx_task_node_task ON task_node(task_id);

CREATE TABLE IF NOT EXISTS task_step (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL REFERENCES task(id) ON DELETE CASCADE,
  node_id TEXT NOT NULL REFERENCES task_node(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('pending','running','success','failed','timeout','blocked','skipped','cancelled')),
  capability_id TEXT,
  mode TEXT,
  started_at TEXT,
  finished_at TEXT,
  heartbeat_at TEXT,
  message TEXT,
  output_summary TEXT,
  error_json TEXT
);
CREATE INDEX IF NOT EXISTS idx_task_step_task ON task_step(task_id);
CREATE INDEX IF NOT EXISTS idx_task_step_node ON task_step(node_id);

CREATE TABLE IF NOT EXISTS artifact (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL REFERENCES task(id) ON DELETE CASCADE,
  node_id TEXT,
  step_id TEXT,
  kind TEXT NOT NULL,
  path TEXT NOT NULL,
  sha256 TEXT,
  bytes INTEGER,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_artifact_task ON artifact(task_id);

CREATE TABLE IF NOT EXISTS asset (
  id TEXT PRIMARY KEY,
  type_path TEXT NOT NULL,
  name TEXT NOT NULL,
  ip TEXT,
  cluster_id TEXT,
  namespace TEXT,
  pod_name TEXT,
  service_name TEXT,
  order_id TEXT,
  vendor TEXT,
  os TEXT,
  version TEXT,
  labels_json TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_asset_type ON asset(type_path);
CREATE INDEX IF NOT EXISTS idx_asset_ip ON asset(ip);
CREATE INDEX IF NOT EXISTS idx_asset_cluster ON asset(cluster_id);
CREATE INDEX IF NOT EXISTS idx_asset_order ON asset(order_id);

CREATE TABLE IF NOT EXISTS plugin (
  id TEXT PRIMARY KEY,
  path TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('builtin','external')),
  status TEXT NOT NULL CHECK (status IN ('registered','disabled','rejected','archived')),
  version TEXT,
  manifest_hash TEXT,
  imported_at TEXT,
  last_validated_at TEXT
);

CREATE TABLE IF NOT EXISTS workflow_run (
  id TEXT PRIMARY KEY,
  workflow_id TEXT NOT NULL,
  task_id TEXT NOT NULL REFERENCES task(id) ON DELETE CASCADE,
  status TEXT NOT NULL,
  input_json TEXT,
  output_json TEXT,
  started_at TEXT,
  finished_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_workflow_run_task ON workflow_run(task_id);

CREATE TABLE IF NOT EXISTS audit_log (
  id TEXT PRIMARY KEY,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  object_type TEXT,
  object_id TEXT,
  task_id TEXT,
  detail_json TEXT,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_audit_task ON audit_log(task_id);
CREATE INDEX IF NOT EXISTS idx_audit_object ON audit_log(object_type, object_id);

CREATE TABLE IF NOT EXISTS task_event (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id TEXT NOT NULL REFERENCES task(id) ON DELETE CASCADE,
  node_id TEXT,
  step_id TEXT,
  status TEXT NOT NULL,
  message TEXT,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_task_event_task ON task_event(task_id, id);
