import { computed, reactive } from "vue";
import type {
  AccessConfig,
  AccessCredential,
  Asset,
  Execution,
  ExecutionStatus,
  FunctionInfo,
  LandingCandidate,
  LandingEvidence,
  LandingOverview,
  ModuleInfo,
  ObjectDetail,
  ObjectTypeRef,
  OnboardingPlan,
  OrchestrationInfo,
  ProjectSummary,
  RelationRef,
  TimelineEntry,
  UIFragment,
  WorkflowInfo
} from "../types";
import {
  cancelExecution,
  fetchCandidates,
  fetchAccessConfig,
  fetchExecution,
  fetchEvidence,
  fetchExecutions,
  fetchFragments,
  fetchFunctions,
  fetchLanding,
  fetchModules,
  fetchObject,
  fetchObjectTypes,
  fetchObjects,
  fetchOnboardingPlan,
  fetchOrchestrations,
  fetchProjectActions,
  fetchProjects,
  fetchRelations,
  fetchTimeline,
  fetchWorkflows
} from "./api";
import type { AccessCredentialInput } from "./api";
import {
  createAccessCredential,
  deleteAccessCredential,
  retryOnboardingRun,
  runOrchestration,
  saveAccessRanges,
  startOnboardingRun,
  subscribeExecution,
  updateAccessCredential
} from "./api";

export type ViewKey = "command" | "platform" | "objects" | "actions" | "patrol" | "access" | "executions";
export type PlatformTab = "functions" | "orchestrations" | "registry";
export type ObjectMode = "list" | "map";
export type PerspectiveKey = "organization" | "location" | "project" | "system";

export const perspectives: { id: PerspectiveKey; title: string; types: string[] }[] = [
  { id: "organization", title: "组织", types: ["customer", "project", "personnel"] },
  { id: "location", title: "位置", types: ["province", "datacenter", "room", "rack", "position"] },
  { id: "project", title: "项目", types: ["project", "server", "os", "mysql", "k8s_cluster", "k8s_pod"] },
  { id: "system", title: "系统", types: ["server", "os", "mysql", "k8s_cluster", "k8s_pod"] }
];

const runningStatuses: ExecutionStatus[] = ["pending", "running", "retrying", "waiting_confirmation"];
const workspaceViews: ViewKey[] = ["objects", "actions", "patrol", "access", "executions"];
const workspaceProjectStorageKey = "ops-platform.workspace.last-project";
let commandDetailSeq = 0;
let workspaceLoadSeq = 0;

function validProjectId(id: string | null | undefined): string {
  return id && state.projects.some((item) => item.project.id === id) ? id : "";
}

function rememberedProjectId(): string {
  try {
    return validProjectId(window.localStorage.getItem(workspaceProjectStorageKey));
  } catch {
    return "";
  }
}

function rememberWorkspaceProject(id: string): void {
  try {
    window.localStorage.setItem(workspaceProjectStorageKey, id);
  } catch {
    // Storage may be unavailable; the in-memory project context still works.
  }
}

export function resolveWorkspaceProjectId(): string {
  const urlProject = new URLSearchParams(window.location.hash.replace(/^#/, "")).get("project");
  return validProjectId(urlProject) || validProjectId(state.selectedProjectId) || rememberedProjectId() || state.projects[0]?.project.id || "";
}

export const state = reactive({
  view: "command" as ViewKey,
  platformTab: "functions" as PlatformTab,
  commandProjectId: "",
  selectedProjectId: "",
  objectMode: "list" as ObjectMode,
  perspective: "project" as PerspectiveKey,
  projects: [] as ProjectSummary[],
  landing: null as LandingOverview | null,
  evidence: [] as LandingEvidence[],
  candidates: [] as LandingCandidate[],
  commandExecutions: [] as Execution[],
  accessConfig: null as AccessConfig | null,
  onboardingPlan: null as OnboardingPlan | null,
  onboardingActionIds: [] as string[],
  projectActionIds: [] as string[],
  objects: [] as Asset[],
  objectTypes: [] as ObjectTypeRef[],
  relations: [] as RelationRef[],
  modules: [] as ModuleInfo[],
  workflows: [] as WorkflowInfo[],
  functions: [] as FunctionInfo[],
  orchestrations: [] as OrchestrationInfo[],
  fragments: [] as UIFragment[],
  executions: [] as Execution[],
  selectedExecutionId: "",
  selectedFunctionId: "",
  selectedOrchestrationId: "",
  selectedId: "",
  detail: null as ObjectDetail | null,
  timeline: [] as TimelineEntry[],
  search: "",
  typeFilter: "",
  objectFacet: "",
  loading: false,
  error: ""
});

export const project = computed(() => state.projects.find((item) => item.project.id === state.selectedProjectId)?.project ?? null);
export const commandProject = computed(() => state.projects.find((item) => item.project.id === state.commandProjectId) ?? null);
export const hasProject = computed(() => Boolean(project.value));
export const hasProjects = computed(() => state.projects.length > 0);
export const hasObjects = computed(() => state.objects.length > 0);
export const hasExecutions = computed(() => state.executions.length > 0);
export const inWorkspace = computed(() => workspaceViews.includes(state.view));

export function objectTypeInfo(name: string): ObjectTypeRef | undefined {
  return state.objectTypes.find((item) => item.name === name);
}

export function isMappableType(name: string): boolean {
  const declaration = objectTypeInfo(name);
  return Boolean(declaration && declaration.category !== "configuration");
}

export const selectedObject = computed<Asset | null>(() => {
  if (state.detail?.asset.id === state.selectedId) return state.detail.asset;
  return state.objects.find((item) => item.id === state.selectedId) ?? null;
});

export const runningExecutions = computed(() => state.executions.filter((item) => runningStatuses.includes(item.status)));
export const selectedExecution = computed<Execution | null>(() => state.executions.find((item) => item.id === state.selectedExecutionId) ?? null);

export const projectActions = computed<OrchestrationInfo[]>(() => {
  const ids = new Set(state.projectActionIds);
  return state.orchestrations.filter((item) => ids.has(item.id));
});

export const onboardingActions = computed<OrchestrationInfo[]>(() => {
  const ids = new Set(state.onboardingActionIds);
  return state.orchestrations.filter((item) => ids.has(item.id));
});

export const filteredObjects = computed(() => {
  const query = state.search.trim().toLowerCase();
  return state.objects.filter((item) => {
    if (state.typeFilter && item.object_type !== state.typeFilter) return false;
    if (!query) return true;
    return [item.name, item.identity_key, item.ip, item.vendor, item.os]
      .filter(Boolean)
      .some((value) => String(value).toLowerCase().includes(query));
  });
});

export const facetedObjects = computed(() => {
  if (!state.objectFacet) return filteredObjects.value;
  return filteredObjects.value.filter((item) => objectTypeInfo(item.object_type)?.category === state.objectFacet);
});

export const mappableObjects = computed(() => state.objects.filter((item) => isMappableType(item.object_type)));

export const perspectiveObjects = computed(() => {
  const definition = perspectives.find((item) => item.id === state.perspective);
  if (!definition || definition.types.length === 0) return mappableObjects.value;
  const allowed = new Set(definition.types);
  return mappableObjects.value.filter((item) => allowed.has(item.object_type));
});

export const availablePerspectives = computed(() => {
  const present = new Set(mappableObjects.value.map((item) => item.object_type));
  return perspectives.filter((item) => item.types.some((type) => present.has(type)));
});

export const availableViews = computed<ViewKey[]>(() => {
  if (!state.selectedProjectId) return ["command", "platform"];
  return ["command", "platform", ...workspaceViews];
});

export const countsByType = computed(() => {
  const counts = new Map<string, number>();
  for (const item of state.objects) counts.set(item.object_type, (counts.get(item.object_type) ?? 0) + 1);
  return Array.from(counts.entries())
    .map(([type, count]) => ({ type, title: state.objectTypes.find((item) => item.name === type)?.display_name ?? type, count }))
    .sort((left, right) => right.count - left.count);
});

export const relationGroups = computed(() => {
  const groups = new Map<string, number>();
  for (const relation of state.detail?.associations ?? []) groups.set(relation.kind, (groups.get(relation.kind) ?? 0) + 1);
  return Array.from(groups.entries()).map(([kind, count]) => ({ kind, count }));
});

function normalizeView(): void {
  if (workspaceViews.includes(state.view) && !state.selectedProjectId) state.view = "command";
  if (!availablePerspectives.value.some((item) => item.id === state.perspective)) {
    state.perspective = availablePerspectives.value[0]?.id ?? "project";
  }
}

async function loadPlatform(): Promise<void> {
  const [modules, workflows, functions, orchestrations, fragments, objectTypes, relations] = await Promise.all([
    fetchModules(), fetchWorkflows(), fetchFunctions(), fetchOrchestrations(), fetchFragments(), fetchObjectTypes(), fetchRelations()
  ]);
  state.modules = modules;
  state.workflows = workflows;
  state.functions = functions;
  state.orchestrations = orchestrations;
  state.fragments = fragments;
  state.objectTypes = objectTypes;
  state.relations = relations;
}

async function loadProjects(): Promise<void> {
  state.projects = await fetchProjects();
  if (!validProjectId(state.selectedProjectId)) {
    state.selectedProjectId = resolveWorkspaceProjectId();
  }
  if (state.commandProjectId && !state.projects.some((item) => item.project.id === state.commandProjectId)) state.commandProjectId = "";
  if (state.selectedProjectId && !state.projects.some((item) => item.project.id === state.selectedProjectId)) {
    state.selectedProjectId = "";
    state.objects = [];
    state.executions = [];
    state.onboardingActionIds = [];
    state.projectActionIds = [];
    state.accessConfig = null;
    state.onboardingPlan = null;
    state.detail = null;
    state.timeline = [];
  }
}

export async function loadCommandDetail(): Promise<void> {
  if (state.view !== "command") return;
  const id = state.commandProjectId;
  const seq = ++commandDetailSeq;
  if (!id) {
    state.landing = null;
    state.evidence = [];
    state.candidates = [];
    state.commandExecutions = [];
    state.onboardingActionIds = [];
    state.projectActionIds = [];
    state.accessConfig = null;
    state.onboardingPlan = null;
    return;
  }
  if (state.landing?.project.id !== id) {
    state.landing = null;
    state.evidence = [];
    state.candidates = [];
    state.commandExecutions = [];
    state.onboardingActionIds = [];
    state.projectActionIds = [];
    state.accessConfig = null;
    state.onboardingPlan = null;
  }
  try {
    const [landing, evidence, candidates, executions, projection, accessConfig, onboardingPlan] = await Promise.all([
      fetchLanding(id), fetchEvidence(id), fetchCandidates(id), fetchExecutions(id), fetchProjectActions(id), fetchAccessConfig(id), fetchOnboardingPlan(id)
    ]);
    if (seq !== commandDetailSeq || state.commandProjectId !== id || state.view !== "command") return;
    state.landing = landing;
    state.evidence = evidence;
    state.candidates = candidates;
    state.commandExecutions = executions;
    state.onboardingActionIds = projection.onboarding_ids;
    state.projectActionIds = projection.project_ids;
    state.accessConfig = accessConfig;
    state.onboardingPlan = onboardingPlan;
  } catch (error) {
    if (seq === commandDetailSeq && state.commandProjectId === id && state.view === "command") {
      state.error = String(error);
    }
  }
}

export async function reloadCommandCenter(): Promise<void> {
  try {
    await loadProjects();
    await loadCommandDetail();
  } catch (error) {
    state.error = String(error);
  }
}

export async function loadWorkspace(): Promise<void> {
  if (!workspaceViews.includes(state.view)) return;
  const id = state.selectedProjectId;
  const seq = ++workspaceLoadSeq;
  if (!id) {
    state.objects = [];
    state.executions = [];
    state.selectedId = "";
    state.detail = null;
    state.timeline = [];
    return;
  }
  state.loading = true;
  state.objects = [];
  state.executions = [];
  state.landing = null;
  state.candidates = [];
  state.onboardingActionIds = [];
  state.projectActionIds = [];
  state.selectedId = "";
  state.detail = null;
  state.timeline = [];
  try {
    const [objects, executions, landing, candidates, projection] = await Promise.all([
      fetchObjects("", id),
      fetchExecutions(id),
      fetchLanding(id),
      fetchCandidates(id),
      fetchProjectActions(id)
    ]);
    if (seq !== workspaceLoadSeq || state.selectedProjectId !== id || !workspaceViews.includes(state.view)) return;
    state.objects = objects.filter((item) => item.object_type !== "project" && objectTypeInfo(item.object_type)?.category !== "configuration");
    state.executions = executions;
    state.landing = landing;
    state.candidates = candidates;
    state.onboardingActionIds = projection.onboarding_ids;
    state.projectActionIds = projection.project_ids;
    if (state.selectedExecutionId && !executions.some((item) => item.id === state.selectedExecutionId)) state.selectedExecutionId = "";
    normalizeView();
    if (state.selectedId && state.objects.some((item) => item.id === state.selectedId)) {
      await selectObject(state.selectedId);
    } else if (state.objects.length > 0) {
      await selectObject(state.objects[0].id);
    } else {
      state.selectedId = "";
      state.detail = null;
      state.timeline = [];
    }
  } catch (error) {
    if (seq === workspaceLoadSeq && state.selectedProjectId === id && workspaceViews.includes(state.view)) {
      state.error = String(error);
    }
  } finally {
    if (seq === workspaceLoadSeq) state.loading = false;
  }
}

export async function loadAll(): Promise<void> {
  state.loading = true;
  state.error = "";
  try {
    await Promise.all([loadPlatform(), loadProjects()]);
    if (!validProjectId(state.selectedProjectId)) {
      state.selectedProjectId = resolveWorkspaceProjectId();
    }
    normalizeView();
    if (workspaceViews.includes(state.view) && state.selectedProjectId) await loadWorkspace();
    if (workspaceViews.includes(state.view) && state.selectedProjectId) rememberWorkspaceProject(state.selectedProjectId);
    if (state.view === "command") await loadCommandDetail();
  } catch (error) {
    state.error = String(error);
  } finally {
    state.loading = false;
  }
}


export function executionTerminal(status: ExecutionStatus): boolean {
  return ["success", "failed", "timeout", "skipped", "partial", "cancelled"].includes(status);
}

export async function runProjectOrchestration(id: string, input: Record<string, unknown>, confirm: boolean, projectId: string): Promise<Execution> {
  return runOrchestration(id, input, confirm, projectId);
}

export async function persistAccessCredential(projectId: string, credentialId: string, input: AccessCredentialInput): Promise<AccessCredential> {
  return credentialId ? updateAccessCredential(projectId, credentialId, input) : createAccessCredential(projectId, input);
}

export async function removeAccessCredential(projectId: string, credentialId: string): Promise<void> {
  await deleteAccessCredential(projectId, credentialId);
}

export async function persistAccessRanges(projectId: string, ranges: Array<{ category: string; input: string }>): Promise<void> {
  await saveAccessRanges(projectId, ranges);
}

export async function startProjectOnboarding(projectId: string, previousExecutionId = "", confirm = false): Promise<Execution> {
  return startOnboardingRun(projectId, previousExecutionId, confirm);
}

export async function retryProjectOnboarding(projectId: string, runId: string, confirm = false): Promise<Execution> {
  return retryOnboardingRun(projectId, runId, confirm);
}

export async function cancelProjectExecution(projectId: string, executionId: string): Promise<Execution> {
  return cancelExecution(projectId, executionId);
}

export function watchExecution(projectId: string, id: string, onUpdate: (snapshot: Execution) => void, onError?: (message: string) => void): { close: () => void } {
  let closed = false;
  let subscription: { close: () => void } | undefined;
  const stop = (): void => {
    closed = true;
    subscription?.close();
    subscription = undefined;
  };
  const refresh = async (): Promise<void> => {
    try {
      const snapshot = await fetchExecution(projectId, id);
      if (closed) return;
      onUpdate(snapshot);
      if (executionTerminal(snapshot.status)) stop();
    } catch (reason) {
      if (!closed) onError?.(String(reason));
    }
  };
  subscription = subscribeExecution(projectId, id, () => { void refresh(); }, (snapshot) => {
    if (closed) return;
    onUpdate(snapshot);
    if (executionTerminal(snapshot.status)) stop();
  });
  void refresh();
  return { close: stop };
}

export async function refreshExecutions(): Promise<void> {
  try {
    if (state.selectedProjectId) state.executions = await fetchExecutions(state.selectedProjectId);
    if (state.commandProjectId && state.view === "command") state.commandExecutions = await fetchExecutions(state.commandProjectId);
  } catch {
    // Keep the last snapshot; the next tick may recover.
  }
}

export async function selectObject(id: string): Promise<void> {
  const projectId = state.selectedProjectId;
  if (!projectId) return;
  state.selectedId = id;
  const selected = state.objects.find((item) => item.id === id);
  if (selected && isMappableType(selected.object_type)) {
    const candidates = availablePerspectives.value.filter((item) => item.types.includes(selected.object_type));
    if (candidates.length > 0 && !candidates.some((item) => item.id === state.perspective)) state.perspective = candidates[0].id;
  }
  try {
    const [detail, timeline] = await Promise.all([fetchObject(projectId, id), fetchTimeline(projectId, id)]);
    if (state.selectedProjectId !== projectId || state.selectedId !== id) return;
    state.detail = detail;
    state.timeline = timeline;
  } catch (error) {
    state.error = String(error);
    state.detail = null;
    state.timeline = [];
  }
}

export async function setView(view: ViewKey): Promise<void> {
  if (view === "command") {
    state.view = view;
    await loadCommandDetail();
    return;
  }
  if (view === "platform") { state.view = view; return; }
  if (!workspaceViews.includes(view) || !state.selectedProjectId) { state.view = "command"; return; }
  if (view === "objects" && state.view !== "objects") { state.objectMode = "list"; state.typeFilter = ""; state.objectFacet = ""; }
  state.view = view;
}

export function setPlatformTab(tab: PlatformTab): void {
  state.platformTab = tab;
  state.view = "platform";
}

export async function openCommandProject(id: string): Promise<void> {
  state.commandProjectId = id;
  state.view = "command";
  await loadCommandDetail();
}

export function closeCommandProject(): void {
  state.commandProjectId = "";
  state.landing = null;
  state.evidence = [];
  state.candidates = [];
  state.commandExecutions = [];
  state.accessConfig = null;
  state.onboardingPlan = null;
}

export async function enterWorkspace(id?: string): Promise<void> {
  const target = id ? validProjectId(id) : resolveWorkspaceProjectId();
  if (!target) return;
  state.selectedProjectId = target;
  rememberWorkspaceProject(target);
  state.view = "objects";
  state.objectMode = "list";
  state.typeFilter = "";
  state.objectFacet = "";
  state.selectedId = "";
  await loadWorkspace();
}

export async function switchProject(id: string): Promise<void> {
  if (!validProjectId(id)) return;
  state.selectedProjectId = id;
  state.selectedId = "";
  state.selectedExecutionId = "";
  rememberWorkspaceProject(id);
  await loadWorkspace();
}

export async function openWorkspaceView(view: ViewKey): Promise<void> {
  if (!workspaceViews.includes(view)) return;
  const target = validProjectId(state.selectedProjectId) || resolveWorkspaceProjectId();
  if (!target) { state.view = "command"; return; }
  const projectChanged = state.selectedProjectId !== target;
  const entering = !workspaceViews.includes(state.view);
  state.selectedProjectId = target;
  rememberWorkspaceProject(target);
  if (view === "objects" && (entering || state.view !== "objects")) {
    state.objectMode = "list";
    state.typeFilter = "";
    state.objectFacet = "";
  }
  if (entering || projectChanged) state.selectedId = "";
  state.view = view;
  if (entering || projectChanged) await loadWorkspace();
}

export function openObjects(mode: ObjectMode = "list", options: { type?: string; facet?: string } = {}): void {
  if (!state.selectedProjectId) return;
  state.objectMode = mode;
  state.typeFilter = options.type ?? "";
  state.objectFacet = options.facet ?? "";
  state.view = "objects";
}

export function setObjectMode(mode: ObjectMode): void {
  if (!state.selectedProjectId) return;
  state.objectMode = mode;
  state.view = "objects";
}

export function selectExecution(id: string): void {
  state.selectedExecutionId = id;
  if (state.selectedProjectId) state.view = "executions";
}

export function openFunction(id: string): void {
  state.selectedFunctionId = id;
  state.platformTab = "functions";
  state.view = "platform";
}

export function openOrchestration(id: string): void {
  state.selectedOrchestrationId = id;
  state.platformTab = "orchestrations";
  state.view = "platform";
}

export function openProjectAction(id: string): void {
  state.selectedOrchestrationId = id;
  if (state.selectedProjectId) state.view = "actions";
}

export function setPerspective(perspective: PerspectiveKey): void {
  const definition = availablePerspectives.value.find((item) => item.id === perspective);
  if (!definition) return;
  state.perspective = perspective;
  const current = state.objects.find((item) => item.id === state.selectedId);
  if (current && isMappableType(current.object_type) && definition.types.includes(current.object_type)) return;
  const root = mappableObjects.value.find((item) => definition.types.includes(item.object_type));
  if (root) void selectObject(root.id);
}

export function restoreFromURL(): void {
  const params = new URLSearchParams(window.location.hash.replace(/^#/, ""));
  const rawView = params.get("view");
  state.view = "command";
  state.platformTab = "functions";
  state.objectMode = "list";
  if (rawView === "map") { state.view = "objects"; state.objectMode = "map"; }
  else if (rawView === "home") { state.view = "command"; }
  else if (rawView === "functions") { state.view = "platform"; state.platformTab = "functions"; }
  else if (rawView === "flows") { state.view = "platform"; state.platformTab = "orchestrations"; }
  else if (rawView === "registry") { state.view = "platform"; state.platformTab = "registry"; }
  else if (rawView === "platform") { state.view = "platform"; const tab = params.get("tab"); if (tab === "functions" || tab === "orchestrations" || tab === "registry") state.platformTab = tab; }
  else if (rawView && ["objects", "actions", "patrol", "access", "executions"].includes(rawView)) state.view = rawView as ViewKey;
  if (params.get("mode") === "map" && state.view === "objects") state.objectMode = "map";
  const perspective = params.get("perspective") as PerspectiveKey | null;
  if (perspective && perspectives.some((item) => item.id === perspective)) state.perspective = perspective;
  state.selectedProjectId = params.get("project") ?? "";
  state.commandProjectId = params.get("command_project") ?? "";
  state.selectedId = params.get("object") ?? "";
  state.selectedExecutionId = params.get("exec") ?? "";
  state.typeFilter = params.get("type") ?? "";
  state.objectFacet = params.get("facet") ?? "";
  state.search = params.get("q") ?? "";
}

export function syncURL(): void {
  const params = new URLSearchParams();
  if (state.view === "platform") {
    params.set("view", "platform");
    params.set("tab", state.platformTab);
  } else if (state.view !== "command") {
    params.set("view", state.view);
  }
  if (workspaceViews.includes(state.view) && state.selectedProjectId) params.set("project", state.selectedProjectId);
  if (state.view === "command" && state.commandProjectId) params.set("command_project", state.commandProjectId);
  if (state.view === "objects") {
    if (state.objectMode === "map") params.set("mode", "map");
    if (state.typeFilter) params.set("type", state.typeFilter);
    if (state.objectFacet) params.set("facet", state.objectFacet);
    if (state.search.trim()) params.set("q", state.search.trim());
    if (state.perspective !== "project") params.set("perspective", state.perspective);
    if (state.selectedId) params.set("object", state.selectedId);
  }
  if (state.view === "executions" && state.selectedExecutionId) params.set("exec", state.selectedExecutionId);
  const query = params.toString();
  const next = window.location.pathname + window.location.search + (query ? "#" + query : "");
  window.history.replaceState(null, "", next);
}
