<script setup lang="ts">
import { computed, onMounted, onUnmounted, watch } from "vue";
import CommandCenter from "./components/CommandCenter.vue";
import ExecutionDock from "./components/ExecutionDock.vue";
import ExecutionView from "./components/ExecutionView.vue";
import FunctionCatalog from "./components/FunctionCatalog.vue";
import InspectorPanel from "./components/InspectorPanel.vue";
import ObjectWorkspace from "./components/ObjectWorkspace.vue";
import Onboarding from "./components/Onboarding.vue";
import OrchestrationView from "./components/OrchestrationView.vue";
import RegistryView from "./components/RegistryView.vue";
import SideNav from "./components/SideNav.vue";
import TopBar from "./components/TopBar.vue";
import { hasProject, loadAll, refreshExecutions, restoreFromURL, runningExecutions, selectedObject, state, syncURL } from "./lib/store";

let timer: number | undefined;
const showInspector = computed(() => state.view === "objects" && Boolean(selectedObject.value));

onMounted(() => {
  restoreFromURL();
  void loadAll();
  timer = window.setInterval(() => {
    void refreshExecutions();
  }, 2000);
});

watch(
  () => [state.view, state.objectMode, state.perspective, state.selectedId, state.selectedExecutionId, state.typeFilter, state.objectFacet, state.search],
  () => syncURL()
);

onUnmounted(() => {
  if (timer !== undefined) {
    window.clearInterval(timer);
  }
});
</script>

<template>
  <div v-if="!hasProject" class="app-shell onboarding-shell-wrap">
    <Onboarding />
  </div>
  <div v-else class="app-shell" :class="{ 'command-shell': state.view === 'command' }">
    <TopBar />
    <main v-if="state.view === 'command'" class="command-main">
      <p v-if="state.error" class="error" role="alert">{{ state.error }}</p>
      <p v-if="state.loading" class="loading-line">加载中…</p>
      <CommandCenter />
    </main>
    <div v-else class="app-body" :class="{ 'no-inspector': !showInspector }">
      <SideNav />
      <main class="app-main">
        <p v-if="state.error" class="error" role="alert">{{ state.error }}</p>
        <p v-if="state.loading" class="loading-line">加载中…</p>
        <FunctionCatalog v-if="state.view === 'functions'" />
        <ObjectWorkspace v-else-if="state.view === 'objects'" />
        <OrchestrationView v-else-if="state.view === 'flows'" />
        <ExecutionView v-else-if="state.view === 'executions'" />
        <RegistryView v-else />
      </main>
      <InspectorPanel v-if="showInspector" />
    </div>
    <ExecutionDock v-if="runningExecutions.length > 0" />
  </div>
</template>
