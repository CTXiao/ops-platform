<script setup lang="ts">
import { computed } from "vue";
import { objectTypeInfo, project, projectActions, state } from "../lib/store";
import type { OrchestrationInfo } from "../types";
import WorkflowRunPanel from "./WorkflowRunPanel.vue";
import UiEmpty from "../ui/UiEmpty.vue";

const selected = computed<OrchestrationInfo | null>(() => projectActions.value.find((item) => item.id === state.selectedOrchestrationId) ?? projectActions.value[0] ?? null);

function subjectLabels(values?: string[]): string {
  if (!values?.length) return "不限定对象";
  return values.map((name) => objectTypeInfo(name)?.display_name ?? name).join("、");
}
function choose(id: string): void { state.selectedOrchestrationId = id; }
</script>

<template>
  <section class="project-actions-view">
    <header class="list-head">
      <div>
        <p class="eyebrow">项目内作业 · {{ project?.name || "当前项目" }}</p>
        <h2>作用于本项目已落地对象的作业</h2>
        <p class="ui-hint">只显示声明为 <code>action_scope: project</code> 且适用对象已在本项目落地的动作；定义来自平台，执行归属本项目。</p>
      </div>
      <div class="catalog-count"><strong>{{ projectActions.length }}</strong><span>个适用动作</span></div>
    </header>
    <UiEmpty v-if="projectActions.length === 0" title="当前项目暂无适用作业" description="只有当项目内存在匹配声明 subject_types 的已落地对象，且编排声明为 project 场景时，动作才会出现在这里。" />
    <div v-else class="project-actions-layout">
      <nav class="catalog-list" aria-label="适用项目作业">
        <button v-for="item in projectActions" :key="item.id" class="catalog-row" :class="{ active: selected?.id === item.id }" @click="choose(item.id)">
          <span class="catalog-row-head"><strong>{{ item.title }}</strong><span class="tag">{{ item.category_title }}</span></span>
          <small class="catalog-row-id">{{ item.id }} · {{ item.module }}</small>
          <span class="catalog-row-meta"><span class="meta-chip">{{ item.steps.length }} 步</span><span class="meta-chip">项目内作业</span></span>
          <small>适用：{{ subjectLabels(item.subject_types) }}</small>
        </button>
      </nav>
      <div v-if="selected" class="project-action-panel">
        <header class="project-action-head">
          <div><p class="eyebrow">{{ selected.category_title }}</p><h2>{{ selected.title }}</h2><p class="ui-hint">{{ selected.description || "未提供描述" }}</p></div>
        </header>
        <p class="canvas-legend"><b>适用项目</b> {{ project?.name }} · <b>适用对象</b> {{ subjectLabels(selected.subject_types) }} · <b>步骤</b> {{ selected.steps.map((step) => step.title).join(" → ") }}</p>
        <WorkflowRunPanel :key="selected.id" :orchestration="selected" embedded />
      </div>
    </div>
  </section>
</template>
