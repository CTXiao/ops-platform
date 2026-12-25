<script setup lang="ts">
import { computed } from "vue";
import LayerOutput from "./LayerOutput.vue";
import type { Action, Execution, ExecutionStatus, Stage, Task } from "../types";

const props = defineProps<{ execution: Execution; highlightStageId?: string | null }>();

const labels: Record<ExecutionStatus, string> = {
  pending: "待执行",
  running: "执行中",
  success: "成功",
  failed: "失败",
  timeout: "超时",
  skipped: "跳过",
  retrying: "重试中",
  partial: "部分成功",
  waiting_confirmation: "等待确认",
  cancelled: "已取消"
};

const terminal = new Set<ExecutionStatus>([
  "success",
  "failed",
  "timeout",
  "skipped",
  "partial",
  "cancelled"
]);

const statusText = (status: ExecutionStatus): string => labels[status] ?? status;

const allActions = computed<Action[]>(() =>
  props.execution.stages.flatMap((stage: Stage) =>
    stage.tasks.flatMap((task: Task) => task.actions)
  )
);

const finishedActions = computed(
  () => allActions.value.filter((action) => terminal.has(action.status)).length
);

const safeProgress = (value: number): number => {
  const numeric = Number.isFinite(value) ? value : 0;
  return Math.max(0, Math.min(100, Math.round(numeric)));
};

const overall = computed(() => {
  const stages = props.execution.stages;
  if (stages.length === 0) {
    return 0;
  }
  const total = stages.reduce((sum, stage) => sum + safeProgress(stage.progress), 0);
  return Math.round(total / stages.length);
});

const duration = (start?: string | null, end?: string | null): string => {
  if (!start) {
    return "—";
  }
  const from = new Date(start).getTime();
  const to = end ? new Date(end).getTime() : Date.now();
  if (Number.isNaN(from) || Number.isNaN(to)) {
    return "—";
  }
  const seconds = Math.max(0, Math.round((to - from) / 1000));
  if (seconds < 60) {
    return `${seconds}s`;
  }
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) {
    return `${minutes}m ${seconds % 60}s`;
  }
  return `${Math.floor(minutes / 60)}h ${minutes % 60}m`;
};
</script>

<template>
  <section class="execution-card">
    <header class="task-head">
      <div>
        <p class="eyebrow">{{ execution.type }} · {{ execution.id }}</p>
        <h2>{{ execution.title }}</h2>
        <p class="muted meta-line">
          <span v-if="execution.operator">操作人 {{ execution.operator }}</span>
          <span v-if="execution.target_object">对象 {{ execution.target_object }}</span>
          <span>{{ execution.created_at }}</span>
        </p>
      </div>
      <span class="status" :data-status="execution.status">{{ statusText(execution.status) }}</span>
    </header>

    <div class="progress-line" aria-label="execution progress">
      <div class="progress-fill" :style="{ width: overall + '%' }"></div>
    </div>
    <p class="muted">
      {{ finishedActions }} / {{ allActions.length }} actions · {{ overall }}% ·
      耗时 {{ duration(execution.started_at, execution.finished_at) }}
    </p>

    <LayerOutput
      :summary="execution.output_summary"
      :output-ref="execution.output_ref"
      :error-code="execution.error_code"
      :error-message="execution.error_message"
    />
    <p v-if="execution.stages.length === 0" class="muted">暂无阶段</p>

    <div v-for="stage in execution.stages" :key="stage.id" class="stage" :class="{ replaying: stage.id === highlightStageId }">
      <div class="layer-head">
        <div>
          <strong>{{ stage.name }}</strong>
          <span class="muted"> · {{ stage.tasks.length }} tasks</span>
        </div>
        <div class="layer-meta">
          <span class="status" :data-status="stage.status">{{ statusText(stage.status) }}</span>
          <span class="muted">{{ safeProgress(stage.progress) }}%</span>
          <span class="muted">{{ duration(stage.started_at, stage.finished_at) }}</span>
          <span v-if="stage.stuck" class="badge warn">卡住</span>
          <span v-if="stage.retry_count" class="badge">重试 {{ stage.retry_count }}</span>
        </div>
      </div>
      <div class="progress-line small">
        <div class="progress-fill" :style="{ width: safeProgress(stage.progress) + '%' }"></div>
      </div>

      <LayerOutput
        :summary="stage.output_summary"
        :output-ref="stage.output_ref"
        :error-code="stage.error_code"
        :error-message="stage.error_message"
      />
      <div v-for="task in stage.tasks" :key="task.id" class="task">
        <div class="layer-head">
          <div>
            <strong>{{ task.name }}</strong>
            <span class="muted"> · {{ task.capability_id || "—" }} · {{ task.mode || "—" }}</span>
          </div>
          <div class="layer-meta">
            <span class="status" :data-status="task.status">{{ statusText(task.status) }}</span>
            <span class="muted">{{ safeProgress(task.progress) }}%</span>
            <span class="muted">{{ duration(task.started_at, task.finished_at) }}</span>
            <span v-if="task.stuck" class="badge warn">卡住</span>
            <span v-if="task.retry_count" class="badge">重试 {{ task.retry_count }}</span>
          </div>
        </div>

        <LayerOutput
          :summary="task.output_summary"
          :output-ref="task.output_ref"
          :error-code="task.error_code"
          :error-message="task.error_message"
        />
        <div v-for="action in task.actions" :key="action.id" class="action" :data-status="action.status">
          <div class="action-head">
            <strong>{{ action.name }}</strong>
            <span class="status" :data-status="action.status">{{ statusText(action.status) }}</span>
          </div>
          <div class="action-meta">
            <span>{{ safeProgress(action.progress) }}%</span>
            <span>{{ duration(action.started_at, action.finished_at) }}</span>
            <span v-if="action.retry_count">重试 {{ action.retry_count }}</span>
            <span v-if="action.stuck" class="badge warn">卡住</span>
            <span v-if="action.audit_id">审计 {{ action.audit_id }}</span>
          </div>
          <p v-if="action.output_summary" class="output">{{ action.output_summary }}</p>
          <p v-if="action.output_ref" class="muted">输出：{{ action.output_ref }}</p>
          <p v-if="action.error_code || action.error_message" class="error-line">
            {{ action.error_code || "ERROR" }} · {{ action.error_message || "执行失败" }}
          </p>
        </div>
      </div>
    </div>
  </section>
</template>
