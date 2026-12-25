<script setup lang="ts">
import { computed } from "vue";
import { hasObjects, loadAll, runningExecutions, selectObject, setView, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiStatus from "../ui/UiStatus.vue";

const project = computed(() => state.projects[0] ?? null);

function onProject(event: Event): void {
  const id = (event.target as HTMLSelectElement).value;
  if (id) {
    void selectObject(id);
  }
}
</script>

<template>
  <header class="topbar">
    <div class="brand">
      <span class="brand-mark">OP</span>
      <div>
        <strong>Ops Platform</strong>
        <small>接维工作台</small>
      </div>
    </div>
    <button
      class="command-entry"
      :class="{ active: state.view === 'command' }"
      :aria-current="state.view === 'command' ? 'page' : undefined"
      @click="setView('command')"
    >
      <span aria-hidden="true">◆</span>指挥台
    </button>
    <div class="scope">
      <label for="project">当前项目</label>
      <select id="project" :value="project?.id ?? ''" @change="onProject">
        <option v-for="item in state.projects" :key="item.id" :value="item.id">{{ item.name }}</option>
      </select>
    </div>
    <input v-if="hasObjects && state.view === 'objects' && state.objectMode === 'list'" v-model="state.search" class="search" placeholder="搜索对象 / 身份 / IP / 厂商" aria-label="搜索对象" />
    <div class="topbar-right">
      <span v-if="runningExecutions.length" class="running-pill"><UiStatus status="running" :label="'运行中 ' + runningExecutions.length" /></span>
      <UiButton size="sm" @click="loadAll">刷新</UiButton>
    </div>
  </header>
</template>
