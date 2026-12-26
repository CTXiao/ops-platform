-- Ops Platform V5 initial schema (SQLite, WAL).
-- Runtime database lives in data/ops-platform.db; this file is the source of truth.
-- V4 task/task_node/task_step/task_event tables are frozen until B28; Migrate does not drop them.
-- V4 asset (type_path) is replaced by the object model below; legacy databases rebuild at B28.

PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS schema_migration (
  version TEXT PRIMARY KEY,
  applied_at TEXT NOT NULL
);

-- Four-layer execution tree: execution -> stage -> task -> action.
-- execution_node.execution_id intentionally has no FK: the root row references itself.
CREATE TABLE IF NOT EXISTS execution_node (
  id TEXT PRIMARY KEY,
  execution_id TEXT NOT NULL,
  parent_id TEXT REFERENCES execution_node(id) ON DELETE CASCADE,
  layer TEXT NOT NULL CHECK (layer IN ('execution','stage','task','action')),
  name TEXT NOT NULL,
  type TEXT,
  node_type TEXT,
  status TEXT NOT NULL CHECK (status IN ('pending','running','success','failed','timeout','skipped','retrying','partial','waiting_confirmation','cancelled')),
  progress INTEGER NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100),
  capability_id TEXT,
  mode TEXT,
  project_id TEXT,
  operator TEXT,
  target_object TEXT,
  output_summary TEXT,
  output_ref TEXT,
  error_code TEXT,
  error_message TEXT,
  retry_count INTEGER NOT NULL DEFAULT 0,
  audit_id TEXT,
  stuck INTEGER NOT NULL DEFAULT 0,
  created_at TEXT,
  started_at TEXT,
  finished_at TEXT,
  heartbeat_at TEXT,
  position INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_execution_node_execution ON execution_node(execution_id, layer, position);
CREATE INDEX IF NOT EXISTS idx_execution_node_parent ON execution_node(parent_id);
CREATE INDEX IF NOT EXISTS idx_execution_node_status ON execution_node(status);

CREATE TABLE IF NOT EXISTS execution_event (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  execution_id TEXT NOT NULL REFERENCES execution_node(id) ON DELETE CASCADE,
  stage_id TEXT,
  task_id TEXT,
  action_id TEXT,
  node_type TEXT NOT NULL,
  status TEXT NOT NULL,
  progress INTEGER NOT NULL DEFAULT 0,
  message TEXT,
  retry_count INTEGER NOT NULL DEFAULT 0,
  audit_id TEXT,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_execution_event_execution ON execution_event(execution_id, id);

CREATE TABLE IF NOT EXISTS artifact (
  id TEXT PRIMARY KEY,
  execution_id TEXT NOT NULL REFERENCES execution_node(id) ON DELETE CASCADE,
  node_id TEXT REFERENCES execution_node(id) ON DELETE SET NULL,
  kind TEXT NOT NULL,
  name TEXT,
  path TEXT NOT NULL,
  sha256 TEXT,
  bytes INTEGER,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_artifact_execution ON artifact(execution_id);
CREATE INDEX IF NOT EXISTS idx_artifact_node ON artifact(node_id);

-- Object model: type registry + asset instances + one association model.
CREATE TABLE IF NOT EXISTS object_type (
  name TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  module_id TEXT,
  source TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS asset (
  id TEXT PRIMARY KEY,
  project_id TEXT,
  object_type TEXT NOT NULL REFERENCES object_type(name),
  name TEXT NOT NULL,
  identity_key TEXT,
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
  last_execution_id TEXT,
  last_seen_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_asset_type ON asset(object_type);
CREATE INDEX IF NOT EXISTS idx_asset_project ON asset(project_id);
DROP INDEX IF EXISTS idx_asset_identity;
CREATE UNIQUE INDEX IF NOT EXISTS idx_asset_identity_scoped ON asset(project_id, object_type, identity_key) WHERE identity_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_asset_ip ON asset(ip);
CREATE INDEX IF NOT EXISTS idx_asset_cluster ON asset(cluster_id);
CREATE INDEX IF NOT EXISTS idx_asset_order ON asset(order_id);

CREATE TABLE IF NOT EXISTS association (
  id TEXT PRIMARY KEY,
  source_id TEXT NOT NULL REFERENCES asset(id) ON DELETE CASCADE,
  target_id TEXT NOT NULL REFERENCES asset(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  evidence_json TEXT,
  execution_id TEXT,
  action_id TEXT,
  audit_id TEXT,
  created_at TEXT NOT NULL,
  UNIQUE (source_id, target_id, kind),
  CHECK (execution_id IS NOT NULL OR audit_id IS NOT NULL)
);
CREATE INDEX IF NOT EXISTS idx_association_source ON association(source_id);
CREATE INDEX IF NOT EXISTS idx_association_target ON association(target_id);

-- audit_log.execution_id intentionally has no FK: denied auth (401) may not have an execution.
CREATE TABLE IF NOT EXISTS audit_log (
  id TEXT PRIMARY KEY,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  object_type TEXT,
  object_id TEXT,
  execution_id TEXT,
  detail_json TEXT,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_audit_execution ON audit_log(execution_id);
CREATE INDEX IF NOT EXISTS idx_audit_object ON audit_log(object_type, object_id);
-- Unified log envelope. One row per log event; trace_id + span/parent span
-- reconstruct a request or execution tree without a second model.
CREATE TABLE IF NOT EXISTS log_entry (
  id TEXT PRIMARY KEY,
  trace_id TEXT NOT NULL,
  span_id TEXT NOT NULL,
  parent_span_id TEXT,
  kind TEXT NOT NULL CHECK (kind IN ('access','execution','system','audit')),
  level TEXT NOT NULL CHECK (level IN ('debug','info','warn','error')),
  module TEXT,
  capability TEXT,
  execution_id TEXT,
  object_type TEXT,
  object_id TEXT,
  stage_id TEXT,
  task_id TEXT,
  action_id TEXT,
  actor TEXT,
  remote_ip TEXT,
  user_agent TEXT,
  message TEXT,
  attrs_json TEXT,
  duration_ms INTEGER NOT NULL DEFAULT 0,
  error_code TEXT,
  error_message TEXT,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_log_trace ON log_entry(trace_id, created_at);
CREATE INDEX IF NOT EXISTS idx_log_execution ON log_entry(execution_id);
CREATE INDEX IF NOT EXISTS idx_log_object ON log_entry(object_type, object_id, created_at);
CREATE INDEX IF NOT EXISTS idx_log_kind ON log_entry(kind, created_at);

-- Project landing evidence and candidates. These are onboarding domain records,
-- not alternate asset/association storage.
CREATE TABLE IF NOT EXISTS landing_evidence (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  address TEXT NOT NULL,
  source TEXT NOT NULL,
  signals_json TEXT NOT NULL,
  facts_json TEXT,
  observed_at TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_landing_evidence_project ON landing_evidence(project_id, address, observed_at);

CREATE TABLE IF NOT EXISTS landing_candidate (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  address TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('candidate','unmatched','confirmed','rejected')),
  object_type TEXT,
  title TEXT,
  matches_json TEXT NOT NULL,
  signals_json TEXT NOT NULL,
  evidence_ids_json TEXT NOT NULL,
  evidence_count INTEGER NOT NULL DEFAULT 0,
  first_observed_at TEXT,
  last_observed_at TEXT,
  confirmed_at TEXT,
  updated_at TEXT NOT NULL,
  UNIQUE (project_id, address)
);
CREATE INDEX IF NOT EXISTS idx_landing_candidate_project ON landing_candidate(project_id, status);

-- Project-scoped target-side access configuration. Secret values live only as
-- AES-GCM ciphertext; source_json is always issued by the backend registry.
CREATE TABLE IF NOT EXISTS access_range (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  category TEXT NOT NULL CHECK (category IN ('ipmi','network_device','physical_os','virtual_os')),
  cidr TEXT NOT NULL,
  prefix_len INTEGER NOT NULL,
  address_count INTEGER NOT NULL,
  source_json TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE (project_id, category, cidr)
);
CREATE INDEX IF NOT EXISTS idx_access_range_project ON access_range(project_id, category, cidr);

CREATE TABLE IF NOT EXISTS access_credential (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  name TEXT NOT NULL,
  type_id TEXT NOT NULL,
  public_fields_json TEXT NOT NULL,
  ciphertext BLOB NOT NULL,
  range_ids_json TEXT NOT NULL,
  source_json TEXT NOT NULL,
  origin TEXT NOT NULL,
  reusable INTEGER NOT NULL DEFAULT 1,
  validated INTEGER NOT NULL DEFAULT 1,
  material_revision INTEGER NOT NULL DEFAULT 1,
  expires_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  auth_protocol TEXT NOT NULL DEFAULT '',
  transport_protocol TEXT NOT NULL DEFAULT '',
  permission_level TEXT NOT NULL DEFAULT 'unknown',
  applicability_json TEXT NOT NULL DEFAULT '[]',
  readonly_status TEXT NOT NULL DEFAULT 'unverified',
  last_verified_at TEXT,
  failure_category TEXT NOT NULL DEFAULT '',
  verification_source_json TEXT NOT NULL DEFAULT '{}',
  limitations_json TEXT NOT NULL DEFAULT '[]',
  UNIQUE (project_id, name)
);
CREATE INDEX IF NOT EXISTS idx_access_credential_project ON access_credential(project_id, name);

CREATE TABLE IF NOT EXISTS onboarding_plan (
  run_id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL,
  plan_json TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_onboarding_plan_project ON onboarding_plan(project_id, created_at);
