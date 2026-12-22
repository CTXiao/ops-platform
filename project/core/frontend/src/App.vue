<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import TaskProgress from "./components/TaskProgress.vue";
import { createExecution, fetchCapabilities, subscribeExecution } from "./lib/api";
import type { ExecutionSubscription } from "./lib/api";
import type { Capability, Execution, ExecutionEvent } from "./types";

const capabilities = ref<Capability[]>([]);
const execution = ref<Execution | null>(null);
const events = ref<ExecutionEvent[]>([]);
const error = ref("");
let subscription: ExecutionSubscription | null = null;

onMounted(async () => {
  try {
    capabilities.value = await fetchCapabilities();
  } catch (err) {
    error.value = String(err);
  }
});

onUnmounted(() => {
  subscription?.close();
  subscription = null;
});

async function runDemo() {
  error.value = "";
  try {
    const created = await createExecution("inspection", "示例深度巡检");
    execution.value = created;
    events.value = [];
    subscription?.close();
    subscription = subscribeExecution(
      created.id,
      (event) => {
        events.value = [event, ...events.value].slice(0, 50);
      },
      (snapshot) => {
        if (execution.value?.id === snapshot.id) {
          execution.value = snapshot;
        }
      }
    );
  } catch (err) {
    error.value = String(err);
  }
}
</script>

<template>
  <main class="shell">
    <header class="hero">
      <div>
        <p class="eyebrow">V5 · offline ops workbench</p>
        <h1>Ops Platform</h1>
        <p class="muted">四层执行 · 阶段 / 任务 / 动作进度 · 全链路审计</p>
      </div>
      <button class="primary" @click="runDemo">创建示例执行</button>
    </header>

    <p v-if="error" class="error">{{ error }}</p>

    <section class="panel">
      <div class="panel-head">
        <h2>能力注册表</h2>
        <span class="muted">{{ capabilities.length }} capabilities</span>
      </div>
      <ul class="capability-list">
        <li v-for="capability in capabilities" :key="capability.id">
          <code>{{ capability.id }}</code>
          <span>{{ capability.title }}</span>
          <span class="tag">{{ capability.mode }}</span>
        </li>
      </ul>
    </section>

    <TaskProgress v-if="execution" :execution="execution" />

    <section v-if="events.length" class="panel">
      <div class="panel-head">
        <h2>实时事件</h2>
        <span class="muted">SSE / 断线降级轮询</span>
      </div>
      <ul class="event-list">
        <li v-for="(event, index) in events" :key="index">
          <span class="tag">{{ event.node_type }}</span>
          <span class="status" :data-status="event.status">{{ event.status }}</span>
          <span class="muted">{{ event.stage_id || "-" }} / {{ event.task_id || "-" }} / {{ event.action_id || "-" }}</span>
          <span class="muted">{{ event.message }}</span>
        </li>
      </ul>
    </section>
  </main>
</template>
