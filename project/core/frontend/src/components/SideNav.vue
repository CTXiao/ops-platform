<script setup lang="ts">
import { computed } from "vue";
import { openWorkspaceView, project, projectActions, state, switchProject } from "../lib/store";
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
const current = computed(() => project.value);

function onProject(event: Event): void {
  const id = (event.target as HTMLSelectElement).value;
  if (id) void switchProject(id);
}
function navigate(view: WorkspaceViewKey): void {
  void openWorkspaceView(view);
}
</script>

<template>
  <aside class="sidenav" aria-label="项目工作区二级导航">
    <div class="nav-project-block">
      <label for="project" class="nav-project">当前项目</label>
      <select id="project" class="nav-project-select" :value="current?.id || ''" :disabled="state.projects.length === 0" aria-label="当前项目" @change="onProject">
        <option v-if="state.projects.length === 0" value="">暂无项目</option>
        <option v-for="item in state.projects" :key="item.project.id" :value="item.project.id">{{ item.project.name }}</option>
      </select>
    </div>
    <section v-for="group in groups" :key="group.label" class="nav-group">
      <p class="nav-label">{{ group.label }}</p>
      <button v-for="view in group.views" :key="view" type="button" class="nav-item" :class="{ active: state.view === view }" :aria-current="state.view === view ? 'page' : undefined" :disabled="state.projects.length === 0" @click="navigate(view)">
        <span class="nav-icon">{{ meta[view].icon }}</span>
        <span>{{ meta[view].title }}</span>
        <small v-if="view === 'actions'" class="nav-badge">{{ projectActions.length }}</small>
      </button>
    </section>
  </aside>
</template>
