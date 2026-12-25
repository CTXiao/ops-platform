<script setup lang="ts">
import { computed, onUnmounted, reactive, ref } from "vue";
import type { Execution, FunctionInfo } from "../types";
import { fetchExecution, runFunction } from "../lib/api";
import { project, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";
import UiStatus from "../ui/UiStatus.vue";

const props = defineProps<{ fn: FunctionInfo; targetObject?: string }>();
const emit = defineEmits<{ (event: "finished", execution: Execution): void }>();
const usedBy = computed(() => state.orchestrations.filter((item) => item.steps.some((step) => step.function === props.fn.id)));

const values = reactive<Record<string, string>>({});
const checks = reactive<Record<string, boolean>>({});
for (const field of props.fn.inputs ?? []) {
  values[field.name] = "";
  checks[field.name] = false;
}
const running = ref(false);
const error = ref("");
const execution = ref<Execution | null>(null);
const coreOutput = ref<unknown>(null);
let timer: number | undefined;

const terminals = ["success", "failed", "timeout", "partial", "cancelled", "skipped"];

function stop(): void {
  if (timer !== undefined) {
    window.clearInterval(timer);
    timer = undefined;
  }
}

function setBoolean(name: string, event: Event): void {
  checks[name] = (event.target as HTMLInputElement).checked;
}

onUnmounted(stop);

function buildInput(): Record<string, unknown> {
  const input: Record<string, unknown> = {};
  for (const field of props.fn.inputs ?? []) {
    const raw = field.name === "project_id" ? project.value?.id : field.type === "boolean" ? checks[field.name] : values[field.name];
    if (raw === "" || raw === undefined || raw === null) {
      if (field.required) {
        throw new Error("缺少必填输入：" + (field.description || field.name));
      }
      continue;
    }
    if (field.type === "boolean") {
      input[field.name] = Boolean(raw);
    } else if (field.type === "number" || field.type === "integer") {
      input[field.name] = Number(raw);
    } else if (field.type === "object" || field.type === "array") {
      input[field.name] = JSON.parse(String(raw));
    } else {
      input[field.name] = raw;
    }
  }
  return input;
}

async function run(): Promise<void> {
  error.value = "";
  execution.value = null;
  coreOutput.value = null;
  running.value = true;
  stop();
  try {
    const response = await runFunction(props.fn.id, buildInput(), props.targetObject);
    if (!("stages" in response)) {
      coreOutput.value = response.output ?? response;
      running.value = false;
      return;
    }
    const created = response as unknown as Execution;
    execution.value = created;
    emit("finished", created);
    if (terminals.includes(created.status)) {
      running.value = false;
      return;
    }
    timer = window.setInterval(async () => {
      try {
        const latest = await fetchExecution(created.id);
        execution.value = latest;
        if (terminals.includes(latest.status)) {
          running.value = false;
          stop();
          emit("finished", latest);
        }
      } catch {
        // Keep polling; next tick may recover.
      }
    }, 1000);
  } catch (reason) {
    error.value = String(reason);
    running.value = false;
  }
}
</script>

<template>
  <section class="function-panel">
    <header class="function-panel-head">
      <div>
        <p class="eyebrow">功能 · {{ fn.category || "other" }}</p>
        <h2>{{ fn.title }}</h2>
        <p class="ui-hint">{{ fn.description || fn.id }}</p>
        <p class="ui-hint">模块 {{ fn.module_id || "-" }} · 输入 {{ fn.inputs?.length || 0 }} · 输出 {{ fn.outputs?.length || 0 }} · handler {{ fn.handler.type }}:{{ fn.handler.id }}</p>
      </div>
      <div class="function-badges">
        <span class="tag">{{ fn.side_effect }}</span>
        <span class="tag">{{ fn.mode || "async" }}</span>
      </div>
    </header>
    <p v-if="usedBy.length" class="ui-hint">
      被编排引用：<span v-for="item in usedBy" :key="item.id" class="ref-chip">{{ item.title }}</span>
    </p>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <form class="function-form" @submit.prevent="run">
      <label v-for="field in fn.inputs || []" :key="field.name" class="function-field">
        <span>{{ field.description || field.name }}<b v-if="field.required"> *</b><small>{{ field.type }}</small></span>
        <template v-if="field.name === 'project_id'">
          <input :value="project?.name || '未选择项目'" disabled />
        </template>
        <template v-else-if="field.enum?.length">
          <select v-model="values[field.name]">
            <option value="">请选择</option>
            <option v-for="item in field.enum" :key="item" :value="item">{{ item }}</option>
          </select>
        </template>
        <template v-else-if="field.type === 'boolean'">
          <input :checked="checks[field.name]" type="checkbox" @change="setBoolean(field.name, $event)" />
        </template>
        <template v-else-if="field.type === 'object' || field.type === 'array'">
          <textarea v-model="values[field.name]" rows="3" placeholder="JSON" />
        </template>
        <template v-else>
          <input v-model="values[field.name]" :type="field.type === 'number' || field.type === 'integer' ? 'number' : 'text'" :placeholder="field.name" />
        </template>
      </label>
      <div class="action-row">
        <UiButton variant="primary" type="submit" :disabled="running">{{ running ? "执行中…" : "运行功能" }}</UiButton>
      </div>
    </form>
    <div v-if="execution" class="function-result">
      <h3>运行结果</h3>
      <p><UiStatus :status="execution.status" /> <code>{{ execution.id }}</code></p>
      <p v-if="execution.output_summary" class="output">{{ execution.output_summary }}</p>
      <p v-if="execution.error_message" class="error-line">{{ execution.error_code }} · {{ execution.error_message }}</p>
    </div>
    <div v-else-if="coreOutput" class="function-result">
      <h3>运行结果</h3>
      <pre class="output">{{ JSON.stringify(coreOutput, null, 2) }}</pre>
    </div>
    <UiEmpty v-else-if="!fn.inputs?.length" title="该功能无需输入" description="点击运行功能即可调用。" />
  </section>
</template>
