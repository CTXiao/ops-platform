export type TaskStatus =
  | "pending"
  | "running"
  | "success"
  | "failed"
  | "timeout"
  | "blocked"
  | "skipped"
  | "cancelled";

export interface Step {
  id: string;
  title: string;
  status: TaskStatus;
  message?: string;
  started_at?: string;
  finished_at?: string;
  artifacts?: string[];
}

export interface Node {
  id: string;
  title: string;
  status: TaskStatus;
  steps: Step[];
}

export interface Task {
  id: string;
  type: string;
  title: string;
  status: TaskStatus;
  created_at: string;
  started_at?: string;
  finished_at?: string;
  nodes: Node[];
}

export interface Capability {
  id: string;
  title: string;
  mode: string;
  progress: string;
}

export interface TaskEvent {
  task_id: string;
  node_id?: string;
  step_id?: string;
  status: TaskStatus;
  message?: string;
  at: string;
}
