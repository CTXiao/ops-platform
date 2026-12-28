<script setup lang="ts">
import { computed, ref } from "vue";
import { facetedObjects, isMappableType, objectTypeInfo, openObjects, selectObject, state } from "../lib/store";
import type { Asset, ObjectTypeRef } from "../types";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";

const visibleLimit = ref(200);
const rows = computed(() => facetedObjects.value.slice(0, visibleLimit.value));

const facetOptions = computed(() => {
  const map = new Map<string, { id: string; title: string; order: number; count: number }>();
  for (const type of state.objectTypes as ObjectTypeRef[]) {
    if (!type.category || type.category === "configuration") continue;
    const count = state.objects.filter((item) => objectTypeInfo(item.object_type)?.category === type.category).length;
    if (count === 0) continue;
    const entry = map.get(type.category) ?? { id: type.category, title: type.category_title, order: type.category_order, count: 0 };
    entry.count = count;
    map.set(type.category, entry);
  }
  return Array.from(map.values()).sort((left, right) => left.order - right.order || left.title.localeCompare(right.title, "zh-CN"));
});

const workspaceTypes = computed(() =>
  (state.objectTypes as ObjectTypeRef[]).filter((type) => type.category !== "configuration" && state.objects.some((item) => item.object_type === type.name))
);

const groupedRows = computed(() => {
  const groups = new Map<string, Asset[]>();
  for (const item of rows.value) {
    const list = groups.get(item.object_type) ?? [];
    list.push(item);
    groups.set(item.object_type, list);
  }
  return Array.from(groups.entries())
    .map(([type, items]) => {
      const declaration = objectTypeInfo(type);
      return {
        type,
        title: declaration?.display_name ?? type,
        categoryTitle: declaration?.category_title ?? "",
        order: declaration?.category_order ?? 0,
        items
      };
    })
    .sort((left, right) => left.order - right.order || left.title.localeCompare(right.title, "zh-CN"));
});

const hasFilters = computed(() => Boolean(state.search.trim() || state.typeFilter || state.objectFacet));

function clearFilters(): void {
  state.search = "";
  state.typeFilter = "";
  state.objectFacet = "";
}

function focusMap(id: string): void {
  void selectObject(id);
  openObjects("map");
}

function chooseFacet(facet: string): void {
  state.objectFacet = facet;
}

function formatSeen(value?: string): string {
  if (!value || value.startsWith("0001-01-01")) return "-";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}
</script>

<template>
  <section class="list-panel object-list">
    <div class="object-facets" role="tablist" aria-label="对象分类">
      <button class="object-facet" :class="{ active: !state.objectFacet }" role="tab" :aria-selected="!state.objectFacet" @click="chooseFacet('')">
        全部 <span>{{ state.objects.length }}</span>
      </button>
      <button
        v-for="facet in facetOptions"
        :key="facet.id"
        class="object-facet"
        :class="{ active: state.objectFacet === facet.id }"
        role="tab"
        :aria-selected="state.objectFacet === facet.id"
        @click="chooseFacet(facet.id)"
      >
        {{ facet.title }} <span>{{ facet.count }}</span>
      </button>
    </div>
    <div class="object-toolbar">
      <p class="ui-hint">展示 {{ rows.length }} / {{ facetedObjects.length }} · 共 {{ state.objects.length }} 条</p>
      <div class="form-row">
        <input v-model="state.search" class="search object-search" placeholder="搜索对象 / 身份 / IP / 厂商" aria-label="搜索对象" />
        <select v-model="state.typeFilter" aria-label="对象类型">
          <option value="">全部类型</option>
          <option v-for="type in workspaceTypes" :key="type.name" :value="type.name">{{ type.display_name }}</option>
        </select>
        <select v-model.number="visibleLimit" aria-label="展示条数">
          <option :value="100">100 条</option>
          <option :value="200">200 条</option>
          <option :value="500">500 条</option>
        </select>
        <UiButton v-if="hasFilters" size="sm" @click="clearFilters">清除筛选</UiButton>
      </div>
    </div>
    <UiEmpty v-if="state.objects.length === 0" title="当前项目还没有对象实例" />
    <UiEmpty v-else-if="rows.length === 0" title="没有匹配对象">
      <template #action>
        <UiButton variant="primary" @click="clearFilters">清除全部筛选</UiButton>
      </template>
    </UiEmpty>
    <div v-else class="table-scroll">
      <table class="data-table object-table">
        <thead>
          <tr><th>名称</th><th>身份</th><th>IP</th><th>厂商</th><th>最近采集</th><th></th></tr>
        </thead>
        <tbody v-for="group in groupedRows" :key="group.type" class="object-group">
          <tr class="group-row">
            <td colspan="6"><strong>{{ group.title }}</strong><span class="tag">{{ group.categoryTitle }}</span><small>{{ group.items.length }} 个对象 · {{ group.type }}</small></td>
          </tr>
          <tr v-for="item in group.items" :key="item.id" :class="{ selected: state.selectedId === item.id }" @click="selectObject(item.id)">
            <td><strong>{{ item.name }}</strong></td>
            <td><code>{{ item.identity_key || "-" }}</code></td>
            <td>{{ item.ip || "-" }}</td>
            <td>{{ item.vendor || "-" }}</td>
            <td class="muted">{{ formatSeen(item.last_seen_at) }}</td>
            <td class="row-action"><button v-if="isMappableType(item.object_type)" class="link-button" @click.stop="focusMap(item.id)">地图聚焦</button></td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
