<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from "vue";
import { selectExecution, selectedExecution, state } from "../lib/store";
import TaskProgress from "./TaskProgress.vue";
import UiEmpty from "../ui/UiEmpty.vue";
import UiPanel from "../ui/UiPanel.vue";
import UiStatus from "../ui/UiStatus.vue";
import UiButton from "../ui/UiButton.vue";
import { artifactLink, fetchArtifacts } from "../lib/api";
import type { ArtifactInfo, ExecutionStatus } from "../types";

const executions = computed(() => state.executions.slice(0, 100));
const artifacts = ref<ArtifactInfo[]>([]);
const artifactError = ref("");
const replayIndex = ref(-1);
let replayTimer: number | undefined;

const highlightStageId = computed(() => {
  if (!selectedExecution.value || replayIndex.value < 0) {
    return null;
  }
  return selectedExecution.value.stages[replayIndex.value]?.id ?? null;
});

watch(
  () => selectedExecution.value?.id,
  async (id) => {
    stopReplay();
    artifacts.value = [];
    artifactError.value = "";
    if (!id) {
      return;
    }
    try {
      artifacts.value = await fetchArtifacts(state.selectedProjectId, id);
    } catch (error) {
      artifactError.value = String(error);
    }
  },
  { immediate: true }
);

function stopReplay(): void {
  if (replayTimer !== undefined) {
    window.clearInterval(replayTimer);
    replayTimer = undefined;
  }
  replayIndex.value = -1;
}

function startReplay(): void {
  const execution = selectedExecution.value;
  if (!execution || execution.stages.length === 0) {
    return;
  }
  stopReplay();
  replayIndex.value = 0;
  replayTimer = window.setInterval(() => {
    const current = selectedExecution.value;
    if (!current || replayIndex.value >= current.stages.length - 1) {
      stopReplay();
      return;
    }
    replayIndex.value += 1;
  }, 900);
}

onUnmounted(stopReplay);

function formatTime(value?: string | null): string {
  if (!value) {
    return "-";
  }
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}

function duration(start?: string | null, end?: string | null): string {
  if (!start) {
    return "-";
  }
  const from = new Date(start).getTime();
  const to = end ? new Date(end).getTime() : Date.now();
  if (Number.isNaN(from) || Number.isNaN(to)) {
    return "-";
  }
  const seconds = Math.max(0, Math.round((to - from) / 1000));
  return seconds < 60 ? seconds + "s" : Math.floor(seconds / 60) + "m " + (seconds % 60) + "s";
}

function statusOf(value?: string): ExecutionStatus {
  return (value ?? "pending") as ExecutionStatus;
}
</script>

<template>
  <section class="execution-view">
    <header class="list-head">
      <div>
        <p class="eyebrow">项目工作区 · 执行记录</p>
        <h2>{{ executions.length }} 条执行历史</h2>
        <p class="ui-hint">四层进度与证据；运行中的执行在底部 dock 常驻。</p>
      </div>
      <UiButton v-if="selectedExecution" size="sm" @click="startReplay">重放</UiButton>
    </header>
    <div class="execution-layout">
      <div class="execution-list">
        <button
          v-for="item in executions"
          :key="item.id"
          class="execution-row"
          :class="{ active: state.selectedExecutionId === item.id }"
          @click="selectExecution(item.id)"
        >
          <span>
            <strong>{{ item.title }}</strong>
            <small>{{ item.type }} · {{ item.created_at }}</small>
          </span>
          <UiStatus :status="item.status" />
        </button>
        <UiEmpty v-if="executions.length === 0" title="暂无执行" description="创建采集、发现或编排执行后，这里会显示四层进度。" />
      </div>
      <div class="execution-detail">
        <TaskProgress v-if="selectedExecution" :execution="selectedExecution" :highlight-stage-id="highlightStageId" />
        <UiPanel v-if="selectedExecution" title="执行时间线" hint="按阶段展示耗时与状态">
          <table class="data-table">
            <thead><tr><th>阶段</th><th>状态</th><th>进度</th><th>开始</th><th>耗时</th></tr></thead>
            <tbody>
              <tr v-for="stage in selectedExecution.stages" :key="stage.id">
                <td>{{ stage.name }}</td>
                <td><UiStatus :status="statusOf(stage.status)" /></td>
                <td>{{ stage.progress }}%</td>
                <td class="muted">{{ formatTime(stage.started_at) }}</td>
                <td class="muted">{{ duration(stage.started_at, stage.finished_at) }}</td>
              </tr>
            </tbody>
          </table>
        </UiPanel>
        <UiPanel v-if="selectedExecution" title="证据" hint="artifact 只按 id 下载">
          <p v-if="artifactError" class="error-line">{{ artifactError }}</p>
          <ul v-if="artifacts.length" class="compact-list">
            <li v-for="artifact in artifacts" :key="artifact.id">
              <span>{{ artifact.name || artifact.kind }}</span>
              <a :href="artifactLink(artifact.id, state.selectedProjectId)" target="_blank" rel="noreferrer">下载</a>
            </li>
          </ul>
          <p v-else class="ui-hint">暂无证据。</p>
        </UiPanel>
        <UiEmpty v-else title="选择一条执行" description="查看 stage、task、action、耗时、重试与证据。" />
      </div>
    </div>
  </section>
</template>
