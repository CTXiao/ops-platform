<script setup lang="ts">
import { computed } from "vue";
import {
  objectTypeInfo,
  openFunction,
  openObjects,
  openOrchestration,
  project,
  runningExecutions,
  selectExecution,
  setView,
  state
} from "../lib/store";
import type { OrchestrationInfo } from "../types";
import UiButton from "../ui/UiButton.vue";
import UiStatus from "../ui/UiStatus.vue";

const abnormalStatuses = ["failed", "partial", "timeout", "waiting_confirmation"];

const credentials = computed(() => state.objects.filter((item) => item.object_type === "credential"));
const targets = computed(() => state.objects.filter((item) => item.object_type === "target"));
const baselines = computed(() => state.objects.filter((item) => item.object_type === "baseline"));
const resourceObjects = computed(() => state.objects.filter((item) => objectTypeInfo(item.object_type)?.category === "resource"));
const abnormalCount = computed(() => state.executions.filter((item) => abnormalStatuses.includes(item.status)).length);
const recentExecutions = computed(() => state.executions.slice(0, 5));

const initOrchestration = computed(() => state.orchestrations.find((item) => item.category === "initialization") ?? null);
const landingOrchestrations = computed(() => state.orchestrations.filter((item) => item.category === "landing"));
const baselineEvaluate = computed(() =>
  state.functions.find((item) => item.id === "system.baseline.evaluate") ?? state.functions.find((item) => item.category === "baseline") ?? null
);
const initializationFunction = computed(() => state.functions.find((item) => item.category === "initialization") ?? null);
const collectionFunction = computed(() => state.functions.find((item) => item.category === "collection") ?? null);

const stageKey = computed(() => {
  // Readiness depends on the system module's declared object IDs and the
  // workflow category IDs documented in the frontend design rule. Keep this
  // mapping in sync with declarations; do not replace it with UI labels.
  if (credentials.value.length === 0 || targets.value.length === 0) return "initialization";
  if (resourceObjects.value.length === 0) return "landing";
  if (baselines.value.length === 0) return "baseline";
  return "running";
});

const statusLabel = computed(() => {
  switch (stageKey.value) {
    case "initialization":
      return "待初始化";
    case "landing":
      return "待数据落地";
    case "baseline":
      return "待基线确认";
    default:
      return "已有基线";
  }
});

const readiness = computed(() => [
  { key: "project", label: "项目", value: project.value?.name ?? "—", ok: Boolean(project.value), hint: "当前接维范围" },
  { key: "credential", label: "凭据引用", value: credentials.value.length ? credentials.value.length + " 条" : "未登记", ok: credentials.value.length > 0, hint: "只登记引用，不保存明文" },
  { key: "target", label: "目标种子", value: targets.value.length ? targets.value.length + " 个" : "未登记", ok: targets.value.length > 0, hint: "数据落地的目标入口" },
  { key: "resource", label: "资源对象", value: resourceObjects.value.length + " 个", ok: resourceObjects.value.length > 0, hint: "服务器、OS、MySQL、K8s 等资源类对象" },
  { key: "baseline", label: "已确认基线", value: baselines.value.length + " 条", ok: baselines.value.length > 0, hint: "多特征佐证后确认的服务基线" }
]);

const nextAction = computed(() => {
  if (stageKey.value === "initialization") {
    const missing: string[] = [];
    if (credentials.value.length === 0) missing.push("凭据引用");
    if (targets.value.length === 0) missing.push("目标种子");
    const orchestration = initOrchestration.value;
    const fn = initializationFunction.value;
    const action = orchestration ? () => openOrchestration(orchestration.id) : fn ? () => openFunction(fn.id) : () => setView("functions");
    return {
      title: "完成初始化",
      summary: (project.value?.name ?? "当前项目") + " 已创建，" + missing.join("、") + "尚未登记。先完成初始化，再开始数据落地。",
      cta: orchestration ? "打开初始化编排" : "查看初始化功能",
      secondary: null,
      action
    };
  }
  if (stageKey.value === "landing") {
    const orchestration = landingOrchestrations.value[0] ?? null;
    const fn = collectionFunction.value;
    return {
      title: "开始数据落地",
      summary: "初始化配置已就绪，但还没有资源对象。选择一条数据落地编排，填入目标与采集输入后运行。",
      cta: orchestration ? "选择第一条数据落地编排" : fn ? "打开采集功能" : "查看功能目录",
      secondary: null,
      action: orchestration ? () => openOrchestration(orchestration.id) : fn ? () => openFunction(fn.id) : () => setView("functions")
    };
  }
  if (stageKey.value === "baseline") {
    const fn = baselineEvaluate.value;
    const orchestration = landingOrchestrations.value[0] ?? null;
    return {
      title: "评估并确认服务基线",
      summary: "已发现 " + resourceObjects.value.length + " 个资源对象，尚未确认基线。先用多特征评估身份，再确认可信基线。",
      cta: fn ? "打开基线评估功能" : orchestration ? "打开数据落地编排" : "查看编排",
      secondary: orchestration,
      action: fn ? () => openFunction(fn.id) : orchestration ? () => openOrchestration(orchestration.id) : () => setView("flows")
    };
  }
  return {
    title: runningExecutions.value.length ? "跟进当前执行" : "进入对象与执行",
    summary: "已确认 " + baselines.value.length + " 条基线，当前有 " + resourceObjects.value.length + " 个资源对象。" + (runningExecutions.value.length ? "有 " + runningExecutions.value.length + " 个执行正在运行，可在执行页跟进进度。" : "当前没有运行中的执行，可继续核对对象或巡检。"),
    cta: runningExecutions.value.length ? "查看运行中的执行" : "查看对象清单",
    secondary: null,
    action: runningExecutions.value.length ? () => selectExecution(runningExecutions.value[0].id) : () => openObjects("list")
  };
});

const quickLinks = computed(() => {
  const links: { label: string; action: () => void }[] = [];
  if (state.orchestrations.length) links.push({ label: "全部编排", action: () => setView("flows") });
  if (state.objects.length) links.push({ label: "对象清单", action: () => openObjects("list") });
  if (state.executions.length) links.push({ label: "执行记录", action: () => setView("executions") });
  return links;
});

interface OrchestrationGroup {
  id: string;
  title: string;
  order: number;
  items: OrchestrationInfo[];
}

const orchestrationGroups = computed<OrchestrationGroup[]>(() => {
  const map = new Map<string, OrchestrationGroup>();
  for (const item of state.orchestrations) {
    const group = map.get(item.category) ?? { id: item.category, title: item.category_title, order: item.category_order, items: [] };
    group.items.push(item);
    map.set(item.category, group);
  }
  return Array.from(map.values()).sort((left, right) => left.order - right.order || left.title.localeCompare(right.title, "zh-CN"));
});

function requiredToFill(orchestration: OrchestrationInfo): number {
  return orchestration.inputs.filter((input) => input.required && input.name !== "project_id").length;
}

function stepSummary(orchestration: OrchestrationInfo): string {
  return orchestration.steps.map((step) => step.title).join(" → ");
}

function subjectLabels(values?: string[]): string {
  if (!values?.length) return "未限定对象";
  return values.map((name) => objectTypeInfo(name)?.display_name ?? name).join("、");
}

function formatTime(value?: string | null): string {
  if (!value || value.startsWith("0001-01-01")) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString();
}

function openRecent(id: string): void {
  selectExecution(id);
}
</script>

<template>
  <section class="command-center">
    <header class="command-hero">
      <div class="command-hero-main">
        <p class="eyebrow">指挥台 · 当前项目</p>
        <h1>{{ project?.name || "当前项目" }}</h1>
        <p class="command-sub">从项目状态决定下一步，再进入具体工作区执行；这里的计数与分类来自实时对象和声明。</p>
      </div>
      <div class="command-status">
        <span class="command-state" :data-stage="stageKey">{{ statusLabel }}</span>
        <button v-if="runningExecutions.length" class="command-pill" @click="setView('executions')">运行中 {{ runningExecutions.length }}</button>
        <button v-if="abnormalCount" class="command-pill warn" @click="setView('executions')">需关注 {{ abnormalCount }}</button>
      </div>
    </header>

    <div class="command-grid command-focus">
      <section class="next-action" :data-stage="stageKey">
        <p class="eyebrow">下一步</p>
        <h2>{{ nextAction.title }}</h2>
        <p class="next-action-summary">{{ nextAction.summary }}</p>
        <div class="action-row">
          <UiButton variant="primary" @click="nextAction.action">{{ nextAction.cta }}</UiButton>
          <UiButton v-if="nextAction.secondary" @click="openOrchestration(nextAction.secondary.id)">打开 {{ nextAction.secondary.title }}</UiButton>
        </div>
        <div v-if="quickLinks.length" class="next-links">
          <span class="meta-label">快速进入</span>
          <button v-for="link in quickLinks" :key="link.label" class="text-link" @click="link.action">{{ link.label }}</button>
        </div>
      </section>

      <section class="readiness-card">
        <header class="command-card-head">
          <div><p class="eyebrow">准备度</p><h2>数据落地条件</h2></div>
          <span class="muted">仅展示当前项目真实状态</span>
        </header>
        <ul class="readiness-list">
          <li v-for="item in readiness" :key="item.key" :class="{ met: item.ok }">
            <span class="readiness-mark" aria-hidden="true">{{ item.ok ? "✓" : "·" }}</span>
            <span class="readiness-label">{{ item.label }}</span>
            <strong>{{ item.value }}</strong>
            <small>{{ item.hint }}</small>
          </li>
        </ul>
      </section>
    </div>

    <section class="command-section">
      <header class="command-card-head section-head">
        <div><p class="eyebrow">可用编排</p><h2>按 workflow 声明分类</h2></div>
        <p class="ui-hint">{{ state.orchestrations.length }} 条编排 · 点击卡片进入编排页填写并运行</p>
      </header>
      <p v-if="orchestrationGroups.length === 0" class="command-empty">当前还没有声明编排；可从项目工作区的功能目录使用底层工具能力。</p>
      <div v-for="group in orchestrationGroups" :key="group.id" class="orchestration-category">
        <div class="category-heading">
          <h3>{{ group.title }}</h3>
          <span>{{ group.items.length }}</span>
          <code>{{ group.id }}</code>
        </div>
        <div class="orchestration-cards">
          <button v-for="item in group.items" :key="item.id" class="orchestration-card" @click="openOrchestration(item.id)">
            <span class="card-top"><strong>{{ item.title }}</strong><span class="tag">{{ item.category_title }}</span></span>
            <code class="card-id">{{ item.id }}</code>
            <span class="card-steps">{{ stepSummary(item) }}</span>
            <span class="card-meta">
              <span class="meta-chip">{{ item.steps.length }} 步</span>
              <span class="meta-chip">{{ item.inputs.length }} 项输入</span>
              <span class="meta-chip">{{ requiredToFill(item) ? "需填 " + requiredToFill(item) + " 项" : "仅项目上下文" }}</span>
            </span>
            <small>适用：{{ subjectLabels(item.subject_types) }}</small>
          </button>
        </div>
      </div>
    </section>

    <div class="command-grid command-secondary">
      <section class="command-card">
        <header class="command-card-head">
          <div><p class="eyebrow">最近执行</p><h2>运行与待确认</h2></div>
          <UiButton v-if="state.executions.length" size="sm" @click="setView('executions')">全部执行</UiButton>
        </header>
        <ul v-if="recentExecutions.length" class="command-list">
          <li v-for="item in recentExecutions" :key="item.id">
            <button class="command-list-button" @click="openRecent(item.id)">
              <span class="command-list-main"><strong>{{ item.title }}</strong><small>{{ formatTime(item.created_at) }}</small></span>
              <UiStatus :status="item.status" />
            </button>
          </li>
        </ul>
        <p v-else class="command-empty">暂无执行记录。完成初始化后，运行编排或功能的结果会出现在这里。</p>
      </section>
      <section class="command-card">
        <header class="command-card-head">
          <div><p class="eyebrow">资料</p><h2>声明摘要</h2></div>
          <UiButton size="sm" @click="setView('registry')">打开注册表</UiButton>
        </header>
        <dl class="registry-summary">
          <div><dt>模块</dt><dd>{{ state.modules.length }}</dd></div>
          <div><dt>功能</dt><dd>{{ state.functions.length }}</dd></div>
          <div><dt>编排</dt><dd>{{ state.orchestrations.length }}</dd></div>
          <div><dt>对象类型</dt><dd>{{ state.objectTypes.length }}</dd></div>
          <div><dt>关系声明</dt><dd>{{ state.relations.length }}</dd></div>
        </dl>
        <p class="ui-hint">注册表是系统声明台账；对象计数来自当前项目实例，二者口径不同。</p>
      </section>
    </div>
  </section>
</template>
