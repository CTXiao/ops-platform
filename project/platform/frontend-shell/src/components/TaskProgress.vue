<script setup lang="ts">
import { computed } from "vue";
import type { Task } from "../types";

const props = defineProps<{ task: Task }>();

const steps = computed(() => props.task.nodes.flatMap((node) => node.steps));
const finished = computed(
  () =>
    steps.value.filter((step) =>
      ["success", "failed", "timeout", "skipped", "cancelled"].includes(step.status)
    ).length
);
const percent = computed(() =>
  steps.value.length === 0 ? 0 : Math.round((finished.value / steps.value.length) * 100)
);
</script>

<template>
  <section class="task-card">
    <header class="task-head">
      <div>
        <p class="eyebrow">{{ task.type }} · {{ task.id }}</p>
        <h2>{{ task.title }}</h2>
      </div>
      <span class="status" :data-status="task.status">{{ task.status }}</span>
    </header>

    <div class="progress-line" aria-label="task progress">
      <div class="progress-fill" :style="{ width: percent + '%' }"></div>
    </div>
    <p class="muted">{{ finished }} / {{ steps.length }} steps · {{ percent }}%</p>

    <div v-for="node in task.nodes" :key="node.id" class="node">
      <div class="node-head">
        <strong>{{ node.title }}</strong>
        <span class="status" :data-status="node.status">{{ node.status }}</span>
      </div>
      <ul class="steps">
        <li v-for="step in node.steps" :key="step.id" class="step" :data-status="step.status">
          <span class="dot"></span>
          <span class="step-title">{{ step.title }}</span>
          <span class="step-state">{{ step.status }}</span>
          <p v-if="step.message" class="step-message">{{ step.message }}</p>
        </li>
      </ul>
    </div>
  </section>
</template>
