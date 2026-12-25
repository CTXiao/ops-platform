<script setup lang="ts">
import { computed } from "vue";
import { countsByType, hasObjects, journey, openObjects, runningExecutions, setView, state } from "../lib/store";
import UiEmpty from "../ui/UiEmpty.vue";
import UiPanel from "../ui/UiPanel.vue";
import UiStatus from "../ui/UiStatus.vue";
import UiButton from "../ui/UiButton.vue";

const steps = [
  { id: "S1", title: "初始化" },
  { id: "S2", title: "采集" },
  { id: "S3", title: "基线确认" }
];
const currentIndex = computed(() => steps.findIndex((item) => item.id === journey.value.id));
const recent = computed(() => state.executions.slice(0, 6));
const abnormal = computed(() =>
  state.executions.filter((item) => ["failed", "partial", "timeout", "waiting_confirmation"].includes(item.status)).length
);
const collectionFunctions = computed(() =>
  state.functions.filter((item) => item.category === "collection" || item.id.includes(".collect"))
);

function barWidth(count: number): number {
  return Math.min(100, count * 4);
}
</script>

<template>
  <section class="stage-home">
    <header class="journey-head">
      <div>
        <p class="eyebrow">数据落地</p>
        <h2>{{ journey.title }}</h2>
        <p class="ui-hint">{{ journey.hint }}</p>
      </div>
      <ol class="journey-steps" aria-label="数据落地进度">
        <li v-for="(item, index) in steps" :key="item.id" :class="{ current: index === currentIndex, done: index < currentIndex }">
          <span>{{ item.id }}</span>{{ item.title }}
        </li>
      </ol>
    </header>

    <UiEmpty
      v-if="!hasObjects"
      title="项目已创建，下一步：采集与导入"
      description="采集入口是独立功能，按输入输出声明。选择入口运行后，对象树会落到当前项目。"
    >
      <template #action>
        <div v-if="collectionFunctions.length" class="function-hints">
          <span v-for="item in collectionFunctions" :key="item.id" class="function-hint">
            <strong>{{ item.title }}</strong>
            <small>{{ item.id }}</small>
          </span>
        </div>
        <p v-else class="ui-hint">当前模块还没有声明采集功能。</p>
        <div class="action-row">
          <UiButton variant="primary" @click="setView('functions')">打开功能目录</UiButton>
        </div>
      </template>
    </UiEmpty>

    <template v-else>
      <div class="home-grid">
        <UiPanel title="对象概览" hint="按对象类型聚合；点类型进入对象列表">
          <table class="data-table">
            <thead><tr><th>类型</th><th>数量</th><th>占比</th></tr></thead>
            <tbody>
              <tr v-for="row in countsByType" :key="row.type" @click="openObjects('list', { type: row.type })">
                <td>{{ row.title }}</td>
                <td>{{ row.count }}</td>
                <td><span class="bar"><span :style="{ width: barWidth(row.count) + '%' }"></span></span></td>
              </tr>
            </tbody>
          </table>
          <p v-if="countsByType.length === 0" class="ui-hint">暂无对象。</p>
        </UiPanel>
        <UiPanel title="运行与风险" hint="运行中、失败与等待确认">
          <div class="metric-grid">
            <div class="metric"><strong>{{ state.objects.length }}</strong><span>对象</span></div>
            <div class="metric"><strong>{{ runningExecutions.length }}</strong><span>运行中</span></div>
            <div class="metric"><strong>{{ abnormal }}</strong><span>需关注</span></div>
          </div>
          <h3>最近执行</h3>
          <ul class="compact-list">
            <li v-for="item in recent" :key="item.id" @click="state.selectedExecutionId = item.id; setView('executions')">
              <span>{{ item.title }}</span>
              <UiStatus :status="item.status" />
            </li>
          </ul>
          <p v-if="recent.length === 0" class="ui-hint">暂无执行记录。</p>
        </UiPanel>
      </div>
    </template>
  </section>
</template>
