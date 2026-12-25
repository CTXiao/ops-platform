<script setup lang="ts">
import { computed, onMounted, onUnmounted, watch } from "vue";
import AccessView from "./components/AccessView.vue";
import CommandCenter from "./components/CommandCenter.vue";
import ExecutionDock from "./components/ExecutionDock.vue";
import ExecutionView from "./components/ExecutionView.vue";
import InspectorPanel from "./components/InspectorPanel.vue";
import ObjectWorkspace from "./components/ObjectWorkspace.vue";
import PatrolView from "./components/PatrolView.vue";
import PlatformView from "./components/PlatformView.vue";
import ProjectActionsView from "./components/ProjectActionsView.vue";
import SideNav from "./components/SideNav.vue";
import TopBar from "./components/TopBar.vue";
import { loadAll, refreshExecutions, restoreFromURL, runningExecutions, selectedObject, state, syncURL } from "./lib/store";

let timer: number | undefined;
const showInspector = computed(() => state.view === "objects" && Boolean(selectedObject.value));
const fullShell = computed(() => state.view === "command" || state.view === "platform");

onMounted(() => {
  restoreFromURL();
  void loadAll();
  timer = window.setInterval(() => { void refreshExecutions(); }, 2000);
});

watch(
  () => [state.view, state.platformTab, state.selectedProjectId, state.commandProjectId, state.objectMode, state.perspective, state.selectedId, state.selectedExecutionId, state.typeFilter, state.objectFacet, state.search],
  () => syncURL()
);

onUnmounted(() => { if (timer !== undefined) window.clearInterval(timer); });
</script>

<template>
  <div class="app-shell" :class="{ 'command-shell': fullShell }">
    <TopBar />
    <main v-if="state.view === 'command'" class="command-main">
      <p v-if="state.error" class="error" role="alert">{{ state.error }}</p>
      <p v-if="state.loading" class="loading-line">加载中…</p>
      <CommandCenter />
    </main>
    <main v-else-if="state.view === 'platform'" class="platform-main">
      <p v-if="state.error" class="error" role="alert">{{ state.error }}</p>
      <p v-if="state.loading" class="loading-line">加载中…</p>
      <PlatformView />
    </main>
    <div v-else class="app-body" :class="{ 'no-inspector': !showInspector }">
      <SideNav />
      <main class="app-main">
        <p v-if="state.error" class="error" role="alert">{{ state.error }}</p>
        <p v-if="state.loading" class="loading-line">加载中…</p>
        <ObjectWorkspace v-if="state.view === 'objects'" />
        <ProjectActionsView v-else-if="state.view === 'actions'" />
        <PatrolView v-else-if="state.view === 'patrol'" />
        <AccessView v-else-if="state.view === 'access'" />
        <ExecutionView v-else-if="state.view === 'executions'" />
      </main>
      <InspectorPanel v-if="showInspector" />
    </div>
    <ExecutionDock v-if="runningExecutions.length > 0" />
  </div>
</template>
