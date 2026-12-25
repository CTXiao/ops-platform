<script setup lang="ts">
import { computed, ref } from "vue";
import { openFunction, openOrchestration, state } from "../lib/store";
import type { FunctionField, FunctionInfo, OrchestrationInfo } from "../types";
import UiEmpty from "../ui/UiEmpty.vue";
import UiPanel from "../ui/UiPanel.vue";

type Tab = "objects" | "relations" | "modules" | "functions" | "orchestrations";
const active = ref<Tab>("objects");
const query = ref("");

const tabs = computed<{ id: Tab; title: string; count: number }[]>(() => [
  { id: "objects", title: "对象类型", count: state.objectTypes.length },
  { id: "relations", title: "关系", count: state.relations.length },
  { id: "modules", title: "模块", count: state.modules.length },
  { id: "functions", title: "功能", count: state.functions.length },
  { id: "orchestrations", title: "编排", count: state.orchestrations.length }
]);

const keyword = computed(() => query.value.trim().toLowerCase());
const matches = (...values: (string | undefined)[]): boolean => {
  if (!keyword.value) return true;
  return values.some((value) => (value || "").toLowerCase().includes(keyword.value));
};

const objectTypes = computed(() => state.objectTypes.filter((item) => matches(item.name, item.display_name, item.identity, item.module_id)));
const relations = computed(() => state.relations.filter((item) => matches(item.source_type, item.target_type, item.semantics, item.module_id)));
const modules = computed(() => state.modules.filter((item) => matches(item.id, item.title, item.type)));
const functions = computed(() => state.functions.filter((item) => matches(item.id, item.title, item.category, item.category_title, item.audience, item.module_id, item.handler.id, ...(item.subject_types ?? []))));
const orchestrations = computed(() => state.orchestrations.filter((item) => matches(item.id, item.title, item.category, item.category_title, item.description, item.module, ...(item.subject_types ?? []), ...item.steps.map((step) => step.function || step.capability))));

function inputSummary(fields?: FunctionField[]): string {
  if (!fields?.length) return "—";
  return fields.map((field) => field.name + (field.required ? "*" : "")).join(", ");
}
function outputSummary(fields?: FunctionField[]): string {
  if (!fields?.length) return "—";
  return fields.map((field) => field.name).join(", ");
}
function usedBy(functionId: string): OrchestrationInfo[] {
  return state.orchestrations.filter((item) => item.steps.some((step) => step.function === functionId));
}
function stepFunctions(orchestration: OrchestrationInfo): string[] {
  const ids = orchestration.steps.map((step) => step.function || step.capability || "").filter(Boolean);
  return ids;
}
function functionLabel(id: string): string {
  const fn = state.functions.find((item) => item.id === id);
  return fn ? fn.title + " (" + id + ")" : id;
}
function groups(orchestration: OrchestrationInfo): string {
  const values = Array.from(new Set(orchestration.steps.map((step) => step.group || "步骤")));
  return values.join(" / ");
}
function confirmCount(orchestration: OrchestrationInfo): number {
  return orchestration.steps.filter((step) => step.confirm || step.destructive).length;
}
function moduleObjectTypes(id: string): number {
  return state.objectTypes.filter((item) => item.module_id === id).length;
}
function moduleRelations(id: string): number {
  return state.relations.filter((item) => item.module_id === id).length;
}
function moduleFunctions(id: string): number {
  return state.functions.filter((item) => item.module_id === id).length;
}
function moduleOrchestrations(id: string): number {
  return state.orchestrations.filter((item) => item.module === id).length;
}
function subjectLabels(values?: string[]): string {
  if (!values?.length) return "—";
  return values.map((name) => state.objectTypes.find((item) => item.name === name)?.display_name ?? name).join(" / ");
}
</script>

<template>
  <section class="registry-view">
    <header class="list-head">
      <div>
        <p class="eyebrow">注册表</p>
        <h2>系统声明台账</h2>
        <p class="ui-hint">对象类型、关系、模块、功能、编排的完整平铺清单；点击功能或编排可跳到使用入口。</p>
      </div>
      <input v-model="query" class="registry-search" placeholder="搜索 ID / 名称 / 模块 / 语义" aria-label="搜索注册表" />
    </header>
    <div class="registry-tabs" role="tablist">
      <button
        v-for="item in tabs"
        :key="item.id"
        class="registry-tab"
        :class="{ active: active === item.id }"
        @click="active = item.id"
      >
        {{ item.title }} <span>{{ item.count }}</span>
      </button>
    </div>

    <UiPanel v-if="active === 'objects'" title="对象类型" :hint="objectTypes.length + ' 个声明'">
      <div class="table-scroll">
        <table v-if="objectTypes.length" class="data-table">
          <thead><tr><th>名称</th><th>显示名</th><th>分类</th><th>身份</th><th>模块</th></tr></thead>
          <tbody>
            <tr v-for="type in objectTypes" :key="type.name">
              <td><code>{{ type.name }}</code></td><td>{{ type.display_name }}</td><td><span class="tag">{{ type.category_title }}</span></td><td>{{ type.identity }}</td><td class="muted">{{ type.module_id || "-" }}</td>
            </tr>
          </tbody>
        </table>
        <UiEmpty v-else title="没有匹配的对象类型" description="调整搜索或启用声明该类型的模块。" />
      </div>
    </UiPanel>

    <UiPanel v-if="active === 'relations'" title="关系声明" :hint="relations.length + ' 条'">
      <div class="table-scroll">
        <table v-if="relations.length" class="data-table">
          <thead><tr><th>源类型</th><th>目标类型</th><th>语义</th><th>基数</th><th>模块</th><th>发现</th></tr></thead>
          <tbody>
            <tr v-for="relation in relations" :key="relation.source_type + relation.target_type + relation.semantics">
              <td><code>{{ relation.source_type }}</code></td><td><code>{{ relation.target_type }}</code></td>
              <td><code>{{ relation.semantics }}</code></td><td>{{ relation.cardinality }}</td>
              <td class="muted">{{ relation.module_id || "-" }}</td>
              <td class="muted">{{ relation.scenario ? relation.scenario + " #" + relation.order : "-" }}</td>
            </tr>
          </tbody>
        </table>
        <UiEmpty v-else title="没有匹配的关系" description="调整搜索或检查模块 manifest 的 relations。" />
      </div>
    </UiPanel>

    <UiPanel v-if="active === 'modules'" title="模块" :hint="modules.length + ' 个已启用'">
      <div class="table-scroll">
        <table v-if="modules.length" class="data-table">
          <thead><tr><th>模块 ID</th><th>名称</th><th>类型</th><th>对象类型</th><th>关系</th><th>功能</th><th>编排</th></tr></thead>
          <tbody>
            <tr v-for="module in modules" :key="module.id">
              <td><code>{{ module.id }}</code></td><td>{{ module.title }}</td><td><span class="tag">{{ module.type }}</span></td>
              <td>{{ moduleObjectTypes(module.id) }}</td><td>{{ moduleRelations(module.id) }}</td>
              <td>{{ moduleFunctions(module.id) }}</td><td>{{ moduleOrchestrations(module.id) }}</td>
            </tr>
          </tbody>
        </table>
        <UiEmpty v-else title="没有匹配的模块" description="调整搜索条件。" />
      </div>
    </UiPanel>

    <UiPanel v-if="active === 'functions'" title="功能" :hint="functions.length + ' 个声明；功能是独立可调用单元'">
      <div class="table-scroll">
        <table v-if="functions.length" class="data-table registry-table">
          <thead><tr><th>功能 ID</th><th>名称</th><th>分类</th><th>模块</th><th>适用对象</th><th>受众</th><th>输入</th><th>输出</th><th>副作用</th><th>运行方式</th><th>被编排引用</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="fn in functions" :key="fn.id" @click="openFunction(fn.id)">
              <td><code>{{ fn.id }}</code></td><td>{{ fn.title }}</td><td><span class="tag">{{ fn.category_title }}</span></td>
              <td class="muted">{{ fn.module_id || "-" }}</td><td class="schema-cell">{{ subjectLabels(fn.subject_types) }}</td><td><span class="tag">{{ fn.audience }}</span></td><td class="schema-cell">{{ inputSummary(fn.inputs) }}</td>
              <td class="schema-cell">{{ outputSummary(fn.outputs) }}</td><td><span class="tag">{{ fn.side_effect }}</span></td><td><span class="tag">{{ fn.mode }}</span></td>
              <td>
                <template v-if="usedBy(fn.id).length">
                  <span v-for="item in usedBy(fn.id)" :key="item.id" class="ref-chip">{{ item.title }}</span>
                </template>
                <span v-else class="muted">—</span>
              </td>
              <td><button class="link-button" @click.stop="openFunction(fn.id)">打开</button></td>
            </tr>
          </tbody>
        </table>
        <UiEmpty v-else title="没有匹配的功能" description="调整搜索或检查模块 manifest 的 provides.functions。" />
      </div>
    </UiPanel>

    <UiPanel v-if="active === 'orchestrations'" title="编排" :hint="orchestrations.length + ' 条固定编排；编排只连接功能'">
      <div class="table-scroll">
        <table v-if="orchestrations.length" class="data-table registry-table">
          <thead><tr><th>编排 ID</th><th>名称</th><th>分类</th><th>模块</th><th>适用对象</th><th>流程输入</th><th>步骤</th><th>分组</th><th>涉及功能</th><th>特征</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="item in orchestrations" :key="item.id" @click="openOrchestration(item.id)">
              <td><code>{{ item.id }}</code></td><td>{{ item.title }}</td><td><span class="tag">{{ item.category_title }}</span></td><td class="muted">{{ item.module }}</td><td class="schema-cell">{{ subjectLabels(item.subject_types) }}</td>
              <td class="schema-cell">{{ item.inputs.map((input) => input.name + (input.required ? "*" : "")).join(", ") || "—" }}</td>
              <td>{{ item.steps.length }}</td><td>{{ groups(item) }}</td>
              <td class="schema-cell"><span v-for="id in stepFunctions(item)" :key="id" class="ref-chip">{{ functionLabel(id) }}</span></td>
              <td><span v-if="confirmCount(item)" class="tag">含 {{ confirmCount(item) }} 个确认节点</span><span v-else class="tag">自动</span></td>
              <td><button class="link-button" @click.stop="openOrchestration(item.id)">打开画布</button></td>
            </tr>
          </tbody>
        </table>
        <UiEmpty v-else title="没有匹配的编排" description="调整搜索或检查 orchestrations 下的 workflow。" />
      </div>
    </UiPanel>
  </section>
</template>
