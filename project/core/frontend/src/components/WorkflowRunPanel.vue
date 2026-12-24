<script setup lang="ts">
import { reactive, ref } from "vue";
import type { OrchestrationInfo } from "../types";
import { runOrchestration } from "../lib/api";
import type { OrchestrationRunResult } from "../lib/api";
import { project } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiStatus from "../ui/UiStatus.vue";

const props = defineProps<{ orchestration: OrchestrationInfo }>();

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
    const raw = field.name === "project_id" ? project.value?.id : field.type === "boolean" ? checks[field.name] : values[field.name];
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
    result.value = await runOrchestration(props.orchestration.id, buildInput(), confirm.value);
  } catch (reason) {
    error.value = String(reason);
  } finally {
    running.value = false;
  }
}
</script>

<template>
  <details class="workflow-run">
    <summary>运行整条编排</summary>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <form class="function-form" @submit.prevent="run">
      <label v-for="field in orchestration.inputs" :key="field.name" class="function-field">
        <span>{{ field.name }}<b v-if="field.required"> *</b><small>{{ field.type }}</small></span>
        <input v-if="field.name === 'project_id'" :value="project?.name || '未选择项目'" disabled />
        <select v-else-if="field.enum?.length" v-model="values[field.name]">
          <option value="">请选择</option>
          <option v-for="item in field.enum" :key="item" :value="item">{{ item }}</option>
        </select>
        <input v-else-if="field.type === 'boolean'" :checked="checks[field.name]" type="checkbox" @change="setBoolean(field.name, $event)" />
        <textarea v-else-if="field.type === 'object' || field.type === 'array'" v-model="values[field.name]" rows="2" placeholder="JSON" />
        <input v-else v-model="values[field.name]" :type="field.type === 'number' || field.type === 'integer' ? 'number' : 'text'" :placeholder="field.name" />
      </label>
      <label class="inline-check"><input v-model="confirm" type="checkbox" /> 已人工确认（遇到 confirm 节点时）</label>
      <div class="action-row">
        <UiButton variant="primary" type="submit" :disabled="running">{{ running ? "运行中…" : "运行整条编排" }}</UiButton>
      </div>
    </form>
    <div v-if="result" class="function-result">
      <p><UiStatus :status="result.status === 'success' ? 'success' : 'failed'" /> <code>{{ result.id }}</code></p>
      <ul class="compact-list">
        <li v-for="step in result.steps" :key="step.id">
          <span>{{ step.title || step.id }}</span>
          <UiStatus :status="step.status === 'success' ? 'success' : step.status === 'failed' ? 'failed' : 'pending'" />
          <small>{{ step.error || "" }}</small>
        </li>
      </ul>
    </div>
  </details>
</template>
