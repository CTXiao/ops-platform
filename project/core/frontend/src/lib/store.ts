import { computed, reactive } from "vue";
import type {
  Asset,
  Execution,
  ExecutionStatus,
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
import {
  fetchExecutions,
  fetchFragments,
  fetchFunctions,
  fetchModules,
  fetchObject,
  fetchObjectTypes,
  fetchObjects,
  fetchOrchestrations,
  fetchRelations,
  fetchTimeline,
  fetchWorkflows
} from "./api";

export type ViewKey = "command" | "functions" | "objects" | "flows" | "executions" | "registry";
export type ObjectMode = "list" | "map";
export type PerspectiveKey = "organization" | "location" | "project" | "system";

export const perspectives: { id: PerspectiveKey; title: string; hint: string; types: string[] }[] = [
  { id: "organization", title: "组织", hint: "客户 → 项目 → 人员", types: ["customer", "project", "personnel"] },
  { id: "location", title: "位置", hint: "省 → 数据中心 → 机房 → 机架", types: ["province", "datacenter", "room", "rack", "position"] },
  { id: "project", title: "项目", hint: "项目 → 服务器 → OS/服务", types: ["project", "server", "os", "mysql", "k8s_cluster", "k8s_pod"] },
  { id: "system", title: "系统", hint: "服务器 → OS → 服务", types: ["server", "os", "mysql", "k8s_cluster", "k8s_pod"] }
];

const runningStatuses: ExecutionStatus[] = ["pending", "running", "retrying", "waiting_confirmation"];

export const state = reactive({
  view: "command" as ViewKey,
  objectMode: "list" as ObjectMode,
  perspective: "project" as PerspectiveKey,
  projects: [] as Asset[],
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

export const project = computed(() => state.projects[0] ?? null);
export const hasProject = computed(() => state.projects.length > 0);
export const hasObjects = computed(() => state.objects.length > 0);
export const hasExecutions = computed(() => state.executions.length > 0);

export function objectTypeInfo(name: string): ObjectTypeRef | undefined {
  return state.objectTypes.find((item) => item.name === name);
}

export function isMappableType(name: string): boolean {
  const declaration = objectTypeInfo(name);
  return Boolean(declaration && declaration.category !== "configuration");
}

export const selectedObject = computed<Asset | null>(() => {
  if (state.detail?.asset.id === state.selectedId) {
    return state.detail.asset;
  }
  return state.objects.find((item) => item.id === state.selectedId) ?? null;
});

export const runningExecutions = computed(() =>
  state.executions.filter((item) => runningStatuses.includes(item.status))
);

export const selectedExecution = computed<Execution | null>(
  () => state.executions.find((item) => item.id === state.selectedExecutionId) ?? null
);

export const filteredObjects = computed(() => {
  const query = state.search.trim().toLowerCase();
  return state.objects.filter((item) => {
    if (state.typeFilter && item.object_type !== state.typeFilter) {
      return false;
    }
    if (!query) {
      return true;
    }
    return [item.name, item.identity_key, item.ip, item.vendor, item.os]
      .filter(Boolean)
      .some((value) => String(value).toLowerCase().includes(query));
  });
});

export const facetedObjects = computed(() => {
  if (!state.objectFacet) {
    return filteredObjects.value;
  }
  return filteredObjects.value.filter((item) => objectTypeInfo(item.object_type)?.category === state.objectFacet);
});

export const mappableObjects = computed(() => state.objects.filter((item) => isMappableType(item.object_type)));

export const perspectiveObjects = computed(() => {
  const definition = perspectives.find((item) => item.id === state.perspective);
  if (!definition || definition.types.length === 0) {
    return mappableObjects.value;
  }
  const allowed = new Set(definition.types);
  return mappableObjects.value.filter((item) => allowed.has(item.object_type));
});

export const availablePerspectives = computed(() => {
  const present = new Set(mappableObjects.value.map((item) => item.object_type));
  return perspectives.filter((item) => item.types.some((type) => present.has(type)));
});

export const availableViews = computed<ViewKey[]>(() => {
  if (!hasProject.value) {
    return [];
  }
  const views: ViewKey[] = ["functions"];
  if (hasObjects.value) {
    views.push("objects", "registry");
  }
  if (state.orchestrations.length > 0 || state.workflows.length > 0) {
    views.push("flows");
  }
  if (hasExecutions.value) {
    views.push("executions");
  }
  return views;
});

export const countsByType = computed(() => {
  const counts = new Map<string, number>();
  for (const item of state.objects) {
    counts.set(item.object_type, (counts.get(item.object_type) ?? 0) + 1);
  }
  return Array.from(counts.entries())
    .map(([type, count]) => ({
      type,
      title: state.objectTypes.find((item) => item.name === type)?.display_name ?? type,
      count
    }))
    .sort((left, right) => right.count - left.count);
});

export const relationGroups = computed(() => {
  const groups = new Map<string, number>();
  for (const relation of state.detail?.associations ?? []) {
    groups.set(relation.kind, (groups.get(relation.kind) ?? 0) + 1);
  }
  return Array.from(groups.entries()).map(([kind, count]) => ({ kind, count }));
});

function normalizeView(): void {
  if (state.view !== "command" && !availableViews.value.includes(state.view)) {
    state.view = "command";
  }
  if (!availablePerspectives.value.some((item) => item.id === state.perspective)) {
    state.perspective = availablePerspectives.value[0]?.id ?? "project";
  }
}

export async function loadAll(): Promise<void> {
  state.loading = true;
  state.error = "";
  try {
    const [modules, workflows, functions, orchestrations, fragments, objectTypes, relations, objects, executions] = await Promise.all([
      fetchModules(),
      fetchWorkflows(),
      fetchFunctions(),
      fetchOrchestrations(),
      fetchFragments(),
      fetchObjectTypes(),
      fetchRelations(),
      fetchObjects(""),
      fetchExecutions()
    ]);
    state.modules = modules;
    state.workflows = workflows;
    state.functions = functions;
    state.orchestrations = orchestrations;
    state.fragments = fragments;
    state.objectTypes = objectTypes;
    state.relations = relations;
    state.objects = objects;
    state.projects = objects.filter((item) => item.object_type === "project");
    state.executions = executions;
    if (state.selectedExecutionId && !executions.some((item) => item.id === state.selectedExecutionId)) {
      state.selectedExecutionId = "";
    }
    normalizeView();
    if (!hasProject.value) {
      state.selectedId = "";
      state.detail = null;
      state.timeline = [];
      state.view = "command";
      return;
    }
    if (state.selectedId && objects.some((item) => item.id === state.selectedId)) {
      await selectObject(state.selectedId);
    } else if (objects.length > 0) {
      await selectObject(objects[0].id);
    }
  } catch (error) {
    state.error = String(error);
  } finally {
    state.loading = false;
  }
}

export async function refreshExecutions(): Promise<void> {
  try {
    state.executions = await fetchExecutions();
  } catch {
    // Keep the last snapshot; the next tick may recover.
  }
}

export async function selectObject(id: string): Promise<void> {
  state.selectedId = id;
  const selected = state.objects.find((item) => item.id === id);
  if (selected && isMappableType(selected.object_type)) {
    const candidates = availablePerspectives.value.filter((item) => item.types.includes(selected.object_type));
    if (candidates.length > 0 && !candidates.some((item) => item.id === state.perspective)) {
      state.perspective = candidates[0].id;
    }
  }
  try {
    const [detail, timeline] = await Promise.all([fetchObject(id), fetchTimeline(id)]);
    state.detail = detail;
    state.timeline = timeline;
  } catch (error) {
    state.error = String(error);
    state.detail = null;
    state.timeline = [];
  }
}

export function setView(view: ViewKey): void {
  if (view === "command") {
    state.view = "command";
    return;
  }
  if (!availableViews.value.includes(view)) {
    state.view = "command";
    return;
  }
  if (view === "objects" && state.view !== "objects") {
    state.objectMode = "list";
    state.typeFilter = "";
    state.objectFacet = "";
  }
  state.view = view;
}

export function openObjects(mode: ObjectMode = "list", options: { type?: string; facet?: string } = {}): void {
  if (!hasProject.value) {
    return;
  }
  state.objectMode = mode;
  state.typeFilter = options.type ?? "";
  state.objectFacet = options.facet ?? "";
  state.view = "objects";
}

export function setObjectMode(mode: ObjectMode): void {
  if (!availableViews.value.includes("objects")) {
    return;
  }
  state.objectMode = mode;
  state.view = "objects";
}

export function selectExecution(id: string): void {
  state.selectedExecutionId = id;
  if (availableViews.value.includes("executions")) {
    state.view = "executions";
  }
}

export function openFunction(id: string): void {
  state.selectedFunctionId = id;
  state.view = "functions";
}

export function openOrchestration(id: string): void {
  state.selectedOrchestrationId = id;
  if (availableViews.value.includes("flows")) {
    state.view = "flows";
  }
}

export function setPerspective(perspective: PerspectiveKey): void {
  const definition = availablePerspectives.value.find((item) => item.id === perspective);
  if (!definition) {
    return;
  }
  state.perspective = perspective;
  const current = state.objects.find((item) => item.id === state.selectedId);
  if (current && isMappableType(current.object_type) && definition.types.includes(current.object_type)) {
    return;
  }
  const root = mappableObjects.value.find((item) => definition.types.includes(item.object_type));
  if (root) {
    void selectObject(root.id);
  }
}

export function restoreFromURL(): void {
  const params = new URLSearchParams(window.location.hash.replace(/^#/, ""));
  const view = params.get("view") as ViewKey | "map" | "home" | null;
  if (view === "map") {
    state.view = "objects";
    state.objectMode = "map";
  } else if (view === "home") {
    state.view = "command";
  } else if (view && ["command", "functions", "objects", "flows", "executions", "registry"].includes(view)) {
    state.view = view as ViewKey;
  }
  if (params.get("mode") === "map" && state.view === "objects") {
    state.objectMode = "map";
  } else if (params.get("mode") === "list" && state.view === "objects") {
    state.objectMode = "list";
  }
  const perspective = params.get("perspective") as PerspectiveKey | null;
  if (perspective && perspectives.some((item) => item.id === perspective)) {
    state.perspective = perspective;
  }
  state.selectedId = params.get("object") ?? "";
  state.selectedExecutionId = params.get("exec") ?? "";
  state.typeFilter = params.get("type") ?? "";
  state.objectFacet = params.get("facet") ?? "";
  state.search = params.get("q") ?? "";
}

export function syncURL(): void {
  const params = new URLSearchParams();
  if (state.view !== "command") {
    params.set("view", state.view);
  }
  if (state.view === "objects") {
    if (state.objectMode === "map") {
      params.set("mode", "map");
    }
    if (state.typeFilter) {
      params.set("type", state.typeFilter);
    }
    if (state.objectFacet) {
      params.set("facet", state.objectFacet);
    }
    if (state.search.trim()) {
      params.set("q", state.search.trim());
    }
    if (state.perspective !== "project") {
      params.set("perspective", state.perspective);
    }
    if (state.selectedId) {
      params.set("object", state.selectedId);
    }
  }
  if (state.view === "executions" && state.selectedExecutionId) {
    params.set("exec", state.selectedExecutionId);
  }
  const query = params.toString();
  const next = window.location.pathname + window.location.search + (query ? "#" + query : "");
  window.history.replaceState(null, "", next);
}
