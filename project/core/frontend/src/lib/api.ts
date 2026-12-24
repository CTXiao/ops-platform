import type {
  ArtifactInfo,
  Asset,
  Association,
  Capability,
  Execution,
  ExecutionEvent,
  FunctionInfo,
  ModuleInfo,
  ObjectDetail,
  ObjectTypeRef,
  OrchestrationInfo,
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
    throw new Error(`${path}: ${response.status} ${body}`);
  }
  return (await response.json()) as T;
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

export async function runFunction(functionId: string, input: unknown, targetObject?: string): Promise<Record<string, unknown>> {
  const body: Record<string, unknown> = { input };
  if (targetObject) {
    body.target_object = targetObject;
  }
  return request<Record<string, unknown>>(`/api/v1/functions/${encodeURIComponent(functionId)}/runs`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  });
}

export interface OrchestrationRunResult {
  id: string;
  status: string;
  steps: Array<{ id: string; title: string; status: string; outputs?: Record<string, unknown>; error?: string }>;
  error?: string;
}

export async function runOrchestration(id: string, input: Record<string, unknown>, confirm = false): Promise<OrchestrationRunResult> {
  return request<OrchestrationRunResult>(`/api/v1/orchestrations/${encodeURIComponent(id)}/runs`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ input, confirm })
  });
}

export interface CreateExecutionOptions {
  capabilityId?: string;
  input?: unknown;
  targetObject?: string;
}

export async function createExecution(type: string, title: string, options: CreateExecutionOptions = {}): Promise<Execution> {
  const body: Record<string, unknown> = { type, title };
  if (options.capabilityId) {
    body.capability_id = options.capabilityId;
  }
  if (options.input !== undefined) {
    body.input = options.input;
  }
  if (options.targetObject) {
    body.target_object = options.targetObject;
  }
  return request<Execution>("/api/v1/executions", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  });
}

export async function fetchExecution(id: string): Promise<Execution> {
  return request<Execution>(`/api/v1/executions/${encodeURIComponent(id)}`);
}

export async function fetchExecutions(limit = 50): Promise<Execution[]> {
  return (await request<{ items: Execution[] }>(`/api/v1/executions?limit=${limit}`)).items;
}

export async function createAssociation(input: {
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

export async function fetchObjects(objectType: string): Promise<Asset[]> {
  const items: Asset[] = [];
  let cursor = "";
  for (;;) {
    const query = new URLSearchParams();
    if (objectType) {
      query.set("type", objectType);
    }
    query.set("limit", "500");
    if (cursor) {
      query.set("cursor", cursor);
    }
    const page = await request<{ items: Asset[]; next_cursor?: string }>(`/api/v1/objects?${query.toString()}`);
    items.push(...page.items);
    if (!page.next_cursor) {
      break;
    }
    cursor = page.next_cursor;
  }
  return items;
}

export async function fetchObject(id: string): Promise<ObjectDetail> {
  return request<ObjectDetail>(`/api/v1/objects/${encodeURIComponent(id)}`);
}

export async function fetchTimeline(id: string): Promise<TimelineEntry[]> {
  return (await request<{ items: TimelineEntry[] }>(`/api/v1/objects/${encodeURIComponent(id)}/timeline`)).items;
}

export async function createObject(input: {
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

export async function fetchArtifacts(executionId: string): Promise<ArtifactInfo[]> {
  return (
    await request<{ items: ArtifactInfo[] }>(
      `/api/v1/executions/${encodeURIComponent(executionId)}/artifacts`
    )
  ).items;
}

export function artifactLink(id: string): string {
  return `/api/v1/artifacts/${encodeURIComponent(id)}`;
}

export async function createDiscovery(scenario: string, input: unknown): Promise<Execution> {
  return request<Execution>("/api/v1/discoveries", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ scenario, input })
  });
}

export function subscribeExecution(
  id: string,
  onEvent: (event: ExecutionEvent) => void,
  onSnapshot: (execution: Execution) => void
): ExecutionSubscription {
  const source = new EventSource(`/api/v1/executions/${encodeURIComponent(id)}/events`);
  let pollTimer: number | undefined;
  let closed = false;

  const poll = async () => {
    if (closed) {
      return;
    }
    try {
      onSnapshot(await fetchExecution(id));
    } catch {
      // Keep polling; the next tick may succeed after a transient outage.
    }
  };

  const stopPolling = () => {
    if (pollTimer !== undefined) {
      window.clearInterval(pollTimer);
      pollTimer = undefined;
    }
  };

  const startPolling = () => {
    if (closed || pollTimer !== undefined) {
      return;
    }
    void poll();
    pollTimer = window.setInterval(poll, 2000);
  };

  const handle = (event: Event) => {
    const message = event as MessageEvent;
    try {
      onEvent(JSON.parse(message.data) as ExecutionEvent);
    } catch {
      // Ignore malformed progress frames; the next refresh reconciles state.
    }
  };

  source.addEventListener("execution", handle);
  source.addEventListener("progress", handle);
  source.addEventListener("message", handle);
  source.onopen = () => stopPolling();
  source.onerror = () => startPolling();

  return {
    close: () => {
      closed = true;
      stopPolling();
      source.close();
    }
  };
}
