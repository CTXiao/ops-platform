<script setup lang="ts">
import { computed } from "vue";
import { objectTypeInfo, openObjects, project, selectedObject, selectExecution, selectObject, state } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";
import UiStatus from "../ui/UiStatus.vue";

const landing = computed(() => state.landing?.project.id === state.selectedProjectId ? state.landing : null);
const attention = computed(() => state.candidates.filter((item) => item.status === "confirmed" && item.state !== "confirmed"));
const matchedPending = computed(() => state.candidates.filter((item) => item.status === "candidate" || item.state === "unmatched"));
const checks = computed(() => [
  { key: "stale", title: "观测过期", count: state.candidates.filter((item) => item.state === "stale").length, hint: "最近证据超过 24 小时，需要重新采集更新" },
  { key: "drifted", title: "证据漂移", count: state.candidates.filter((item) => item.state === "drifted").length, hint: "最新观测不再命中已确认对象类型" },
  { key: "landed", title: "待确认基线", count: state.candidates.filter((item) => item.state === "landed").length, hint: "资源已落地，但仍需在指挥台确认服务基线" },
  { key: "missing", title: "对象缺失", count: state.candidates.filter((item) => item.state === "missing").length, hint: "已确认对象在项目资源中不存在" }
]);

function typeName(value?: string): string { return value ? objectTypeInfo(value)?.display_name ?? value : "—"; }
function locate(item: { asset_id?: string }): void {
  if (!item.asset_id) return;
  openObjects("list");
  void selectObject(item.asset_id);
}
</script>

<template>
  <section class="patrol-view">
    <header class="list-head">
      <div><p class="eyebrow">使用 · 只读巡检</p><h2>{{ project?.name }} 的数据巡检</h2><p class="ui-hint">只读消费当前项目已落地数据与接维证据，不修改配置、不执行修复。修复与更新从指挥台发起。</p></div>
    </header>
    <div class="patrol-grid">
      <article v-for="check in checks" :key="check.key" class="patrol-card" :class="{ attention: check.count > 0 }">
        <p class="eyebrow">{{ check.title }}</p><strong>{{ check.count }}</strong><small>{{ check.hint }}</small>
      </article>
      <article class="patrol-card"><p class="eyebrow">当前对象</p><strong>{{ state.objects.length }}</strong><small>项目内可查看的非配置对象</small></article>
      <article class="patrol-card"><p class="eyebrow">待人工识别</p><strong>{{ matchedPending.length }}</strong><small>候选与未匹配项</small></article>
    </div>
    <section class="command-card">
      <header class="command-card-head"><div><p class="eyebrow">巡检发现</p><h2>需要关注的对象证据</h2></div><span class="muted">{{ landing ? "来自当前项目落地状态" : "落地数据加载中" }}</span></header>
      <div v-if="attention.length" class="patrol-findings">
        <article v-for="item in attention" :key="item.id" class="patrol-finding">
          <div><strong>{{ item.address }}</strong><span class="tag">{{ item.title || item.object_type }}</span></div>
          <p>最新信号：<code v-for="signal in item.signals" :key="signal">{{ signal }} </code><code v-if="!item.signals.length">无</code></p>
          <div class="patrol-finding-actions"><UiStatus :status="item.state === 'drifted' || item.state === 'missing' ? 'failed' : 'waiting_confirmation'" :label="item.state === 'drifted' ? '证据漂移' : item.state === 'stale' ? '观测过期' : item.state === 'missing' ? '对象缺失' : '待确认基线'" /><UiButton v-if="item.asset_id" size="sm" @click="locate(item)">定位对象</UiButton></div>
        </article>
      </div>
      <UiEmpty v-else title="暂无异常发现" description="当前没有过期、漂移、缺失或待确认基线的已确认对象。巡检只读展示，不在此修复。" />
    </section>
    <section class="command-card">
      <header class="command-card-head"><div><p class="eyebrow">最近巡检/执行记录</p><h2>项目执行历史</h2></div></header>
      <ul v-if="state.executions.length" class="command-list">
        <li v-for="item in state.executions.slice(0, 6)" :key="item.id"><button class="command-list-button" @click="selectExecution(item.id)"><span class="command-list-main"><strong>{{ item.title }}</strong><small>{{ item.type }} · {{ new Date(item.created_at).toLocaleString() }}</small></span><UiStatus :status="item.status" /></button></li>
      </ul>
      <p v-else class="ui-hint">暂无项目执行记录。</p>
    </section>
    <p v-if="selectedObject" class="ui-hint">对象 {{ selectedObject.name }} 属于 {{ typeName(selectedObject.object_type) }}，可在对象工作区查看属性、关系与时间线。</p>
  </section>
</template>
