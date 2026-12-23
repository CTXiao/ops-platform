<script setup lang="ts">
import { perspectives, setPerspective, setView, state } from "../lib/store";
import type { ViewKey } from "../lib/store";

const views: { id: ViewKey; title: string; icon: string }[] = [
  { id: "home", title: "阶段首页", icon: "⌂" },
  { id: "map", title: "对象地图", icon: "◎" },
  { id: "objects", title: "对象", icon: "▤" },
  { id: "flows", title: "编排", icon: "⇄" },
  { id: "executions", title: "执行", icon: "▶" },
  { id: "registry", title: "注册表", icon: "≡" }
];
</script>

<template>
  <aside class="sidenav">
    <nav class="nav-group">
      <button
        v-for="view in views"
        :key="view.id"
        class="nav-item"
        :class="{ active: state.view === view.id }"
        @click="setView(view.id)"
      >
        <span class="nav-icon">{{ view.icon }}</span>
        <span>{{ view.title }}</span>
      </button>
    </nav>
    <section class="nav-group">
      <p class="nav-label">视角</p>
      <button
        v-for="item in perspectives"
        :key="item.id"
        class="nav-item"
        :class="{ active: state.perspective === item.id }"
        :title="item.hint"
        @click="setPerspective(item.id)"
      >
        <span class="nav-dot"></span>
        <span>{{ item.title }}</span>
      </button>
    </section>
    <section class="nav-group">
      <p class="nav-label">已启用模块</p>
      <div class="nav-muted" v-for="module in state.modules.slice(0, 8)" :key="module.id">
        <span>{{ module.title }}</span>
        <small>{{ module.type }}</small>
      </div>
      <p v-if="state.modules.length === 0" class="nav-muted">暂无模块</p>
    </section>
  </aside>
</template>
