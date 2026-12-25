<script setup lang="ts">
import { computed, onUnmounted, reactive, ref } from "vue";
import type { Execution, OrchestrationInfo } from "../types";
import { cancelProjectExecution, project, runProjectOrchestration, watchExecution } from "../lib/store";
import TaskProgress from "./TaskProgress.vue";
import UiButton from "../ui/UiButton.vue";

const props = defineProps<{ orchestration: OrchestrationInfo; embedded?: boolean; projectId?: string; projectName?: string }>();
const emit = defineEmits<{ (event: "close"): void; (event: "finished", result: Execution): void }>();
const activeProjectId = computed(() => props.projectId || project.value?.id || "");
const activeProjectName = computed(() => props.projectName || project.value?.name || "当前项目");

const values = reactive<Record<string, string>>({});
const checks = reactive<Record<string, boolean>>({});
for (const input of props.orchestration.inputs) {
  values[input.name] = "";
  checks[input.name] = false;
}
const confirm = ref(false);
const running = ref(false);
const cancelling = ref(false);
const error = ref("");
const result = ref<Execution | null>(null);
let subscription: { close: () => void } | undefined;
let finishedId = "";

function setBoolean(name: string, event: Event): void {
  checks[name] = (event.target as HTMLInputElement).checked;
}
function buildInput(): Record<string, unknown> {
  const input: Record<string, unknown> = {};
  for (const field of props.orchestration.inputs) {
    const raw = field.name === "project_id" ? activeProjectId.value : field.type === "boolean" ? checks[field.name] : values[field.name];
    if (raw === "" || raw === undefined || raw === null) {
      if (field.required) throw new Error("缺少必填输入：" + field.name);
      continue;
    }
    if (field.type === "boolean") input[field.name] = Boolean(raw);
    else if (field.type === "number" || field.type === "integer") input[field.name] = Number(raw);
    else if (field.type === "object" || field.type === "array") input[field.name] = JSON.parse(String(raw));
    else input[field.name] = raw;
  }
  return input;
}
function terminal(status: string): boolean {
  return ["success", "failed", "timeout", "skipped", "partial", "cancelled"].includes(status);
}
function closeSubscription(): void {
  subscription?.close();
  subscription = undefined;
}
function accept(snapshot: Execution): void {
  if (!result.value || snapshot.id !== result.value.id) return;
  result.value = snapshot;
  if (terminal(snapshot.status)) {
    running.value = false;
    if (finishedId !== snapshot.id) { finishedId = snapshot.id; emit("finished", snapshot); }
  }
}
async function run(): Promise<void> {
  error.value = "";
  result.value = null;
  finishedId = "";
  closeSubscription();
  let input: Record<string, unknown>;
  try { input = buildInput(); } catch (reason) { error.value = String(reason); return; }
  running.value = true;
  try {
    const started = await runProjectOrchestration(props.orchestration.id, input, confirm.value, activeProjectId.value);
    result.value = started;
    if (terminal(started.status)) accept(started);
    subscription = watchExecution(activeProjectId.value, started.id, accept, (message) => { error.value = message; });
  } catch (reason) {
    error.value = String(reason);
    running.value = false;
  }
}
async function cancelRun(): Promise<void> {
  if (!result.value) return;
  error.value = "";
  cancelling.value = true;
  try { await cancelProjectExecution(activeProjectId.value, result.value.id); }
  catch (reason) { error.value = String(reason); }
  finally { cancelling.value = false; }
}
onUnmounted(closeSubscription);
</script>

<template>
  <section class="run-panel">
    <header class="run-panel-head">
      <div>
        <p class="eyebrow">{{ props.embedded ? "项目动作" : "项目内作业" }} · {{ activeProjectName }}</p>
        <h3>{{ orchestration.title }}</h3>
      </div>
      <UiButton v-if="!props.embedded" size="sm" @click="emit('close')">返回节点</UiButton>
    </header>
    <p class="ui-hint">提交后立即返回一个根执行；独立 DAG 分支与多个运行可并发。确认节点必须在本次提交中明确确认；执行归属当前项目。</p>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <form class="function-form run-form" @submit.prevent="run">
      <label v-for="field in orchestration.inputs" :key="field.name" class="function-field" :class="{ wide: field.type === 'object' || field.type === 'array' }">
        <span>{{ field.name }}<b v-if="field.required"> *</b><small>{{ field.type }}</small></span>
        <input v-if="field.name === 'project_id'" :value="activeProjectName" disabled />
        <select v-else-if="field.enum?.length" v-model="values[field.name]">
          <option value="">请选择</option>
          <option v-for="item in field.enum" :key="item" :value="item">{{ item }}</option>
        </select>
        <input v-else-if="field.type === 'boolean'" :checked="checks[field.name]" type="checkbox" @change="setBoolean(field.name, $event)" />
        <textarea v-else-if="field.type === 'object' || field.type === 'array'" v-model="values[field.name]" rows="3" placeholder="JSON" />
        <input v-else v-model="values[field.name]" :type="field.type === 'number' || field.type === 'integer' ? 'number' : 'text'" :placeholder="field.name" />
      </label>
      <label class="inline-check wide"><input v-model="confirm" type="checkbox" /> 已人工确认（遇到 confirm 节点时）</label>
      <div class="action-row wide">
        <UiButton variant="primary" type="submit" :disabled="running">{{ running ? "执行中…" : props.embedded ? "运行项目作业" : "运行整条编排" }}</UiButton>
        <UiButton v-if="result && !terminal(result.status)" variant="danger" :disabled="cancelling" @click="cancelRun">{{ cancelling ? "取消中…" : "取消运行" }}</UiButton>
      </div>
    </form>
    <TaskProgress v-if="result" :execution="result" />
  </section>
</template>
