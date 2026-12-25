<script setup lang="ts">
import { ref } from "vue";
import { runningExecutions, selectExecution, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiStatus from "../ui/UiStatus.vue";

const collapsed = ref(false);

function progress(executionId: string): number {
  const execution = state.executions.find((item) => item.id === executionId);
  if (!execution) {
    return 0;
  }
  if (execution.stages.length === 0) {
    return execution.progress ?? 0;
  }
  const total = execution.stages.reduce((sum, stage) => sum + (Number.isFinite(stage.progress) ? stage.progress : 0), 0);
  return Math.round(total / execution.stages.length);
}
</script>

<template>
  <footer class="execution-dock" :class="{ collapsed }">
    <div class="dock-head">
      <div class="dock-title">
        <strong>执行</strong>
        <span class="ui-hint">{{ runningExecutions.length }} 个运行中</span>
      </div>
      <UiButton size="sm" @click="collapsed = !collapsed">{{ collapsed ? "展开" : "收起" }}</UiButton>
    </div>
    <div v-if="!collapsed" class="dock-body">
      <p v-if="runningExecutions.length === 0" class="ui-hint">当前没有运行中的执行。</p>
      <button
        v-for="item in runningExecutions"
        :key="item.id"
        class="dock-item"
        :class="{ active: state.selectedExecutionId === item.id }"
        @click="selectExecution(item.id)"
      >
        <span class="dock-name">{{ item.title }}</span>
        <UiStatus :status="item.status" />
        <span class="dock-progress"><span :style="{ width: progress(item.id) + '%' }"></span></span>
        <small>{{ progress(item.id) }}%</small>
      </button>
    </div>
  </footer>
</template>
