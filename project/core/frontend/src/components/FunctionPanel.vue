<script setup lang="ts">
import { computed, onUnmounted, reactive, ref } from "vue";
import type { Execution, FunctionInfo } from "../types";
import { fetchExecution, runFunction } from "../lib/api";
import { objectTypeInfo, openOrchestration, project, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";
import UiStatus from "../ui/UiStatus.vue";

const props = defineProps<{ fn: FunctionInfo; targetObject?: string; readonly?: boolean }>();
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

function subjectLabels(values?: string[]): string {
  if (!values?.length) return "通用 / 不限定对象";
  return values.map((name) => objectTypeInfo(name)?.display_name ?? name).join("、");
}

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
    const response = await runFunction(props.fn.id, buildInput(), props.targetObject, project.value?.id ?? "");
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
        const latest = await fetchExecution(project.value?.id ?? "", created.id);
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
        <p class="eyebrow">功能 · {{ fn.category_title }}</p>
        <h2>{{ fn.title }}</h2>
        <p v-if="fn.description" class="ui-hint">{{ fn.description }}</p>
      </div>
      <code class="function-id">{{ fn.id }}</code>
    </header>
    <dl class="function-meta">
      <div><dt>所属模块</dt><dd>{{ fn.module_id || "-" }}</dd></div>
      <div><dt>分类</dt><dd>{{ fn.category_title }} <code>{{ fn.category }}</code></dd></div>
      <div><dt>适用对象</dt><dd>{{ subjectLabels(fn.subject_types) }}</dd></div>
      <div><dt>受众</dt><dd><span class="meta-chip">{{ fn.audience }}</span></dd></div>
      <div><dt>副作用</dt><dd><span class="meta-chip">{{ fn.side_effect }}</span></dd></div>
      <div><dt>运行方式</dt><dd><span class="meta-chip">{{ fn.mode }}</span></dd></div>
      <div><dt>Handler</dt><dd><code>{{ fn.handler.type }}:{{ fn.handler.id }}</code></dd></div>
      <div><dt>输入 / 输出</dt><dd>{{ fn.inputs?.length || 0 }} / {{ fn.outputs?.length || 0 }} 字段</dd></div>
    </dl>
    <div v-if="usedBy.length" class="function-refs">
      <span class="meta-label">被编排引用</span>
      <button v-for="item in usedBy" :key="item.id" class="ref-chip" @click="openOrchestration(item.id)">{{ item.title }}</button>
    </div>
    <p v-if="readonly" class="ui-hint">平台能力页只展示定义与参数契约，不在此执行。实际使用必须带项目上下文：接维动作在指挥台，项目内作业在对应项目工作区。</p>
    <template v-else>
    <div class="panel-section-title"><h3>运行功能</h3><small>按声明输入输出直接调用</small></div>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <form class="function-form" @submit.prevent="run">
      <label v-for="field in fn.inputs || []" :key="field.name" class="function-field" :class="{ wide: field.type === 'object' || field.type === 'array' }">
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
    </template>
  </section>
</template>
