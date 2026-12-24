<script setup lang="ts">
import { computed, ref } from "vue";
import { project, state } from "../lib/store";
import type { OrchestrationInfo } from "../types";
import FunctionPanel from "./FunctionPanel.vue";
import OrchestrationCanvas from "./OrchestrationCanvas.vue";
import WorkflowRunPanel from "./WorkflowRunPanel.vue";
import UiEmpty from "../ui/UiEmpty.vue";

const selectedId = ref(state.orchestrations[0]?.id ?? "");
const selectedStepId = ref(state.orchestrations[0]?.steps[0]?.id ?? "");

const selected = computed<OrchestrationInfo | null>(
  () => state.orchestrations.find((item) => item.id === selectedId.value) ?? state.orchestrations[0] ?? null
);
const selectedStep = computed(() => selected.value?.steps.find((step) => step.id === selectedStepId.value) ?? null);
const selectedFunction = computed(() =>
  selectedStep.value?.function ? state.functions.find((item) => item.id === selectedStep.value?.function) ?? null : null
);
const selectedMappings = computed(() => Object.entries(selectedStep.value?.inputs ?? {}));

function choose(id: string): void {
  selectedId.value = id;
  const orchestration = state.orchestrations.find((item) => item.id === id);
  selectedStepId.value = orchestration?.steps[0]?.id ?? "";
}

function inputSummary(orchestration: OrchestrationInfo): string {
  if (orchestration.inputs.length === 0) return "无流程输入";
  return orchestration.inputs.map((item) => item.name + (item.required ? "*" : "")).join(", ");
}

function missingInputs(orchestration: OrchestrationInfo): string[] {
  const missing: string[] = [];
  for (const input of orchestration.inputs) {
    if (input.required && input.type === "project_id" && !project.value) {
      missing.push(input.name);
    }
  }
  return missing;
}
</script>

<template>
  <section class="orchestration-view">
    <header class="list-head">
      <div>
        <p class="eyebrow">编排</p>
        <h2>{{ state.orchestrations.length }} 条固定编排</h2>
        <p class="ui-hint">编排只连接独立功能；点节点打开功能面板，可单独运行节点。</p>
      </div>
    </header>
    <UiEmpty v-if="!selected" title="暂无编排" description="orchestrations 下的 workflow 声明后会在这里出现。" />
    <div v-else class="orchestration-layout">
      <nav class="function-list">
        <button
          v-for="item in state.orchestrations"
          :key="item.id"
          class="function-item"
          :class="{ active: selected.id === item.id }"
          @click="choose(item.id)"
        >
          <strong>{{ item.title }}</strong>
          <small>{{ item.id }}</small>
          <span class="tag">{{ item.steps.length }} 步</span>
          <small>输入：{{ inputSummary(item) }}</small>
          <span class="tag">{{ missingInputs(item).length ? "缺 " + missingInputs(item).join(", ") : "可运行" }}</span>
        </button>
      </nav>
      <div class="orchestration-main">
        <div class="orchestration-head">
          <div>
            <h2>{{ selected.title }}</h2>
            <p class="ui-hint">{{ selected.id }} · {{ selected.module }}</p>
          </div>
          <div class="function-badges">
            <span class="tag">输入 {{ selected.inputs.length }}</span>
            <span class="tag">步骤 {{ selected.steps.length }}</span>
            <span class="tag">{{ missingInputs(selected).length ? "缺 " + missingInputs(selected).join(", ") : "可运行" }}</span>
          </div>
        </div>
        <OrchestrationCanvas :orchestration="selected" :selected-step-id="selectedStepId" @select="selectedStepId = $event" />
        <WorkflowRunPanel :key="selected.id" :orchestration="selected" />
        <p v-if="selectedMappings.length" class="step-mapping">
          输入映射：
          <code v-for="[key, source] in selectedMappings" :key="key">{{ key }} ← {{ source }}</code>
        </p>
        <div v-if="selectedStep" class="orchestration-step-panel">
          <FunctionPanel v-if="selectedFunction" :key="selectedStep.id + selectedFunction.id" :fn="selectedFunction" />
          <UiEmpty v-else :title="selectedStep.title" :description="'legacy capability 节点：' + (selectedStep.capability || '未绑定') + '（只读）'" />
        </div>
      </div>
    </div>
  </section>
</template>
