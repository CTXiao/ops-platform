<script setup lang="ts">
import { computed, ref } from "vue";
import { availablePerspectives, perspectiveObjects, selectObject, setView, state } from "../lib/store";
import PerspectiveTabs from "./PerspectiveTabs.vue";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";

const visibleLimit = ref(200);
const rows = computed(() => perspectiveObjects.value.slice(0, visibleLimit.value));
const currentPerspective = computed(
  () => availablePerspectives.value.find((item) => item.id === state.perspective) ?? availablePerspectives.value[0]
);

function open(id: string): void {
  void selectObject(id);
  setView("map");
}
</script>

<template>
  <section class="list-panel">
    <header class="list-head">
      <div>
        <p class="eyebrow">对象 · {{ currentPerspective?.title || "视角" }}</p>
        <h2>{{ currentPerspective?.hint || "对象" }}</h2>
        <p class="ui-hint">当前展示 {{ rows.length }} / {{ perspectiveObjects.length }} 条；按类型、名称、身份、IP 或厂商检索。</p>
      </div>
      <div class="form-row">
        <select v-model="state.typeFilter" aria-label="对象类型">
          <option value="">全部类型</option>
          <option v-for="type in state.objectTypes" :key="type.name" :value="type.name">{{ type.display_name }}</option>
        </select>
        <select v-model.number="visibleLimit" aria-label="展示条数">
          <option :value="100">100 条</option>
          <option :value="200">200 条</option>
          <option :value="500">500 条</option>
        </select>
        <UiButton size="sm" @click="setView('map')">地图</UiButton>
      </div>
    </header>
    <PerspectiveTabs />
    <UiEmpty v-if="rows.length === 0" title="没有匹配对象" description="调整搜索或类型过滤，或先完成采集/导入。" />
    <table v-else class="data-table">
      <thead><tr><th>名称</th><th>类型</th><th>身份</th><th>IP</th><th>厂商</th><th>最近采集</th></tr></thead>
      <tbody>
        <tr v-for="item in rows" :key="item.id" @click="open(item.id)">
          <td>{{ item.name }}</td>
          <td>{{ item.object_type }}</td>
          <td><code>{{ item.identity_key || "-" }}</code></td>
          <td>{{ item.ip || "-" }}</td>
          <td>{{ item.vendor || "-" }}</td>
          <td class="muted">{{ item.last_seen_at || "-" }}</td>
        </tr>
      </tbody>
    </table>
  </section>
</template>
