<script setup lang="ts">
import { computed } from "vue";
import { availableViews, setView, state } from "../lib/store";
import type { ViewKey } from "../lib/store";

const meta: Record<ViewKey, { title: string; icon: string }> = {
  home: { title: "总览", icon: "⌂" },
  functions: { title: "功能", icon: "✦" },
  map: { title: "对象地图", icon: "◎" },
  objects: { title: "对象", icon: "▤" },
  flows: { title: "编排", icon: "⇄" },
  executions: { title: "执行", icon: "▶" },
  registry: { title: "注册表", icon: "≡" }
};
const primary = computed(() => availableViews.value.filter((view) => view !== "registry"));
const reference = computed(() => availableViews.value.filter((view) => view === "registry"));
</script>

<template>
  <aside class="sidenav">
    <nav class="nav-group">
      <button
        v-for="view in primary"
        :key="view"
        class="nav-item"
        :class="{ active: state.view === view }"
        @click="setView(view)"
      >
        <span class="nav-icon">{{ meta[view].icon }}</span>
        <span>{{ meta[view].title }}</span>
      </button>
    </nav>
    <section v-if="reference.length" class="nav-group">
      <p class="nav-label">资料</p>
      <button
        v-for="view in reference"
        :key="view"
        class="nav-item"
        :class="{ active: state.view === view }"
        @click="setView(view)"
      >
        <span class="nav-icon">{{ meta[view].icon }}</span>
        <span>{{ meta[view].title }}</span>
      </button>
    </section>
  </aside>
</template>
