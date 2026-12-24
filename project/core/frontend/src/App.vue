<script setup lang="ts">
import { computed, onMounted, onUnmounted, watch } from "vue";
import ExecutionDock from "./components/ExecutionDock.vue";
import ExecutionView from "./components/ExecutionView.vue";
import FunctionCatalog from "./components/FunctionCatalog.vue";
import InspectorPanel from "./components/InspectorPanel.vue";
import ObjectList from "./components/ObjectList.vue";
import ObjectMap from "./components/ObjectMap.vue";
import Onboarding from "./components/Onboarding.vue";
import RegistryView from "./components/RegistryView.vue";
import SideNav from "./components/SideNav.vue";
import StageHome from "./components/StageHome.vue";
import TopBar from "./components/TopBar.vue";
import OrchestrationView from "./components/OrchestrationView.vue";
import { hasProject, loadAll, refreshExecutions, restoreFromURL, runningExecutions, selectedObject, state, syncURL } from "./lib/store";

let timer: number | undefined;
const showInspector = computed(() => Boolean(selectedObject.value));

onMounted(() => {
  restoreFromURL();
  void loadAll();
  timer = window.setInterval(() => {
    void refreshExecutions();
  }, 2000);
});

watch(
  () => [state.view, state.perspective, state.selectedId, state.selectedExecutionId, state.typeFilter, state.search],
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
  <div v-else class="app-shell">
    <TopBar />
    <div class="app-body" :class="{ 'no-inspector': !showInspector }">
      <SideNav />
      <main class="app-main">
        <p v-if="state.error" class="error" role="alert">{{ state.error }}</p>
        <p v-if="state.loading" class="loading-line">加载中…</p>
        <StageHome v-if="state.view === 'home'" />
        <FunctionCatalog v-else-if="state.view === 'functions'" />
        <ObjectMap v-else-if="state.view === 'map'" />
        <ObjectList v-else-if="state.view === 'objects'" />
        <OrchestrationView v-else-if="state.view === 'flows'" />
        <ExecutionView v-else-if="state.view === 'executions'" />
        <RegistryView v-else />
      </main>
      <InspectorPanel v-if="showInspector" />
    </div>
    <ExecutionDock v-if="runningExecutions.length > 0" />
  </div>
</template>
