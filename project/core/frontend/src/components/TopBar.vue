<script setup lang="ts">
import { computed } from "vue";
import { loadAll, runningExecutions, selectObject, setStage, stages, state } from "../lib/store";
import type { Stage } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiStatus from "../ui/UiStatus.vue";

const project = computed(() => state.projects[0] ?? null);

function onProject(event: Event): void {
  const id = (event.target as HTMLSelectElement).value;
  if (id) {
    void selectObject(id);
  }
}

function onStage(event: Event): void {
  setStage((event.target as HTMLSelectElement).value as Stage);
}
</script>

<template>
  <header class="topbar">
    <div class="brand">
      <span class="brand-mark">OP</span>
      <div>
        <strong>Ops Platform</strong>
        <small>离线运维工作台</small>
      </div>
    </div>
    <div class="scope">
      <label for="project">项目</label>
      <select id="project" :value="project?.id ?? ''" @change="onProject">
        <option value="">未初始化</option>
        <option v-for="item in state.projects" :key="item.id" :value="item.id">{{ item.name }}</option>
      </select>
    </div>
    <input v-model="state.search" class="search" placeholder="搜索对象 / 身份 / IP / 厂商" aria-label="搜索对象" />
    <div class="topbar-right">
      <select :value="state.stage" aria-label="阶段" @change="onStage">
        <option v-for="item in stages" :key="item.id" :value="item.id">{{ item.title }}</option>
      </select>
      <span class="running-pill"><UiStatus status="running" :label="'运行中 ' + runningExecutions.length" /></span>
      <UiButton size="sm" @click="loadAll">刷新</UiButton>
    </div>
  </header>
</template>
