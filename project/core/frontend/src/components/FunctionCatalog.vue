<script setup lang="ts">
import { computed, ref } from "vue";
import { hasProject, objectTypeInfo, state } from "../lib/store";
import type { FunctionInfo } from "../types";
import FunctionPanel from "./FunctionPanel.vue";
import UiEmpty from "../ui/UiEmpty.vue";

const query = ref("");
const category = ref("");
const audience = ref("");
const subject = ref("");

const available = computed(() =>
  state.functions.filter((item) => {
    const needsProject = (item.inputs ?? []).some((field) => field.required && field.name === "project_id");
    return !needsProject || hasProject.value;
  })
);

const categoryOptions = computed(() => {
  const map = new Map<string, { id: string; title: string; order: number; count: number }>();
  for (const fn of available.value) {
    const entry = map.get(fn.category) ?? { id: fn.category, title: fn.category_title, order: fn.category_order, count: 0 };
    entry.count += 1;
    map.set(fn.category, entry);
  }
  return Array.from(map.values()).sort((left, right) => left.order - right.order || left.title.localeCompare(right.title, "zh-CN"));
});

const audienceOptions = computed(() => Array.from(new Set(available.value.map((item) => item.audience))).sort());

const subjectOptions = computed(() => {
  const present = new Set(available.value.flatMap((item) => item.subject_types ?? []));
  return Array.from(present)
    .map((name) => ({ name, title: objectTypeInfo(name)?.display_name ?? name, order: objectTypeInfo(name)?.category_order ?? 999 }))
    .sort((left, right) => left.order - right.order || left.title.localeCompare(right.title, "zh-CN"));
});

const filtered = computed(() => {
  const keyword = query.value.trim().toLowerCase();
  return available.value.filter((item) => {
    if (category.value && item.category !== category.value) return false;
    if (audience.value && item.audience !== audience.value) return false;
    if (subject.value && !(item.subject_types ?? []).includes(subject.value)) return false;
    if (!keyword) return true;
    return [item.id, item.title, item.description, item.module_id, item.category_title, item.audience, item.side_effect, item.mode, ...(item.subject_types ?? [])]
      .filter(Boolean)
      .some((value) => String(value).toLowerCase().includes(keyword));
  });
});

const groups = computed(() => {
  const map = new Map<string, { category: string; title: string; order: number; items: FunctionInfo[] }>();
  for (const item of filtered.value) {
    const entry = map.get(item.category) ?? { category: item.category, title: item.category_title, order: item.category_order, items: [] };
    entry.items.push(item);
    map.set(item.category, entry);
  }
  return Array.from(map.values()).sort((left, right) => left.order - right.order || left.title.localeCompare(right.title, "zh-CN"));
});

const ordered = computed(() => groups.value.flatMap((group) => group.items));
const selected = computed(() => ordered.value.find((item) => item.id === state.selectedFunctionId) ?? ordered.value[0] ?? null);

function subjectLabels(values?: string[]): string {
  if (!values?.length) return "通用 / 不限定对象";
  return values.map((name) => objectTypeInfo(name)?.display_name ?? name).join("、");
}
</script>

<template>
  <section class="function-catalog">
    <header class="list-head">
      <div>
        <p class="eyebrow">功能 · 工具原子</p>
        <h2>功能目录</h2>
        <p class="ui-hint">功能是独立可调用的底层能力；分类、顺序、适用对象与受众全部来自模块 manifest。</p>
      </div>
      <div class="catalog-count"><strong>{{ filtered.length }}</strong><span>/ {{ available.length }} 个可用功能</span></div>
    </header>
    <div class="catalog-toolbar">
      <div class="category-chips" role="tablist" aria-label="功能分类">
        <button class="category-chip" :class="{ active: !category }" role="tab" :aria-selected="!category" @click="category = ''">全部 <span>{{ available.length }}</span></button>
        <button
          v-for="item in categoryOptions"
          :key="item.id"
          class="category-chip"
          :class="{ active: category === item.id }"
          role="tab"
          :aria-selected="category === item.id"
          @click="category = item.id"
        >
          {{ item.title }} <span>{{ item.count }}</span>
        </button>
      </div>
      <div class="catalog-filters">
        <input v-model="query" class="catalog-search" placeholder="搜索 ID / 名称 / 描述" aria-label="搜索功能" />
        <select v-model="subject" aria-label="适用对象">
          <option value="">全部适用对象</option>
          <option v-for="item in subjectOptions" :key="item.name" :value="item.name">{{ item.title }}</option>
        </select>
        <select v-model="audience" aria-label="受众">
          <option value="">全部受众</option>
          <option v-for="item in audienceOptions" :key="item" :value="item">{{ item }}</option>
        </select>
      </div>
    </div>
    <UiEmpty v-if="available.length === 0" title="暂无可用功能" description="模块 manifest 声明的功能会在输入就绪后出现。" />
    <UiEmpty v-else-if="filtered.length === 0" title="没有匹配的功能" description="调整搜索、分类、适用对象或受众筛选后再试。" />
    <div v-else class="function-layout">
      <nav class="catalog-list" aria-label="功能列表">
        <section v-for="group in groups" :key="group.category" class="catalog-group">
          <p class="catalog-group-title">{{ group.title }} <span>{{ group.items.length }}</span></p>
          <button
            v-for="item in group.items"
            :key="item.id"
            class="catalog-row"
            :class="{ active: selected?.id === item.id }"
            @click="state.selectedFunctionId = item.id"
          >
            <span class="catalog-row-head"><strong>{{ item.title }}</strong><span class="tag">{{ item.category_title }}</span></span>
            <small class="catalog-row-id">{{ item.id }} · {{ item.module_id }}</small>
            <span class="catalog-row-meta">
              <span class="meta-chip">{{ item.audience }}</span>
              <span class="meta-chip">{{ item.side_effect }}</span>
              <span class="meta-chip">{{ item.mode }}</span>
            </span>
            <small>适用：{{ subjectLabels(item.subject_types) }}</small>
          </button>
        </section>
      </nav>
      <FunctionPanel v-if="selected" :key="selected.id" :fn="selected" />
    </div>
  </section>
</template>
