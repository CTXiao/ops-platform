import type {
  ArtifactInfo,
  AccessConfig,
  AccessCredential,
  AccessRange,
  Asset,
  Association,
  Capability,
  Execution,
  ExecutionEvent,
  FunctionInfo,
  LandingCandidate,
  LandingEvidence,
  LandingOverview,
  ModuleInfo,
  ObjectDetail,
  ObjectTypeRef,
  OrchestrationInfo,
  OnboardingPlan,
  ProjectSummary,
  RelationRef,
  TimelineEntry,
  UIFragment,
  WorkflowInfo
} from "../types";

export interface ExecutionSubscription {
  close: () => void;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, init);
  if (!response.ok) {
    const body = await response.text();
    let message = body;
    try {
      const parsed = JSON.parse(body) as { error?: string; code?: string };
      if (parsed.error) message = parsed.code ? `${parsed.code}: ${parsed.error}` : parsed.error;
    } catch {
      // Keep the raw response body when it is not JSON.
    }
    throw new Error(`${path}: ${response.status} ${message}`);
  }
  return (await response.json()) as T;
}

function scoped(projectId: string): string {
  if (!projectId) throw new Error("缺少项目上下文");
  return projectId;
}

export async function fetchCapabilities(): Promise<Capability[]> {
  return (await request<{ items: Capability[] }>("/api/v1/capabilities")).items;
}

export async function fetchModules(): Promise<ModuleInfo[]> {
  return (await request<{ items: ModuleInfo[] }>("/api/v1/modules")).items;
}

export async function fetchWorkflows(): Promise<WorkflowInfo[]> {
  return (await request<{ items: WorkflowInfo[] }>("/api/v1/workflows")).items;
}

export async function fetchFragments(): Promise<UIFragment[]> {
  return (await request<{ items: UIFragment[] }>("/api/v1/ui/fragments")).items;
}

export async function fetchFunctions(): Promise<FunctionInfo[]> {
  return (await request<{ items: FunctionInfo[] }>("/api/v1/functions")).items;
}

export async function fetchOrchestrations(): Promise<OrchestrationInfo[]> {
  return (await request<{ items: OrchestrationInfo[] }>("/api/v1/orchestrations")).items;
}

export async function fetchProjects(): Promise<ProjectSummary[]> {
  return (await request<{ items: ProjectSummary[] }>("/api/v1/projects")).items;
}

export interface CreateProjectInput {
  name: string;
  code: string;
  owner?: string;
  customer?: string;
}

export async function createProject(input: CreateProjectInput): Promise<ProjectSummary> {
  return request<ProjectSummary>("/api/v1/projects", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input)
  });
}

export async function fetchLanding(projectId: string): Promise<LandingOverview> {
  return request<LandingOverview>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/landing`);
}

export async function fetchEvidence(projectId: string): Promise<LandingEvidence[]> {
  return (await request<{ items: LandingEvidence[] }>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/evidence`)).items;
}

export interface AddEvidenceInput {
  address: string;
  source?: string;
  signals?: string[];
  facts?: Record<string, unknown>;
  observed_at?: string;
}

export async function addEvidence(projectId: string, input: AddEvidenceInput): Promise<LandingEvidence> {
  const response = await request<{ evidence: LandingEvidence }>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/evidence`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input)
  });
  return response.evidence;
}

export interface ProjectActionProjection {
  onboarding_ids: string[];
  project_ids: string[];
}

export async function fetchProjectActions(projectId: string): Promise<ProjectActionProjection> {
  return request<ProjectActionProjection>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/actions`);
}

export async function fetchCandidates(projectId: string): Promise<LandingCandidate[]> {
  return (await request<{ items: LandingCandidate[] }>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/candidates`)).items;
}

export interface LandingRefreshResult {
  execution: Execution;
  overview: LandingOverview;
}

export async function refreshLanding(projectId: string): Promise<LandingRefreshResult> {
  return request<LandingRefreshResult>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/refreshes`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: "{}"
  });
}

export async function updateCandidate(
  candidateId: string,
  projectId: string,
  status: "confirmed" | "rejected",
  objectType?: string
): Promise<LandingCandidate> {
  const body: Record<string, unknown> = { project_id: scoped(projectId), status };
  if (objectType) body.object_type = objectType;
  const response = await request<{ candidate: LandingCandidate }>(`/api/v1/candidates/${encodeURIComponent(candidateId)}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  });
  return response.candidate;
}

export async function runFunction(functionId: string, input: unknown, targetObject?: string, projectId = ""): Promise<Record<string, unknown>> {
  const body: Record<string, unknown> = { project_id: scoped(projectId), input };
  if (targetObject) body.target_object = targetObject;
  return request<Record<string, unknown>>(`/api/v1/functions/${encodeURIComponent(functionId)}/runs`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  });
}

export async function runOrchestration(id: string, input: Record<string, unknown>, confirm: boolean, projectId: string): Promise<Execution> {
  return request<Execution>(`/api/v1/orchestrations/${encodeURIComponent(id)}/runs`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ project_id: scoped(projectId), input, confirm })
  });
}

export async function fetchAccessConfig(projectId: string): Promise<AccessConfig> {
  return request<AccessConfig>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/access`);
}

export async function saveAccessRanges(projectId: string, ranges: Array<{ category: string; input: string }>): Promise<AccessConfig> {
  return request<AccessConfig>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/access/ranges`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ranges })
  });
}

export interface AccessCredentialInput {
  type_id: string;
  fields: Record<string, string>;
  range_ids: string[];
}

export async function createAccessCredential(projectId: string, input: AccessCredentialInput): Promise<AccessCredential> {
  const response = await request<{ credential: AccessCredential }>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/access/credentials`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input)
  });
  return response.credential;
}

export async function updateAccessCredential(projectId: string, credentialId: string, input: AccessCredentialInput): Promise<AccessCredential> {
  const response = await request<{ credential: AccessCredential }>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/access/credentials/${encodeURIComponent(credentialId)}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input)
  });
  return response.credential;
}

export async function deleteAccessCredential(projectId: string, credentialId: string): Promise<void> {
  const response = await fetch(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/access/credentials/${encodeURIComponent(credentialId)}`, { method: "DELETE" });
  if (!response.ok) {
    const text = await response.text();
    throw new Error(`删除凭据失败：${response.status} ${text}`);
  }
}

export interface ProjectTransferConflict {
  existing: { id: string; name: string; code: string; ranges: number; manual_credentials: number; discovered_credentials: number };
  incoming: { name: string; code: string; ranges: number; manual_credentials: number };
  replaces: { ranges: number; manual_credentials: number; discovered_credentials: number };
}

export class ProjectTransferConflictError extends Error {
  readonly code: string;
  readonly conflict: ProjectTransferConflict;
  constructor(message: string, code: string, conflict: ProjectTransferConflict) {
    super(message);
    this.name = "ProjectTransferConflictError";
    this.code = code;
    this.conflict = conflict;
  }
}

export interface ProjectExportFile { blob: Blob; filename: string }

export async function exportProjectTransfer(projectId: string, passphrase: string): Promise<ProjectExportFile> {
  const response = await fetch(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/exports`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ passphrase })
  });
  if (!response.ok) {
    const body = await response.text();
    let message = body || `${response.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string; code?: string };
      if (parsed.error) message = parsed.code ? `${parsed.code}: ${parsed.error}` : parsed.error;
    } catch { /* keep raw body */ }
    throw new Error(message);
  }
  const disposition = response.headers.get("Content-Disposition") ?? "";
  const match = disposition.match(/filename="?([^";]+)"?/i);
  return { blob: await response.blob(), filename: match?.[1] || "project.opsproj" };
}

export interface ProjectImportResult {
  project: { id: string; name: string; identity_key: string };
  overwritten: boolean;
  ranges: number;
  credentials: number;
}

export async function importProjectTransfer(file: File, passphrase: string, overwrite = false): Promise<ProjectImportResult> {
  const form = new FormData();
  form.append("file", file, file.name || "project.opsproj");
  form.append("passphrase", passphrase);
  form.append("overwrite", overwrite ? "true" : "false");
  const response = await fetch("/api/v1/projects/imports", { method: "POST", body: form });
  const text = await response.text();
  let payload: unknown = null;
  try { payload = text ? JSON.parse(text) : null; } catch { payload = null; }
  if (response.status === 409) {
    const data = payload as { error?: string; code?: string; conflict?: ProjectTransferConflict } | null;
    if (data?.conflict) throw new ProjectTransferConflictError(data.error || "project.conflict", data.code || "project.conflict", data.conflict);
  }
  if (!response.ok) {
    const data = payload as { error?: string; code?: string } | null;
    const message = data?.error ? (data.code ? `${data.code}: ${data.error}` : data.error) : (text || `${response.status}`);
    throw new Error(message);
  }
  return payload as ProjectImportResult;
}

export async function fetchOnboardingPlan(projectId: string): Promise<OnboardingPlan> {
  return request<OnboardingPlan>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/onboarding/plan`);
}

export async function startOnboardingRun(projectId: string, previousExecutionId = "", confirm = false): Promise<Execution> {
  const body: Record<string, unknown> = {};
  if (previousExecutionId) body.previous_execution_id = previousExecutionId;
  body.confirm = confirm;
  return request<Execution>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/onboarding/runs`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  });
}

export async function retryOnboardingRun(projectId: string, runId: string, confirm = false): Promise<Execution> {
  return request<Execution>(`/api/v1/projects/${encodeURIComponent(scoped(projectId))}/onboarding/runs/${encodeURIComponent(runId)}/retry`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ confirm })
  });
}

export interface CreateExecutionOptions {
  capabilityId?: string;
  input?: unknown;
  targetObject?: string;
}

export async function createExecution(projectId: string, type: string, title: string, options: CreateExecutionOptions = {}): Promise<Execution> {
  const body: Record<string, unknown> = { project_id: scoped(projectId), type, title };
  if (options.capabilityId) body.capability_id = options.capabilityId;
  if (options.input !== undefined) body.input = options.input;
  if (options.targetObject) body.target_object = options.targetObject;
  return request<Execution>("/api/v1/executions", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  });
}

export async function fetchExecution(projectId: string, id: string): Promise<Execution> {
  const query = new URLSearchParams({ project_id: scoped(projectId) });
  return request<Execution>(`/api/v1/executions/${encodeURIComponent(id)}?${query.toString()}`);
}

export async function cancelExecution(projectId: string, id: string): Promise<Execution> {
  const query = new URLSearchParams({ project_id: scoped(projectId) });
  return request<Execution>(`/api/v1/executions/${encodeURIComponent(id)}/cancel?${query.toString()}`, { method: "POST" });
}

export async function fetchExecutions(projectId: string, limit = 50): Promise<Execution[]> {
  const query = new URLSearchParams({ project_id: scoped(projectId), limit: String(limit) });
  return (await request<{ items: Execution[] }>(`/api/v1/executions?${query.toString()}`)).items;
}

export async function createAssociation(input: {
  project_id: string;
  source_id: string;
  target_id: string;
  kind: string;
}): Promise<Association> {
  return (
    await request<{ association: Association }>("/api/v1/associations", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input)
    })
  ).association;
}

export async function fetchObjectTypes(): Promise<ObjectTypeRef[]> {
  return (await request<{ items: ObjectTypeRef[] }>("/api/v1/object-types")).items;
}

export async function fetchRelations(): Promise<RelationRef[]> {
  return (await request<{ items: RelationRef[] }>("/api/v1/relations")).items;
}

export async function fetchObjects(objectType: string, projectId: string): Promise<Asset[]> {
  const items: Asset[] = [];
  let cursor = "";
  for (;;) {
    const query = new URLSearchParams();
    query.set("project_id", scoped(projectId));
    if (objectType) query.set("type", objectType);
    query.set("limit", "500");
    if (cursor) query.set("cursor", cursor);
    const page = await request<{ items: Asset[]; next_cursor?: string }>(`/api/v1/objects?${query.toString()}`);
    items.push(...page.items);
    if (!page.next_cursor) break;
    cursor = page.next_cursor;
  }
  return items;
}

export async function fetchObject(projectId: string, id: string): Promise<ObjectDetail> {
  const query = new URLSearchParams({ project_id: scoped(projectId) });
  return request<ObjectDetail>(`/api/v1/objects/${encodeURIComponent(id)}?${query.toString()}`);
}

export async function fetchTimeline(projectId: string, id: string): Promise<TimelineEntry[]> {
  const query = new URLSearchParams({ project_id: scoped(projectId) });
  return (await request<{ items: TimelineEntry[] }>(`/api/v1/objects/${encodeURIComponent(id)}/timeline?${query.toString()}`)).items;
}

export async function createObject(input: {
  project_id?: string;
  object_type: string;
  identity_key: string;
  name: string;
  labels?: Record<string, string>;
}): Promise<Asset> {
  return (
    await request<{ asset: Asset }>("/api/v1/objects", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input)
    })
  ).asset;
}

export async function fetchArtifacts(projectId: string, executionId: string): Promise<ArtifactInfo[]> {
  const query = new URLSearchParams({ project_id: scoped(projectId) });
  return (
    await request<{ items: ArtifactInfo[] }>(`/api/v1/executions/${encodeURIComponent(executionId)}/artifacts?${query.toString()}`)
  ).items;
}

export function artifactLink(id: string, projectId: string): string {
  const query = new URLSearchParams({ project_id: scoped(projectId) });
  return `/api/v1/artifacts/${encodeURIComponent(id)}?${query.toString()}`;
}

export async function createDiscovery(projectId: string, scenario: string, input: unknown): Promise<Execution> {
  return request<Execution>("/api/v1/discoveries", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ project_id: scoped(projectId), scenario, input })
  });
}

export function subscribeExecution(
  projectId: string,
  id: string,
  onEvent: (event: ExecutionEvent) => void,
  onSnapshot: (execution: Execution) => void
): ExecutionSubscription {
  const query = new URLSearchParams({ project_id: scoped(projectId) });
  const source = new EventSource(`/api/v1/executions/${encodeURIComponent(id)}/events?${query.toString()}`);
  let pollTimer: number | undefined;
  let closed = false;

  const poll = async () => {
    if (closed) return;
    try { onSnapshot(await fetchExecution(projectId, id)); } catch { /* next tick may recover */ }
  };
  const stopPolling = () => { if (pollTimer !== undefined) { window.clearInterval(pollTimer); pollTimer = undefined; } };
  const startPolling = () => { if (closed || pollTimer !== undefined) return; void poll(); pollTimer = window.setInterval(poll, 2000); };
  const handle = (event: Event) => {
    const message = event as MessageEvent;
    try { onEvent(JSON.parse(message.data) as ExecutionEvent); } catch { /* ignore malformed frame */ }
  };
  source.addEventListener("execution", handle);
  source.addEventListener("progress", handle);
  source.addEventListener("message", handle);
  source.onopen = () => stopPolling();
  source.onerror = () => startPolling();
  return { close: () => { closed = true; stopPolling(); source.close(); } };
}
