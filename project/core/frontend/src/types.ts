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