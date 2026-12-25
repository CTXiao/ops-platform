<script setup lang="ts">
import { computed } from "vue";
import { isMappableType, openObjects, relationGroups, selectedObject, state } from "../lib/store";
import ModuleFragment from "./ModuleFragment.vue";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";
import UiPanel from "../ui/UiPanel.vue";
import UiStatus from "../ui/UiStatus.vue";

const object = computed(() => selectedObject.value);
const mappable = computed(() => Boolean(object.value && isMappableType(object.value.object_type)));
const timeline = computed(() => state.timeline.slice(0, 8));
const associations = computed(() => state.detail?.associations ?? []);
const objectState = computed(() => {
  if (!object.value) {
    return "declared";
  }
  const labeled = object.value.labels?.state;
  if (labeled) {
    return labeled;
  }
  return object.value.last_seen_at ? "discovered" : "declared";
});
const fragments = computed(() =>
  state.fragments.filter((fragment) => fragment.object_type === object.value?.object_type)
);

function formatTime(value?: string | null): string {
  if (!value || value.startsWith("0001-01-01")) {
    return "-";
  }
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}
</script>

<template>
  <aside class="inspector">
    <UiEmpty v-if="!object" title="检查器" description="选择对象后查看属性、关系与时间线。" />
    <template v-else>
      <header class="inspector-head">
        <div>
          <p class="eyebrow">{{ object.object_type }}</p>
          <h2>{{ object.name }}</h2>
          <p class="ui-hint">{{ object.identity_key || "无身份键" }}</p>
          <UiStatus :status="objectState" />
        </div>
        <UiButton v-if="mappable" size="sm" @click="openObjects('map')">地图聚焦</UiButton>
      </header>
      <dl class="property-list">
        <div><dt>ID</dt><dd><code>{{ object.id }}</code></dd></div>
        <div><dt>IP</dt><dd>{{ object.ip || "-" }}</dd></div>
        <div><dt>厂商</dt><dd>{{ object.vendor || "-" }}</dd></div>
        <div><dt>OS</dt><dd>{{ object.os || "-" }}</dd></div>
        <div><dt>版本</dt><dd>{{ object.version || "-" }}</dd></div>
        <div><dt>最近采集</dt><dd>{{ formatTime(object.last_seen_at) }}</dd></div>
      </dl>
      <UiPanel title="关系摘要" :hint="associations.length + ' 条直接关系'">
        <ul v-if="relationGroups.length" class="compact-list">
          <li v-for="group in relationGroups" :key="group.kind">
            <code>{{ group.kind }}</code>
            <span>{{ group.count }}</span>
          </li>
        </ul>
        <p v-else class="ui-hint">暂无关系。</p>
      </UiPanel>
      <UiPanel title="时间线" hint="最近 8 条">
        <ul v-if="timeline.length" class="timeline-list">
          <li v-for="entry in timeline" :key="entry.id">
            <span class="tag">{{ entry.kind }}</span>
            <span>{{ entry.message || "-" }}</span>
            <small>{{ formatTime(entry.time) }}</small>
          </li>
        </ul>
        <p v-else class="ui-hint">暂无事件。</p>
      </UiPanel>
      <ModuleFragment v-for="fragment in fragments" :key="fragment.module" :fragment="fragment" :asset="object" />
    </template>
  </aside>
</template>
