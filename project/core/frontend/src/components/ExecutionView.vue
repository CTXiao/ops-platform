<script setup lang="ts">
import { computed } from "vue";
import { selectExecution, selectedExecution, state } from "../lib/store";
import TaskProgress from "./TaskProgress.vue";
import UiEmpty from "../ui/UiEmpty.vue";
import UiStatus from "../ui/UiStatus.vue";

const executions = computed(() => state.executions.slice(0, 100));
</script>

<template>
  <section class="execution-view">
    <header class="list-head">
      <div>
        <p class="eyebrow">执行</p>
        <h2>{{ executions.length }} 条执行历史</h2>
        <p class="ui-hint">四层进度与证据；运行中的执行在底部 dock 常驻。</p>
      </div>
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
        <TaskProgress v-if="selectedExecution" :execution="selectedExecution" />
        <UiEmpty v-else title="选择一条执行" description="查看 stage、task、action、耗时、重试与证据。" />
      </div>
    </div>
  </section>
</template>
