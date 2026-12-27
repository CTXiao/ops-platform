<script setup lang="ts">
import { computed } from "vue";
import { objectTypeInfo, project, projectActions, state } from "../lib/store";
import type { OrchestrationInfo } from "../types";
import PageHeader from "./PageHeader.vue";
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
    <PageHeader title="作业">
      <div class="catalog-count"><strong>{{ projectActions.length }}</strong><span>个适用动作</span></div>
    </PageHeader>
    <UiEmpty v-if="projectActions.length === 0" title="当前项目暂无适用作业" description="已落地对象匹配项目内作业声明后显示。" />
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
          <div><p class="eyebrow">{{ selected.category_title }}</p><h2>{{ selected.title }}</h2><p v-if="selected.description" class="ui-hint">{{ selected.description }}</p></div>
        </header>
        <p class="canvas-legend"><b>适用项目</b> {{ project?.name }} · <b>适用对象</b> {{ subjectLabels(selected.subject_types) }} · <b>步骤</b> {{ selected.steps.map((step) => step.title).join(" → ") }}</p>
        <WorkflowRunPanel :key="selected.id" :orchestration="selected" embedded />
      </div>
    </div>
  </section>
</template>
