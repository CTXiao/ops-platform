<script setup lang="ts">
import { enterWorkspace, inWorkspace, loadAll, runningExecutions, setView, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiStatus from "../ui/UiStatus.vue";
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
    <div class="topbar-right">
      <button v-if="inWorkspace && runningExecutions.length" class="running-pill" @click="setView('executions')"><UiStatus status="running" :label="'运行中 ' + runningExecutions.length" /></button>
      <UiButton size="sm" @click="loadAll">刷新</UiButton>
    </div>
  </header>
</template>
