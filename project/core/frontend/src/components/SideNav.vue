<script setup lang="ts">
import { computed } from "vue";
import { availableViews, openObjects, setView, state } from "../lib/store";
import type { ViewKey } from "../lib/store";

type ProjectViewKey = Exclude<ViewKey, "command">;
const meta: Record<ProjectViewKey, { title: string; icon: string }> = {
  flows: { title: "编排", icon: "⇄" },
  executions: { title: "执行", icon: "▶" },
  objects: { title: "对象", icon: "▤" },
  functions: { title: "功能", icon: "✦" },
  registry: { title: "注册表", icon: "≡" }
};
const groups: { label: string; views: ProjectViewKey[] }[] = [
  { label: "作业", views: ["flows", "executions"] },
  { label: "资产", views: ["objects"] },
  { label: "工具", views: ["functions"] },
  { label: "资料", views: ["registry"] }
];
const visibleGroups = computed(() =>
  groups
    .map((group) => ({ label: group.label, views: group.views.filter((view) => availableViews.value.includes(view)) }))
    .filter((group) => group.views.length > 0)
);

function navigate(view: ProjectViewKey): void {
  if (view === "objects") {
    openObjects("list");
    return;
  }
  setView(view);
}
</script>

<template>
  <aside class="sidenav" aria-label="项目工作区">
    <p class="nav-project">当前项目工作区</p>
    <section v-for="group in visibleGroups" :key="group.label" class="nav-group">
      <p class="nav-label">{{ group.label }}</p>
      <button
        v-for="view in group.views"
        :key="view"
        class="nav-item"
        :class="{ active: state.view === view }"
        @click="navigate(view)"
      >
        <span class="nav-icon">{{ meta[view].icon }}</span>
        <span>{{ meta[view].title }}</span>
      </button>
    </section>
  </aside>
</template>
