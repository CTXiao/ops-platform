<script setup lang="ts">
import { computed } from "vue";
import { selectObject, state } from "../lib/store";
import type { Association } from "../types";
import UiEmpty from "../ui/UiEmpty.vue";

const width = 760;
const height = 500;
const centerX = width / 2;
const centerY = height / 2;
const radius = 170;

interface Neighbor {
  id: string;
  name: string;
  type: string;
  kind: string;
  x: number;
  y: number;
}

const detail = computed(() => state.detail);

const neighbors = computed<Neighbor[]>(() => {
  const current = detail.value;
  if (!current) {
    return [];
  }
  const byId = new Map(state.objects.map((item) => [item.id, item]));
  const seen = new Set<string>();
  const items: Neighbor[] = [];
  for (const relation of current.associations) {
    const otherId = relation.source_id === current.asset.id ? relation.target_id : relation.source_id;
    if (!otherId || seen.has(otherId)) {
      continue;
    }
    seen.add(otherId);
    const other = byId.get(otherId);
    items.push({
      id: otherId,
      name: other?.name ?? otherId,
      type: other?.object_type ?? "unknown",
      kind: relation.kind,
      x: 0,
      y: 0
    });
  }
  const total = Math.max(items.length, 1);
  return items.map((item, index) => {
    const angle = -Math.PI / 2 + (index / total) * Math.PI * 2;
    return {
      ...item,
      x: centerX + Math.cos(angle) * radius,
      y: centerY + Math.sin(angle) * radius
    };
  });
});

const relationLabel = computed(() => {
  const kinds = new Set((detail.value?.associations ?? []).map((item: Association) => item.kind));
  return Array.from(kinds).join(" · ") || "暂无关系";
});
</script>

<template>
  <section class="map-panel">
    <header class="map-head">
      <div>
        <p class="eyebrow">对象地图 · 聚焦 1 跳</p>
        <h2>{{ detail?.asset.name || "选择一个对象" }}</h2>
        <p class="ui-hint">{{ relationLabel }} · {{ neighbors.length }} 个邻居</p>
      </div>
      <div class="map-legend">
        <span><i class="dot primary"></i>当前</span>
        <span><i class="dot peer"></i>邻居</span>
      </div>
    </header>
    <UiEmpty
      v-if="!detail"
      title="尚未选择对象"
      description="从对象列表或搜索结果中选择一个对象，地图只展示它的直接关系。"
    />
    <svg v-else class="object-map" :viewBox="'0 0 ' + width + ' ' + height" role="img" aria-label="对象关系图">
      <line
        v-for="item in neighbors"
        :key="'line-' + item.id"
        :x1="centerX"
        :y1="centerY"
        :x2="item.x"
        :y2="item.y"
        class="map-edge"
      />
      <g class="map-node primary" :transform="'translate(' + centerX + ',' + centerY + ')'">
        <circle r="54" />
        <text text-anchor="middle" y="-4">{{ detail.asset.name }}</text>
        <text text-anchor="middle" y="18" class="map-sub">{{ detail.asset.object_type }}</text>
      </g>
      <g
        v-for="item in neighbors"
        :key="item.id"
        class="map-node peer"
        :transform="'translate(' + item.x + ',' + item.y + ')'"
        role="button"
        tabindex="0"
        @click="selectObject(item.id)"
        @keydown.enter="selectObject(item.id)"
      >
        <circle r="44" />
        <text text-anchor="middle" y="-4">{{ item.name }}</text>
        <text text-anchor="middle" y="16" class="map-sub">{{ item.kind }}</text>
      </g>
    </svg>
    <p class="ui-hint">默认只画当前对象与一跳邻居；完整关系在右侧检查器按语义汇总。</p>
  </section>
</template>
