<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import type { OrchestrationInfo } from "../types";
import { runOrchestration } from "../lib/api";
import type { OrchestrationRunResult } from "../lib/api";
import { project } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiStatus from "../ui/UiStatus.vue";

const props = defineProps<{ orchestration: OrchestrationInfo; embedded?: boolean; projectId?: string; projectName?: string }>();
const emit = defineEmits<{ (event: "close"): void; (event: "finished", result: OrchestrationRunResult): void }>();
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
const error = ref("");
const result = ref<OrchestrationRunResult | null>(null);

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

async function run(): Promise<void> {
  error.value = "";
  result.value = null;
  running.value = true;
  try {
    result.value = await runOrchestration(props.orchestration.id, buildInput(), confirm.value, activeProjectId.value);
    emit("finished", result.value);
  } catch (reason) {
    error.value = String(reason);
  } finally {
    running.value = false;
  }
}

function stepStatus(value: string): "success" | "failed" | "pending" {
  if (value === "success") return "success";
  if (value === "failed") return "failed";
  return "pending";
}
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
    <p class="ui-hint">按声明的固定 DAG 执行；确认节点需要人工确认。实际执行归属当前项目并记录 project_id。</p>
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
        <UiButton variant="primary" type="submit" :disabled="running">{{ running ? "运行中…" : props.embedded ? "运行项目作业" : "运行整条编排" }}</UiButton>
      </div>
    </form>
    <div v-if="result" class="function-result">
      <p><UiStatus :status="result.status === 'success' ? 'success' : 'failed'" /> <code>{{ result.id }}</code></p>
      <ul class="compact-list run-steps">
        <li v-for="step in result.steps" :key="step.id">
          <span>{{ step.title || step.id }}</span>
          <UiStatus :status="stepStatus(step.status)" />
        </li>
      </ul>
      <p v-if="result.error" class="error-line">{{ result.error }}</p>
      <ul v-if="result.steps.some((step) => step.error)" class="run-step-errors">
        <li v-for="step in result.steps.filter((item) => item.error)" :key="step.id"><code>{{ step.id }}</code> · {{ step.error }}</li>
      </ul>
    </div>
  </section>
</template>
