<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { objectTypeInfo, openFunction, state } from "../lib/store";
import type { OrchestrationInfo } from "../types";
import OrchestrationCanvas from "./OrchestrationCanvas.vue";
import WorkflowRunPanel from "./WorkflowRunPanel.vue";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";

const props = withDefaults(defineProps<{ readonly?: boolean }>(), { readonly: true });
const query = ref("");
const category = ref("");
const selectedStepId = ref("");
const runOpen = ref(false);

const categoryOptions = computed(() => {
  const map = new Map<string, { id: string; title: string; order: number; count: number }>();
  for (const item of state.orchestrations) {
    const entry = map.get(item.category) ?? { id: item.category, title: item.category_title, order: item.category_order, count: 0 };
    entry.count += 1;
    map.set(item.category, entry);
  }
  return Array.from(map.values()).sort((left, right) => left.order - right.order || left.title.localeCompare(right.title, "zh-CN"));
});

function functionTitle(id?: string): string {
  if (!id) return "";
  return state.functions.find((item) => item.id === id)?.title ?? "";
}

const filtered = computed(() => {
  const keyword = query.value.trim().toLowerCase();
  return state.orchestrations.filter((item) => {
    if (category.value && item.category !== category.value) return false;
    if (!keyword) return true;
    return [item.id, item.title, item.description, item.category_title, item.module, ...(item.subject_types ?? []), ...item.steps.flatMap((step) => [step.function || step.capability || "", functionTitle(step.function)])]
      .filter(Boolean)
      .some((value) => String(value).toLowerCase().includes(keyword));
  }).sort((left, right) => left.category_order - right.category_order || left.title.localeCompare(right.title, "zh-CN") || left.id.localeCompare(right.id));
});

const selected = computed<OrchestrationInfo | null>(
  () => filtered.value.find((item) => item.id === state.selectedOrchestrationId) ?? filtered.value[0] ?? null
);
const selectedStep = computed(() => selected.value?.steps.find((step) => step.id === selectedStepId.value) ?? selected.value?.steps[0] ?? null);
const selectedFunction = computed(() =>
  selectedStep.value?.function ? state.functions.find((item) => item.id === selectedStep.value?.function) ?? null : null
);
const selectedMappings = computed(() => Object.entries(selectedStep.value?.inputs ?? {}));
const involvedFunctions = computed(() => {
  const ids = new Set((selected.value?.steps ?? []).map((step) => step.function).filter((id): id is string => Boolean(id)));
  return state.functions.filter((item) => ids.has(item.id));
});

watch(
  () => selected.value?.id,
  () => {
    selectedStepId.value = selected.value?.steps[0]?.id ?? "";
    runOpen.value = false;
  },
  { immediate: true }
);

function choose(id: string): void {
  state.selectedOrchestrationId = id;
  const orchestration = state.orchestrations.find((item) => item.id === id);
  selectedStepId.value = orchestration?.steps[0]?.id ?? "";
  runOpen.value = false;
}

function chooseStep(id: string): void {
  selectedStepId.value = id;
  runOpen.value = false;
}

function inputSummary(orchestration: OrchestrationInfo): string {
  if (orchestration.inputs.length === 0) return "无流程输入";
  return orchestration.inputs.map((item) => item.name + (item.required ? "*" : "")).join(", ");
}

function requiredToFill(orchestration: OrchestrationInfo): number {
  return orchestration.inputs.filter((item) => item.required && item.name !== "project_id").length;
}

function subjectLabels(values?: string[]): string {
  if (!values?.length) return "—";
  return values.map((name) => objectTypeInfo(name)?.display_name ?? name).join("、");
}
</script>

<template>
  <section class="orchestration-view">
    <header class="list-head">
      <div>
        <p class="eyebrow">平台能力 · 编排定义</p>
        <h2>编排契约画布</h2>
        <p class="ui-hint">定义只读展示。使用场景来自 workflow 的 action_scope：接维/更新动作投影到指挥台，项目内作业投影到适用项目。</p>
        <p class="canvas-legend"><b>节点</b> = 功能 · <b>箭头</b> = 数据依赖 · <b>分组标签</b> = 步骤展示，不是可点击阶段按钮</p>
      </div>
      <div class="catalog-count"><strong>{{ filtered.length }}</strong><span>/ {{ state.orchestrations.length }} 条编排</span></div>
    </header>
    <div class="catalog-toolbar">
      <div class="category-chips" role="tablist" aria-label="编排分类">
        <button class="category-chip" :class="{ active: !category }" role="tab" :aria-selected="!category" @click="category = ''">全部 <span>{{ state.orchestrations.length }}</span></button>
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
      <input v-model="query" class="catalog-search" placeholder="搜索 ID / 名称 / 功能" aria-label="搜索编排" />
    </div>
    <UiEmpty v-if="state.orchestrations.length === 0" title="暂无编排" description="orchestrations 下的 workflow 声明后会在这里出现。" />
    <UiEmpty v-else-if="filtered.length === 0" title="没有匹配的编排" description="调整分类或搜索关键字后再试。" />
    <div v-else-if="selected" class="orchestration-workspace">
      <nav class="catalog-list orchestration-list" aria-label="编排列表">
        <button v-for="item in filtered" :key="item.id" class="catalog-row" :class="{ active: selected.id === item.id }" @click="choose(item.id)">
          <span class="catalog-row-head"><strong>{{ item.title }}</strong><span class="tag">{{ item.category_title }}</span></span>
          <small class="catalog-row-id">{{ item.id }} · {{ item.module }}</small>
          <span class="catalog-row-meta">
            <span class="meta-chip">{{ item.steps.length }} 步</span>
            <span class="meta-chip">必填 {{ requiredToFill(item) }} 项</span>
            <span class="meta-chip">{{ item.inputs.length }} 项输入</span>
          </span>
          <small>适用：{{ subjectLabels(item.subject_types) }}</small>
        </button>
      </nav>
      <div class="orchestration-main">
        <div class="orchestration-head">
          <div>
            <p class="eyebrow">{{ selected.category_title }}</p>
            <h2>{{ selected.title }}</h2>
            <p class="ui-hint">{{ selected.id }} · {{ selected.module }}<template v-if="selected.description"> · {{ selected.description }}</template></p>
          </div>
          <span v-if="props.readonly" class="state-pill" data-status="sealed">定义只读 · 不在平台执行</span>
          <UiButton v-else variant="primary" @click="runOpen = true">运行整条编排</UiButton>
        </div>
        <div class="orchestration-facts">
          <span class="meta-chip">适用：{{ subjectLabels(selected.subject_types) }}</span>
          <span class="meta-chip">场景：{{ selected.action_scope === 'project' ? '项目内作业' : '接维 / 更新' }} · {{ selected.action_scope }}</span>
          <span class="meta-chip">输入 {{ selected.inputs.length }} 项</span>
          <span class="meta-chip">必填 {{ requiredToFill(selected) }} 项</span>
          <span class="meta-chip">{{ selected.steps.length }} 步</span>
        </div>
        <div v-if="involvedFunctions.length" class="orchestration-functions">
          <span class="meta-label">涉及功能</span>
          <button v-for="fn in involvedFunctions" :key="fn.id" class="ref-chip" @click="openFunction(fn.id)">{{ fn.title }} · {{ fn.id }}</button>
        </div>
        <OrchestrationCanvas :orchestration="selected" :selected-step-id="selectedStep?.id || ''" @select="chooseStep" />
        <p class="canvas-hint">{{ props.readonly ? "点击节点只读查看定义；实际使用按声明的 action_scope 归位到指挥台或项目工作区。" : "点击节点在右侧查看定义；运行整条编排会归属当前项目。" }}</p>
      </div>
      <aside class="orchestration-side">
        <WorkflowRunPanel v-if="!props.readonly && runOpen" :key="selected.id" :orchestration="selected" @close="runOpen = false" />
        <section v-else-if="selectedStep" class="node-detail">
          <p class="eyebrow">选中节点</p>
          <h3>{{ selectedStep.title }}</h3>
          <div class="node-badges">
            <span v-if="selectedStep.group" class="tag">{{ selectedStep.group }}</span>
            <span v-if="selectedStep.mode" class="tag">{{ selectedStep.mode }}</span>
            <span v-if="selectedStep.destructive" class="tag danger">破坏性 · 需确认</span>
            <span v-else-if="selectedStep.confirm" class="tag warn">需人工确认</span>
          </div>
          <dl class="property-list">
            <div><dt>节点 ID</dt><dd><code>{{ selectedStep.id }}</code></dd></div>
            <div><dt>绑定</dt><dd><code>{{ selectedStep.function || selectedStep.capability || "未绑定" }}</code></dd></div>
            <div v-if="selectedStep.outputs?.length"><dt>输出</dt><dd>{{ selectedStep.outputs.join(", ") }}</dd></div>
          </dl>
          <template v-if="selectedFunction">
            <div class="node-function">
              <strong>{{ selectedFunction.title }}</strong>
              <p class="ui-hint">{{ selectedFunction.description || "未提供描述" }}</p>
              <div class="node-badges">
                <span class="tag">{{ selectedFunction.category_title }}</span>
                <span class="meta-chip">{{ selectedFunction.audience }}</span>
                <span class="meta-chip">{{ selectedFunction.side_effect }}</span>
                <span class="meta-chip">{{ selectedFunction.mode }}</span>
              </div>
            </div>
            <UiButton size="sm" @click="openFunction(selectedFunction.id)">在功能目录打开</UiButton>
          </template>
          <UiEmpty v-else title="legacy capability 节点" :description="'绑定 ' + (selectedStep.capability || '未绑定') + '；仅展示定义。'" />
          <div v-if="selectedMappings.length" class="node-mappings">
            <p class="meta-label">输入映射</p>
            <code v-for="[key, source] in selectedMappings" :key="key">{{ key }} ← {{ source }}</code>
          </div>
        </section>
      </aside>
    </div>
  </section>
</template>
