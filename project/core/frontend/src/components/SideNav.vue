<script setup lang="ts">
import { project, projectActions, openObjects, setView, state } from "../lib/store";
import type { ViewKey } from "../lib/store";

type WorkspaceViewKey = Exclude<ViewKey, "command" | "platform">;
const meta: Record<WorkspaceViewKey, { title: string; icon: string }> = {
  objects: { title: "对象", icon: "▤" },
  patrol: { title: "巡检", icon: "◎" },
  access: { title: "访问", icon: "↗" },
  actions: { title: "作业", icon: "⚙" },
  executions: { title: "执行记录", icon: "▶" }
};
const groups: { label: string; views: WorkspaceViewKey[] }[] = [
  { label: "数据", views: ["objects"] },
  { label: "使用", views: ["patrol", "access"] },
  { label: "项目内作业", views: ["actions", "executions"] }
];

function navigate(view: WorkspaceViewKey): void {
  if (view === "objects") { openObjects("list"); return; }
  setView(view);
}
</script>

<template>
  <aside class="sidenav" aria-label="项目工作区">
    <div class="nav-project-block">
      <p class="nav-project">当前项目工作区</p>
      <strong>{{ project?.name || "未选择项目" }}</strong>
    </div>
    <section v-for="group in groups" :key="group.label" class="nav-group">
      <p class="nav-label">{{ group.label }}</p>
      <button v-for="view in group.views" :key="view" class="nav-item" :class="{ active: state.view === view }" @click="navigate(view)">
        <span class="nav-icon">{{ meta[view].icon }}</span>
        <span>{{ meta[view].title }}</span>
        <small v-if="view === 'actions'" class="nav-badge">{{ projectActions.length }}</small>
      </button>
    </section>
  </aside>
</template>
