<script setup lang="ts">
import { computed } from "vue";
import { confirmBaseline, countsByType, runningExecutions, setStage, setView, stages, state } from "../lib/store";
import type { Stage } from "../lib/store";
import UiButton from "../ui/UiButton.vue";
import UiEmpty from "../ui/UiEmpty.vue";
import UiPanel from "../ui/UiPanel.vue";
import UiStatus from "../ui/UiStatus.vue";

const currentIndex = computed(() => stages.findIndex((item) => item.id === state.stage));
const recent = computed(() => state.executions.slice(0, 6));
const abnormal = computed(() =>
  state.executions.filter((item) => ["failed", "partial", "timeout", "waiting_confirmation"].includes(item.status)).length
);

function barWidth(count: number): number {
  return Math.min(100, count * 4);
}

function jump(stage: Stage, view: "home" | "objects" | "flows" | "executions"): void {
  setStage(stage);
  setView(view);
}
</script>

<template>
  <section class="stage-home">
    <div class="stage-rail" role="tablist" aria-label="阶段">
      <button
        v-for="(item, index) in stages"
        :key="item.id"
        class="stage-step"
        :class="{ active: state.stage === item.id, done: index < currentIndex }"
        @click="setStage(item.id)"
      >
        <span class="stage-id">{{ item.id }}</span>
        <strong>{{ item.title }}</strong>
        <small>{{ item.hint }}</small>
      </button>
    </div>

    <UiEmpty
      v-if="state.stage === 'S0'"
      title="还没有接维数据"
      description="交付方可以先采集并导出交接包；接维方可以创建项目、导入或开始首次发现。"
    >
      <template #action>
        <div class="action-row">
          <UiButton variant="primary" @click="jump('S1', 'flows')">交付采集</UiButton>
          <UiButton @click="jump('S2', 'objects')">开始接维</UiButton>
        </div>
      </template>
    </UiEmpty>

    <template v-else-if="state.stage === 'S1'">
      <UiPanel title="采集与导入" hint="交付阶段的入口：采集、校验、导出交接包">
        <div class="metric-grid">
          <div class="metric"><strong>{{ state.objects.length }}</strong><span>对象</span></div>
          <div class="metric"><strong>{{ state.executions.length }}</strong><span>执行</span></div>
          <div class="metric"><strong>{{ state.modules.length }}</strong><span>启用模块</span></div>
          <div class="metric"><strong>{{ state.workflows.length }}</strong><span>编排</span></div>
        </div>
        <p class="ui-hint">采集与导出接口由 071 提供；当前可先查看对象与执行结果。</p>
        <UiButton variant="primary" @click="jump('S2', 'objects')">进入基线确认</UiButton>
      </UiPanel>
    </template>

    <template v-else-if="state.stage === 'S2'">
      <UiPanel title="基线确认" hint="检查缺口、归属与关系，确认后进入日常运维">
        <div class="metric-grid">
          <div class="metric"><strong>{{ state.objects.length }}</strong><span>对象</span></div>
          <div class="metric"><strong>{{ countsByType.length }}</strong><span>对象类型</span></div>
          <div class="metric"><strong>{{ state.relations.length }}</strong><span>关系声明</span></div>
          <div class="metric"><strong>{{ abnormal }}</strong><span>待处理执行</span></div>
        </div>
        <p class="ui-hint">确认基线会记录当前项目的时间点；后续可对比漂移。</p>
        <div class="action-row">
          <UiButton variant="primary" @click="confirmBaseline">确认基线并进入日常</UiButton>
          <UiButton @click="setView('map')">先看对象地图</UiButton>
        </div>
      </UiPanel>
    </template>

    <template v-else>
      <div class="home-grid">
        <UiPanel title="维度矩阵" hint="按对象类型聚合；点类型进入对象列表">
          <table class="data-table">
            <thead><tr><th>维度</th><th>数量</th><th>占比</th></tr></thead>
            <tbody>
              <tr v-for="row in countsByType" :key="row.type" @click="state.typeFilter = row.type; setView('objects')">
                <td>{{ row.title }}</td>
                <td>{{ row.count }}</td>
                <td>
                  <span class="bar"><span :style="{ width: barWidth(row.count) + '%' }"></span></span>
                </td>
              </tr>
            </tbody>
          </table>
          <p v-if="countsByType.length === 0" class="ui-hint">暂无对象。</p>
        </UiPanel>
        <UiPanel title="运行与风险" hint="运行中、失败与等待确认">
          <div class="metric-grid">
            <div class="metric"><strong>{{ runningExecutions.length }}</strong><span>运行中</span></div>
            <div class="metric"><strong>{{ abnormal }}</strong><span>需关注</span></div>
            <div class="metric"><strong>{{ state.stage }}</strong><span>当前阶段</span></div>
          </div>
          <h3>最近执行</h3>
          <ul class="compact-list">
            <li v-for="item in recent" :key="item.id" @click="state.selectedExecutionId = item.id; setView('executions')">
              <span>{{ item.title }}</span>
              <UiStatus :status="item.status" />
            </li>
          </ul>
          <p v-if="recent.length === 0" class="ui-hint">暂无执行。</p>
        </UiPanel>
      </div>
    </template>
  </section>
</template>
