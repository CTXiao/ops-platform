<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { isMappableType, objectTypeInfo, openObjects, perspectiveObjects, selectObject, state } from "../lib/store";
import { fetchObject } from "../lib/api";
import type { Association, ObjectDetail } from "../types";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";
import UiPanel from "../ui/UiPanel.vue";
import PerspectiveTabs from "./PerspectiveTabs.vue";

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

const depth = ref(1);
const extras = ref<Record<string, ObjectDetail>>({});
const loadingDepth = ref(false);

const current = computed<ObjectDetail | null>(() => {
  const detail = state.detail;
  return detail && detail.asset.id === state.selectedId ? detail : null;
});
const eligible = computed(() => Boolean(current.value && isMappableType(current.value.asset.object_type)));
const categoryTitle = computed(() => {
  if (!current.value) return "";
  return objectTypeInfo(current.value.asset.object_type)?.category_title ?? current.value.asset.object_type;
});
const typeTitle = computed(() => {
  if (!current.value) return "";
  return objectTypeInfo(current.value.asset.object_type)?.display_name ?? current.value.asset.object_type;
});

const firstHop = computed<Neighbor[]>(() => {
  const detail = current.value;
  if (!detail || !eligible.value) {
    return [];
  }
  const byId = new Map(state.objects.map((item) => [item.id, item]));
  const seen = new Set<string>();
  const items: Neighbor[] = [];
  for (const relation of detail.associations) {
    const otherId = relation.source_id === detail.asset.id ? relation.target_id : relation.source_id;
    if (!otherId || seen.has(otherId)) {
      continue;
    }
    const other = byId.get(otherId);
    if (!other || !isMappableType(other.object_type)) {
      continue;
    }
    seen.add(otherId);
    items.push({ id: otherId, name: other.name, type: other.object_type, kind: relation.kind, x: 0, y: 0 });
  }
  const total = Math.max(items.length, 1);
  return items.map((item, index) => {
    const angle = -Math.PI / 2 + (index / total) * Math.PI * 2;
    return { ...item, x: centerX + Math.cos(angle) * radius, y: centerY + Math.sin(angle) * radius };
  });
});

const secondHop = computed<{ id: string; name: string; kind: string; type: string }[]>(() => {
  if (depth.value < 2 || !current.value || !eligible.value) {
    return [];
  }
  const center = current.value.asset.id;
  const firstIds = new Set(firstHop.value.map((item) => item.id));
  const byId = new Map(state.objects.map((item) => [item.id, item]));
  const seen = new Set<string>();
  const items: { id: string; name: string; kind: string; type: string }[] = [];
  for (const neighbor of firstHop.value) {
    const extra = extras.value[neighbor.id];
    if (!extra) continue;
    for (const relation of extra.associations) {
      const otherId = relation.source_id === extra.asset.id ? relation.target_id : relation.source_id;
      if (!otherId || otherId === center || firstIds.has(otherId) || seen.has(otherId)) {
        continue;
      }
      const other = byId.get(otherId);
      if (!other || !isMappableType(other.object_type)) {
        continue;
      }
      seen.add(otherId);
      items.push({ id: otherId, name: other.name, kind: relation.kind, type: other.object_type });
    }
  }
  return items;
});

async function setDepth(value: number): Promise<void> {
  depth.value = value;
  if (value === 1) {
    extras.value = {};
    return;
  }
  loadingDepth.value = true;
  try {
    const ids = firstHop.value.map((item) => item.id);
    const results = await Promise.all(ids.map((id) => fetchObject(state.selectedProjectId, id).catch(() => null)));
    const map: Record<string, ObjectDetail> = {};
    results.forEach((item, index) => {
      if (item) map[ids[index]] = item;
    });
    extras.value = map;
  } finally {
    loadingDepth.value = false;
  }
}

watch(
  () => state.selectedId,
  () => {
    depth.value = 1;
    extras.value = {};
  }
);

const relationLabel = computed(() => {
  const kinds = new Set((current.value?.associations ?? []).map((item: Association) => item.kind));
  return Array.from(kinds).join(" · ") || "暂无关系";
});
const emptyDescription = computed(() => {
  if (!current.value) return "";
  if (current.value.associations.length > 0) {
    return "「" + current.value.asset.name + "」的关联都在配置证据对象上，地图只展示资源与组织位置对象；完整关系可在右侧检查器查看。";
  }
  return "「" + current.value.asset.name + "」暂无关联记录。完成采集或建立关系后，这里会显示一跳邻居；可返回清单继续查看对象属性、时间线与配置证据。";
});

function pickObject(event: Event): void {
  const id = (event.target as HTMLSelectElement).value;
  if (id) void selectObject(id);
}

function shortName(value: string, max: number): string {
  return value.length > max ? value.slice(0, max - 1) + "…" : value;
}

function typeLabel(type: string): string {
  return objectTypeInfo(type)?.display_name ?? type;
}
</script>

<template>
  <section class="map-panel">
    <UiEmpty v-if="!current" title="尚未选择对象" description="从对象清单或下方聚焦对象中选择一个对象，地图只展示它的真实关系。">
      <template #action><UiButton variant="primary" @click="openObjects('list')">打开对象清单</UiButton></template>
    </UiEmpty>
    <UiEmpty v-else-if="!eligible" :title="categoryTitle + '对象不进入关系地图'" :description="'「' + current.asset.name + '」属于 ' + categoryTitle + '，保留在对象清单中作为配置证据；地图只展示资源与组织位置对象。'">
      <template #action><UiButton variant="primary" @click="openObjects('list')">返回对象清单</UiButton></template>
    </UiEmpty>
    <template v-else>
      <PerspectiveTabs />
      <div class="map-summary">
        <div class="map-current">
          <strong>{{ current.asset.name }}</strong>
          <span class="tag">{{ typeTitle }}</span>
          <small>{{ relationLabel }} · {{ firstHop.length }} 个一跳邻居</small>
        </div>
        <div class="map-controls">
          <label class="map-picker">
            <span>聚焦对象</span>
            <select :value="state.selectedId" aria-label="选择地图聚焦对象" @change="pickObject">
              <option value="" disabled>选择对象</option>
              <option v-for="item in perspectiveObjects" :key="item.id" :value="item.id">{{ item.name }} · {{ typeLabel(item.object_type) }}</option>
            </select>
          </label>
          <div class="map-legend">
            <span><i class="dot primary"></i>当前</span>
            <span><i class="dot peer"></i>邻居</span>
            <UiButton size="sm" :disabled="depth === 1" @click="setDepth(1)">1 跳</UiButton>
            <UiButton size="sm" :disabled="depth === 2" @click="setDepth(2)">2 跳</UiButton>
          </div>
        </div>
      </div>
      <UiEmpty v-if="firstHop.length === 0" title="当前对象还没有可展示的地图关系" :description="emptyDescription">
        <template #action><UiButton variant="primary" @click="openObjects('list')">返回对象清单</UiButton></template>
      </UiEmpty>
      <template v-else>
        <svg class="object-map" :viewBox="'0 0 ' + width + ' ' + height" role="img" aria-label="对象关系图">
          <line v-for="item in firstHop" :key="'line-' + item.id" :x1="centerX" :y1="centerY" :x2="item.x" :y2="item.y" class="map-edge" />
          <g class="map-node primary" :transform="'translate(' + centerX + ',' + centerY + ')'">
            <title>{{ current.asset.name }} · {{ typeTitle }}</title>
            <circle r="54" />
            <text text-anchor="middle" y="-4">{{ shortName(current.asset.name, 12) }}</text>
            <text text-anchor="middle" y="18" class="map-sub">{{ current.asset.object_type }}</text>
          </g>
          <g
            v-for="item in firstHop"
            :key="item.id"
            class="map-node peer"
            :transform="'translate(' + item.x + ',' + item.y + ')'"
            role="button"
            tabindex="0"
            @click="selectObject(item.id)"
            @keydown.enter="selectObject(item.id)"
          >
            <title>{{ item.name }} · {{ typeLabel(item.type) }} · {{ item.kind }}</title>
            <circle r="44" />
            <text text-anchor="middle" y="-4">{{ shortName(item.name, 9) }}</text>
            <text text-anchor="middle" y="16" class="map-sub">{{ item.kind }}</text>
          </g>
        </svg>
        <p class="ui-hint">默认只画当前对象与一跳邻居；配置证据对象不会出现在地图中，完整关系在右侧检查器按语义汇总。</p>
      </template>
      <UiPanel v-if="depth === 2" title="二跳关系" :hint="loadingDepth ? '加载中…' : secondHop.length + ' 个二跳对象'">
        <ul v-if="secondHop.length" class="compact-list">
          <li v-for="item in secondHop" :key="item.id" @click="selectObject(item.id)">
            <span>{{ item.name }}</span>
            <code>{{ item.kind }}</code>
            <span class="tag">{{ typeLabel(item.type) }}</span>
          </li>
        </ul>
        <p v-else class="ui-hint">没有更多可展开的二跳关系。</p>
      </UiPanel>
    </template>
  </section>
</template>
