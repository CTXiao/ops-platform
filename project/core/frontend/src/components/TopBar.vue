<script setup lang="ts">
import { computed } from "vue";
import { enterWorkspace, hasObjects, inWorkspace, loadAll, project, runningExecutions, setView, state, switchProject } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiStatus from "../ui/UiStatus.vue";

const current = computed(() => project.value);

function onProject(event: Event): void {
  const id = (event.target as HTMLSelectElement).value;
  if (id) void switchProject(id);
}
</script>

<template>
  <header class="topbar">
    <div class="brand">
      <span class="brand-mark">OP</span>
      <div><strong>Ops Platform</strong><small>接维工作台</small></div>
    </div>
    <nav class="topbar-modes" aria-label="平台主导航">
      <button class="command-entry" :class="{ active: state.view === 'command' }" :aria-current="state.view === 'command' ? 'page' : undefined" @click="setView('command')">
        <span aria-hidden="true">◆</span>指挥台
      </button>
      <button
        class="command-entry workspace-entry"
        :class="{ active: inWorkspace }"
        :aria-current="inWorkspace ? 'page' : undefined"
        :disabled="state.projects.length === 0"
        :title="state.projects.length ? '进入项目工作区' : '请先在指挥台新建或接维项目'"
        :aria-label="state.projects.length ? '项目工作区' : '项目工作区（请先在指挥台新建或接维项目）'"
        @click="enterWorkspace()"
      >
        <span aria-hidden="true">▤</span>项目工作区
      </button>
      <button class="command-entry platform-entry" :class="{ active: state.view === 'platform' }" :aria-current="state.view === 'platform' ? 'page' : undefined" @click="setView('platform')">
        <span aria-hidden="true">▦</span>平台能力
      </button>
    </nav>
    <div v-if="inWorkspace && current" class="scope">
      <label for="project">当前项目</label>
      <select id="project" :value="current.id" @change="onProject">
        <option v-for="item in state.projects" :key="item.project.id" :value="item.project.id">{{ item.project.name }}</option>
      </select>
    </div>
    <span v-else-if="state.view === 'platform'" class="scope-mode">平台定义 · 不分项目</span>
    <input v-if="hasObjects && state.view === 'objects' && state.objectMode === 'list'" v-model="state.search" class="search" placeholder="搜索对象 / 身份 / IP / 厂商" aria-label="搜索对象" />
    <div class="topbar-right">
      <button v-if="inWorkspace && runningExecutions.length" class="running-pill" @click="setView('executions')"><UiStatus status="running" :label="'运行中 ' + runningExecutions.length" /></button>
      <UiButton size="sm" @click="loadAll">刷新</UiButton>
    </div>
  </header>
</template>
