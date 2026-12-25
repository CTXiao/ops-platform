<script setup lang="ts">
import { computed } from "vue";
import { hasProject, state } from "../lib/store";
import FunctionPanel from "./FunctionPanel.vue";
import UiEmpty from "../ui/UiEmpty.vue";

const categoryTitles: Record<string, string> = {
  initialization: "初始化",
  collection: "采集",
  baseline: "基线",
  operation: "操作",
  reference: "资料",
  other: "其他"
};

const available = computed(() =>
  state.functions.filter((item) => {
    const needsProject = (item.inputs ?? []).some((field) => field.required && field.name === "project_id");
    return !needsProject || hasProject.value;
  })
);
const groups = computed(() => {
  const map = new Map<string, typeof available.value>();
  for (const item of available.value) {
    const key = item.category || "other";
    const list = map.get(key) ?? [];
    list.push(item);
    map.set(key, list);
  }
  return Array.from(map.entries()).map(([category, items]) => ({ category, title: categoryTitles[category] || category, items }));
});
const selected = computed(() => available.value.find((item) => item.id === state.selectedFunctionId) ?? available.value[0] ?? null);
</script>

<template>
  <section class="function-catalog">
    <header class="list-head">
      <div>
        <p class="eyebrow">功能目录</p>
        <h2>{{ available.length }} 个可用功能</h2>
        <p class="ui-hint">功能独立、有输入输出；输入未就绪的功能不显示。</p>
      </div>
    </header>
    <UiEmpty v-if="available.length === 0" title="暂无可用功能" description="模块 manifest 声明的功能会在输入就绪后出现。" />
    <div v-else class="function-layout">
      <nav class="function-list">
        <section v-for="group in groups" :key="group.category" class="function-group">
          <p class="nav-label">{{ group.title }}</p>
          <button
            v-for="item in group.items"
            :key="item.id"
            class="function-item"
            :class="{ active: selected?.id === item.id }"
            @click="state.selectedFunctionId = item.id"
          >
            <strong>{{ item.title }}</strong>
            <small>{{ item.id }} · {{ item.module_id || "未归属" }}</small>
            <small>输入 {{ item.inputs?.length || 0 }} · 输出 {{ item.outputs?.length || 0 }}</small>
            <span class="tag">{{ item.side_effect }}</span>
          </button>
        </section>
      </nav>
      <FunctionPanel v-if="selected" :key="selected.id" :fn="selected" />
    </div>
  </section>
</template>
