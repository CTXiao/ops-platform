<script setup lang="ts">
import { onMounted, ref } from "vue";
import TaskProgress from "./components/TaskProgress.vue";
import { createTask, fetchCapabilities, subscribeTask } from "./lib/api";
import type { Capability, Task, TaskEvent } from "./types";

const capabilities = ref<Capability[]>([]);
const task = ref<Task | null>(null);
const events = ref<TaskEvent[]>([]);
const error = ref("");
let source: EventSource | null = null;

onMounted(async () => {
  try {
    capabilities.value = await fetchCapabilities();
  } catch (err) {
    error.value = String(err);
  }
});

async function runDemo() {
  error.value = "";
  try {
    task.value = await createTask("inspection", "示例深度巡检");
    events.value = [];
    if (source) {
      source.close();
    }
    source = subscribeTask(task.value.id, (event) => {
      events.value = [JSON.parse(event.data) as TaskEvent, ...events.value].slice(0, 20);
    });
  } catch (err) {
    error.value = String(err);
  }
}
</script>

<template>
  <main class="shell">
    <header class="hero">
      <div>
        <p class="eyebrow">V4 · offline ops workbench</p>
        <h1>Ops Platform</h1>
        <p class="muted">任务化执行 · 模块/任务/步骤进度 · 树状唯一真相源</p>
      </div>
      <button class="primary" @click="runDemo">创建示例巡检任务</button>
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

    <TaskProgress v-if="task" :task="task" />

    <section v-if="events.length" class="panel">
      <div class="panel-head">
        <h2>实时事件</h2>
        <span class="muted">SSE</span>
      </div>
      <ul class="event-list">
        <li v-for="(event, index) in events" :key="index">
          <span class="tag">{{ event.status }}</span>
          <span>{{ event.node_id || "-" }} / {{ event.step_id || "-" }}</span>
          <span class="muted">{{ event.message }}</span>
        </li>
      </ul>
    </section>
  </main>
</template>
