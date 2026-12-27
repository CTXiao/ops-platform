<script setup lang="ts">
import { nextTick } from "vue";
import { setPlatformTab, state } from "../lib/store";
import type { PlatformTab } from "../lib/store";
import FunctionCatalog from "./FunctionCatalog.vue";
import OrchestrationView from "./OrchestrationView.vue";
import PageHeader from "./PageHeader.vue";
import RegistryView from "./RegistryView.vue";

const tabs: { id: PlatformTab; title: string }[] = [
  { id: "functions", title: "功能定义" },
  { id: "orchestrations", title: "编排定义" },
  { id: "registry", title: "注册表" }
];

function focusPlatformTab(tab: PlatformTab): void {
  setPlatformTab(tab);
  void nextTick(() => document.getElementById("platform-tab-" + tab)?.focus());
}
function movePlatformTab(delta: number): void {
  const index = tabs.findIndex((tab) => tab.id === state.platformTab);
  const next = tabs[(index + delta + tabs.length) % tabs.length];
  focusPlatformTab(next.id);
}
</script>

<template>
  <section class="platform-view">
    <PageHeader title="平台能力">
      <div class="platform-tabs" role="tablist" aria-label="平台能力分类">
        <button
          v-for="tab in tabs"
          :id="'platform-tab-' + tab.id"
          :key="tab.id"
          type="button"
          role="tab"
          :aria-selected="state.platformTab === tab.id"
          aria-controls="platform-panel"
          :tabindex="state.platformTab === tab.id ? 0 : -1"
          :class="{ active: state.platformTab === tab.id }"
          @click="setPlatformTab(tab.id)"
          @keydown.right.prevent="movePlatformTab(1)"
          @keydown.left.prevent="movePlatformTab(-1)"
          @keydown.home.prevent="focusPlatformTab('functions')"
          @keydown.end.prevent="focusPlatformTab('registry')"
        >
          {{ tab.title }}
        </button>
      </div>
    </PageHeader>
    <div id="platform-panel" class="platform-body" role="tabpanel" :aria-labelledby="'platform-tab-' + state.platformTab">
      <FunctionCatalog v-if="state.platformTab === 'functions'" />
      <OrchestrationView v-else-if="state.platformTab === 'orchestrations'" :readonly="true" />
      <RegistryView v-else />
    </div>
  </section>
</template>
