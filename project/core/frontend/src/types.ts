export type ExecutionStatus =
  | "pending"
  | "running"
  | "success"
  | "failed"
  | "timeout"
  | "skipped"
  | "retrying"
  | "partial"
  | "waiting_confirmation"
  | "cancelled";

export interface Action {
  id: string;
  name: string;
  parent_id?: string | null;
  node_type?: string | null;
  status: ExecutionStatus;
  progress: number;
  output_summary?: string | null;
  output_ref?: string | null;
  error_code?: string | null;
  error_message?: string | null;
  retry_count: number;
  audit_id?: string | null;
  operator?: string | null;
  target_object?: string | null;
  stuck?: boolean;
  heartbeat_at?: string | null;
  started_at?: string | null;
  finished_at?: string | null;
}

export interface Task {
  id: string;
  name: string;
  parent_id?: string | null;
  node_type?: string | null;
  status: ExecutionStatus;
  progress: number;
  capability_id?: string | null;
  mode?: string | null;
  started_at?: string | null;
  finished_at?: string | null;
  stuck: boolean;
  retry_count: number;
  operator?: string | null;
  target_object?: string | null;
  audit_id?: string | null;
  output_summary?: string | null;
  output_ref?: string | null;
  error_code?: string | null;
  error_message?: string | null;
  heartbeat_at?: string | null;
  actions: Action[];
}

export interface Stage {
  id: string;
  name: string;
  parent_id?: string | null;
  node_type?: string | null;
  status: ExecutionStatus;
  progress: number;
  started_at?: string | null;
  finished_at?: string | null;
  stuck: boolean;
  retry_count: number;
  operator?: string | null;
  target_object?: string | null;
  audit_id?: string | null;
  output_summary?: string | null;
  output_ref?: string | null;
  error_code?: string | null;
  error_message?: string | null;
  heartbeat_at?: string | null;
  tasks: Task[];
}

export interface Execution {
  id: string;
  project_id?: string;
  type: string;
  parent_id?: string | null;
  node_type?: string | null;
  output_summary?: string | null;
  output_ref?: string | null;
  error_code?: string | null;
  error_message?: string | null;
  title: string;
  status: ExecutionStatus;
  created_at: string;
  started_at?: string | null;
  finished_at?: string | null;
  progress?: number;
  retry_count?: number;
  audit_id?: string | null;
  stuck?: boolean;
  heartbeat_at?: string | null;
  operator?: string | null;
  target_object?: string | null;
  stages: Stage[];
}

export interface ExecutionEvent {
  execution_id: string;
  stage_id?: string | null;
  task_id?: string | null;
  action_id?: string | null;
  node_type: string;
  status: ExecutionStatus;
  progress?: number | null;
  message?: string | null;
  retry_count?: number | null;
  audit_id?: string | null;
  at: string;
}

export interface Capability {
  id: string;
  title: string;
  mode: string;
  progress: string;
}
export interface ObjectTypeRef {
  name: string;
  match?: { signals: string[] };
  display_name: string;
  identity: string;
  category: string;
  category_title: string;
  category_order: number;
  module_id?: string;
}

export interface RelationRef {
  source_type: string;
  target_type: string;
  semantics: string;
  cardinality: string;
  scenario?: string;
  order?: number;
  capability?: string;
  module_id?: string;
}

export interface Asset {
  id: string;
  project_id?: string;
  object_type: string;
  name: string;
  identity_key?: string;
  ip?: string;
  vendor?: string;
  os?: string;
  version?: string;
  labels?: Record<string, string>;
  last_execution_id?: string;
  last_seen_at?: string;
  created_at?: string;
  updated_at?: string;
}

export interface Association {
  id: string;
  source_id: string;
  target_id: string;
  kind: string;
  evidence?: Record<string, unknown>;
  execution_id?: string;
  created_at?: string;
}

export interface ObjectDetail {
  asset: Asset;
  associations: Association[];
}

export interface TimelineEntry {
  id: string;
  time: string;
  kind: string;
  level: string;
  message?: string;
  execution_id?: string;
  object_type?: string;
  object_id?: string;
  attrs?: Record<string, unknown>;
}

export interface ArtifactInfo {
  id: string;
  execution_id: string;
  node_id?: string;
  kind: string;
  name?: string;
  sha256?: string;
  bytes: number;
  created_at: string;
}

export interface ModuleInfo {
  id: string;
  type: string;
  title: string;
  parent: string;
  children: string[];
  entries: Record<string, string>;
}

export interface WorkflowInput {
  name: string;
  type?: string;
  required?: boolean;
  enum?: string[];
}

export interface WorkflowStep {
  id: string;
  title: string;
  capability: string;
  mode?: string;
  depends_on?: string[];
  confirm?: boolean;
  destructive?: boolean;
  outputs?: string[];
}

export interface WorkflowInfo {
  id: string;
  title: string;
  module: string;
  inputs: WorkflowInput[];
  steps: WorkflowStep[];
}

export interface UIComponent {
  module: string;
  id: string;
  file: string;
  slot: string;
}

export interface UIFragment {
  module: string;
  extends?: string;
  object_type?: string;
  slots: Record<string, unknown>;
  components?: UIComponent[];
}

export interface FunctionHandler {
  type: string;
  id: string;
}

export interface FunctionField {
  name: string;
  type: string;
  required?: boolean;
  description?: string;
  enum?: string[];
}

export interface FunctionInfo {
  id: string;
  title: string;
  description?: string;
  handler: FunctionHandler;
  category: string;
  category_title: string;
  category_order: number;
  subject_types: string[];
  audience: string;
  side_effect: string;
  mode: string;
  inputs?: FunctionField[];
  outputs?: FunctionField[];
  module_id?: string;
}

export interface OrchestrationStep {
  id: string;
  title: string;
  capability?: string;
  function?: string;
  group?: string;
  mode?: string;
  depends_on?: string[];
  confirm?: boolean;
  destructive?: boolean;
  outputs?: string[];
  inputs?: Record<string, string>;
}

export interface OrchestrationInfo {
  id: string;
  title: string;
  description?: string;
  category: string;
  category_title: string;
  category_order: number;
  subject_types: string[];
  action_scope: "onboarding" | "project";
  module: string;
  inputs: WorkflowInput[];
  steps: OrchestrationStep[];
  outputs?: unknown[];
}
export interface LandingReadiness {
  credentials: number;
  targets: number;
  configured: boolean;
}

export interface LandingCounts {
  evidence: number;
  pending: number;
  unmatched: number;
  confirmed: number;
  rejected: number;
}

export interface LandingDomain {
  object_type: string;
  title: string;
  module_id?: string;
  confirmed: number;
  landed: number;
  stale: number;
  drifted: number;
  missing: number;
  status: string;
}

export interface LandingOverview {
  project: Asset;
  status: string;
  readiness: LandingReadiness;
  counts: LandingCounts;
  domains: LandingDomain[];
  updated_at: string;
}

export interface ProjectSummary {
  project: Asset;
  status: string;
  readiness: LandingReadiness;
  counts: LandingCounts;
  updated_at: string;
}

export interface CredentialFieldDecl {
  name: string;
  label: string;
  secret?: boolean;
  required?: boolean;
}

export interface CredentialTypeDecl {
  id: string;
  title: string;
  description?: string;
  module_id: string;
  module_path: string[];
  version: string;
  fields: CredentialFieldDecl[];
}

export interface AccessRangeType {
  id: string;
  title: string;
}

export interface SourceRef {
  id: string;
  title: string;
  module_id: string;
  module_path: string[];
  capability_id?: string;
  function_id?: string;
  version: string;
}

export interface AccessRange {
  id: string;
  project_id: string;
  category: string;
  cidr: string;
  prefix_len: number;
  address_count: number;
  source: SourceRef;
  created_at: string;
  updated_at: string;
}

export interface AccessCredential {
  id: string;
  project_id: string;
  name: string;
  type_id: string;
  public_fields: Record<string, string>;
  secret_fields: string[];
  has_secret: boolean;
  range_ids: string[];
  source: SourceRef;
  origin: "manual" | "discovered";
  reusable: boolean;
  validated: boolean;
  material_revision: number;
  expires_at?: string | null;
  created_at: string;
  updated_at: string;
}

export interface CollectorDecl {
  id: string;
  title: string;
  function_id: string;
  range_types: string[];
  credential_types: string[];
  automatic: boolean;
  exclusive?: boolean;
  confirm?: boolean;
  source: SourceRef;
}

export interface AccessConfig {
  range_types: AccessRangeType[];
  credential_types: CredentialTypeDecl[];
  sources: SourceRef[];
  collectors: CollectorDecl[];
  credentials: AccessCredential[];
  ranges: AccessRange[];
}

export interface OnboardingTask {
  key: string;
  collector_id: string;
  collector_title: string;
  function_id: string;
  capability_id: string;
  module_id: string;
  range_id: string;
  range_category: string;
  target: string;
  credential_id: string;
  credential_name: string;
  credential_type_id: string;
  lock_target: boolean;
  requires_confirmation: boolean;
}

export interface OnboardingPlan {
  project_id: string;
  generated_at: string;
  tasks: OnboardingTask[];
  warnings: string[];
}

export interface LandingEvidence {
  id: string;
  project_id: string;
  address: string;
  source: string;
  signals: string[];
  facts?: Record<string, unknown>;
  observed_at: string;
  created_at: string;
}

export interface LandingMatch {
  object_type: string;
  display_name: string;
  module_id: string;
  matched_signals: string[];
  score: number;
}

export interface LandingCandidate {
  id: string;
  project_id: string;
  address: string;
  status: "candidate" | "unmatched" | "confirmed" | "rejected";
  object_type?: string;
  title?: string;
  matches: LandingMatch[];
  signals: string[];
  evidence_ids: string[];
  evidence_count: number;
  first_observed_at: string;
  last_observed_at: string;
  confirmed_at?: string;
  updated_at: string;
  asset_id?: string;
  state: "candidate" | "unmatched" | "confirmed" | "rejected" | "landed" | "stale" | "drifted" | "missing";
}
