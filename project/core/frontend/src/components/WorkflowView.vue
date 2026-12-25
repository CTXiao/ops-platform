<script setup lang="ts">
import { computed, ref } from "vue";
import { selectedExecution, state } from "../lib/store";
import UiEmpty from "../ui/UiEmpty.vue";
import UiStatus from "../ui/UiStatus.vue";

const selectedId = ref(state.workflows[0]?.id ?? "");

const active = computed(() => state.workflows.find((item) => item.id === selectedId.value) ?? state.workflows[0] ?? null);

function stepStatus(index: number): string {
  const execution = selectedExecution.value;
  if (!execution) {
    return "declared";
  }
  return execution.stages[index]?.status ?? "pending";
}
</script>

<template>
  <section class="flow-panel">
    <header class="list-head">
      <div>
        <p class="eyebrow">编排</p>
        <h2>{{ state.workflows.length }} 个已注册 workflow</h2>
        <p class="ui-hint">只读 DAG；选中执行时按 stage 顺序叠加状态。</p>
      </div>
      <select v-if="state.workflows.length" v-model="selectedId" aria-label="选择编排">
        <option v-for="item in state.workflows" :key="item.id" :value="item.id">{{ item.title }}</option>
      </select>
    </header>
    <UiEmpty v-if="!active" title="没有已注册编排" description="启用编排包后，这里会显示 workflow 与步骤。" />
    <template v-else>
      <div class="workflow-meta">
        <code>{{ active.id }}</code>
        <span class="tag">{{ active.module }}</span>
        <span class="ui-hint">{{ active.steps.length }} 步</span>
        <span v-if="selectedExecution" class="ui-hint">叠加执行 {{ selectedExecution.title }}</span>
      </div>
      <div class="flow-steps">
        <article v-for="(step, index) in active.steps" :key="step.id" class="flow-step">
          <header>
            <span class="step-index">{{ index + 1 }}</span>
            <strong>{{ step.title }}</strong>
            <UiStatus :status="stepStatus(index)" />
          </header>
          <code>{{ step.capability }}</code>
          <div class="flow-badges">
            <span v-if="step.confirm" class="badge warn">需确认</span>
            <span v-if="step.destructive" class="badge warn">破坏性</span>
            <span v-if="step.depends_on?.length" class="badge">依赖 {{ step.depends_on.join(",") }}</span>
          </div>
        </article>
      </div>
    </template>
  </section>
</template>
