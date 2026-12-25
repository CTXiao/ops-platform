<script setup lang="ts">
import { computed } from "vue";
import { objectTypeInfo, openObjects, project, selectObject, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";

const entries = computed(() => state.objects.filter((item) => item.object_type !== "project" && (item.ip || item.labels?.address || item.labels?.endpoint)));
function typeName(value: string): string { return objectTypeInfo(value)?.display_name ?? value; }
function endpoint(item: typeof state.objects[number]): string { return item.ip || item.labels?.address || item.labels?.endpoint || ""; }
function inspectObject(id: string, type: string): void { openObjects("list", { type }); void selectObject(id); }
</script>

<template>
  <section class="access-view">
    <header class="list-head">
      <div><p class="eyebrow">使用 · 访问</p><h2>{{ project?.name }} 的资源访问入口</h2><p class="ui-hint">仅使用当前项目已落地的资源对象与访问标识，不显示凭据引用、目标种子或基线配置。</p></div>
      <div class="catalog-count"><strong>{{ entries.length }}</strong><span>个可访问标识</span></div>
    </header>
    <UiEmpty v-if="entries.length === 0" title="暂无可访问的资源入口" description="资源对象落地并带有 IP、地址或端点后，会在这里出现；可到对象工作区查看完整属性。" />
    <div v-else class="access-grid">
      <article v-for="item in entries" :key="item.id" class="access-card">
        <header><div><strong>{{ item.name }}</strong><code>{{ item.id }}</code></div><span class="tag">{{ typeName(item.object_type) }}</span></header>
        <dl class="property-list"><div><dt>访问地址</dt><dd><code>{{ endpoint(item) }}</code></dd></div><div><dt>厂商</dt><dd>{{ item.vendor || "—" }}</dd></div><div><dt>OS</dt><dd>{{ item.os || "—" }}</dd></div><div><dt>最近观测</dt><dd>{{ item.last_seen_at && !item.last_seen_at.startsWith("0001") ? new Date(item.last_seen_at).toLocaleString() : "—" }}</dd></div></dl>
        <UiButton size="sm" @click="inspectObject(item.id, item.object_type)">在对象工作区查看</UiButton>
      </article>
    </div>
  </section>
</template>
