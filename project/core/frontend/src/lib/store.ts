import { computed, reactive } from "vue";
import type {
  Asset,
  Execution,
  ExecutionStatus,
  ModuleInfo,
  ObjectDetail,
  ObjectTypeRef,
  RelationRef,
  TimelineEntry,
  UIFragment,
  WorkflowInfo
} from "../types";
import {
  fetchExecutions,
  fetchFragments,
  fetchModules,
  fetchObject,
  fetchObjectTypes,
  fetchObjects,
  fetchRelations,
  fetchTimeline,
  fetchWorkflows
} from "./api";

export type Stage = "S0" | "S1" | "S2" | "S3" | "S4";
export type ViewKey = "home" | "map" | "objects" | "flows" | "executions" | "registry";
export type PerspectiveKey = "organization" | "location" | "project" | "system" | "flow";

export const stages: { id: Stage; title: string; hint: string }[] = [
  { id: "S0", title: "首次启动", hint: "环境自检与项目初始化" },
  { id: "S1", title: "采集/导入", hint: "交付采集与交接包校验" },
  { id: "S2", title: "基线确认", hint: "缺口审查与关系合并" },
  { id: "S3", title: "日常运维", hint: "驾驶舱、检索与排障" },
  { id: "S4", title: "事件/变更", hint: "执行、确认与回滚" }
];

export const perspectives: { id: PerspectiveKey; title: string; hint: string; types: string[] }[] = [
  { id: "organization", title: "组织", hint: "客户 → 项目 → 人员", types: ["customer", "project", "personnel"] },
  { id: "location", title: "位置", hint: "省 → 数据中心 → 机房 → 机架", types: ["province", "datacenter", "room", "rack", "position"] },
  { id: "project", title: "项目", hint: "项目 → 服务器 → OS/服务", types: ["project", "server", "os", "mysql", "k8s_cluster"] },
  { id: "system", title: "系统", hint: "服务器 → OS → 服务", types: ["server", "os", "mysql", "k8s_cluster"] },
  { id: "flow", title: "流程", hint: "编排与执行", types: [] }
];

const runningStatuses: ExecutionStatus[] = ["pending", "running", "retrying", "waiting_confirmation"];

export const state = reactive({
  stage: "S0" as Stage,
  stageOverride: false,
  view: "home" as ViewKey,
  perspective: "project" as PerspectiveKey,
  projects: [] as Asset[],
  objects: [] as Asset[],
  objectTypes: [] as ObjectTypeRef[],
  relations: [] as RelationRef[],
  modules: [] as ModuleInfo[],
  workflows: [] as WorkflowInfo[],
  fragments: [] as UIFragment[],
  executions: [] as Execution[],
  selectedExecutionId: "",
  selectedId: "",
  detail: null as ObjectDetail | null,
  timeline: [] as TimelineEntry[],
  search: "",
  typeFilter: "",
  loading: false,
  error: "",
  asOf: ""
});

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

export const perspectiveObjects = computed(() => {
  const definition = perspectives.find((item) => item.id === state.perspective);
  if (!definition || definition.types.length === 0) {
    return filteredObjects.value;
  }
  const allowed = new Set(definition.types);
  return filteredObjects.value.filter((item) => allowed.has(item.object_type));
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

export const project = computed(() => state.projects[0] ?? null);

function stageFromData(): Stage {
  if (state.objects.length === 0) {
    return "S0";
  }
  if (state.executions.length === 0) {
    return "S1";
  }
  if (project.value) {
    const key = "ops.baseline." + project.value.id;
    if (!window.localStorage.getItem(key)) {
      return "S2";
    }
  }
  return "S3";
}

export async function loadAll(): Promise<void> {
  state.loading = true;
  state.error = "";
  try {
    const [modules, workflows, fragments, objectTypes, relations, objects, executions] = await Promise.all([
      fetchModules(),
      fetchWorkflows(),
      fetchFragments(),
      fetchObjectTypes(),
      fetchRelations(),
      fetchObjects(""),
      fetchExecutions()
    ]);
    state.modules = modules;
    state.workflows = workflows;
    state.fragments = fragments;
    state.objectTypes = objectTypes;
    state.relations = relations;
    state.objects = objects;
    state.projects = objects.filter((item) => item.object_type === "project");
    state.executions = executions;
    if (state.selectedExecutionId && !executions.some((item) => item.id === state.selectedExecutionId)) {
      state.selectedExecutionId = "";
    }
    if (!state.stageOverride) {
      state.stage = stageFromData();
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
  state.view = view;
}

export function selectExecution(id: string): void {
  state.selectedExecutionId = id;
  state.view = "executions";
}

export function setPerspective(perspective: PerspectiveKey): void {
  state.perspective = perspective;
  if (perspective === "flow") {
    state.view = "flows";
  }
}

export function setStage(stage: Stage): void {
  state.stage = stage;
  state.stageOverride = true;
  window.localStorage.setItem("ops.stage.override", stage);
}

export function confirmBaseline(): void {
  if (project.value) {
    window.localStorage.setItem("ops.baseline." + project.value.id, new Date().toISOString());
  }
  setStage("S3");
}

export function restoreStageOverride(): void {
  const saved = window.localStorage.getItem("ops.stage.override") as Stage | null;
  if (saved && stages.some((item) => item.id === saved)) {
    state.stage = saved;
    state.stageOverride = true;
  }
}

export function restoreFromURL(): void {
  const params = new URLSearchParams(window.location.hash.replace(/^#/, ""));
  const view = params.get("view") as ViewKey | null;
  if (view && ["home", "map", "objects", "flows", "executions", "registry"].includes(view)) {
    state.view = view;
  }
  const perspective = params.get("perspective") as PerspectiveKey | null;
  if (perspective && perspectives.some((item) => item.id === perspective)) {
    state.perspective = perspective;
  }
  const stage = params.get("stage") as Stage | null;
  if (stage && stages.some((item) => item.id === stage)) {
    state.stage = stage;
    state.stageOverride = true;
  }
  state.selectedId = params.get("object") ?? "";
  state.selectedExecutionId = params.get("exec") ?? "";
  state.typeFilter = params.get("type") ?? "";
  state.search = params.get("q") ?? "";
}

export function syncURL(): void {
  const params = new URLSearchParams();
  if (state.view !== "home") {
    params.set("view", state.view);
  }
  if (state.perspective !== "project") {
    params.set("perspective", state.perspective);
  }
  if (state.stageOverride) {
    params.set("stage", state.stage);
  }
  if (state.selectedId) {
    params.set("object", state.selectedId);
  }
  if (state.selectedExecutionId) {
    params.set("exec", state.selectedExecutionId);
  }
  if (state.typeFilter) {
    params.set("type", state.typeFilter);
  }
  if (state.search.trim()) {
    params.set("q", state.search.trim());
  }
  const query = params.toString();
  const next = window.location.pathname + window.location.search + (query ? "#" + query : "");
  window.history.replaceState(null, "", next);
}
