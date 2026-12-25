<script setup lang="ts">
import { setPlatformTab, state } from "../lib/store";
import type { PlatformTab } from "../lib/store";
import FunctionCatalog from "./FunctionCatalog.vue";
import OrchestrationView from "./OrchestrationView.vue";
import RegistryView from "./RegistryView.vue";

const tabs: { id: PlatformTab; title: string; hint: string }[] = [
  { id: "functions", title: "功能定义", hint: "底层能力原子与参数契约" },
  { id: "orchestrations", title: "编排定义", hint: "DAG 与接维/项目内作业场景" },
  { id: "registry", title: "注册表", hint: "对象类型、关系、模块与声明台账" }
];
</script>

<template>
  <section class="platform-view">
    <header class="platform-head">
      <div>
        <p class="eyebrow">平台能力与声明</p>
        <h1>平台定义独立于具体项目</h1>
        <p class="ui-hint">这里只回答“平台能做什么、声明了什么”。实际使用必须带项目上下文：接维动作在指挥台，项目内作业在对应项目工作区。</p>
      </div>
      <div class="platform-tabs" role="tablist" aria-label="平台能力分类">
        <button v-for="tab in tabs" :key="tab.id" role="tab" :aria-selected="state.platformTab === tab.id" :class="{ active: state.platformTab === tab.id }" @click="setPlatformTab(tab.id)">
          <strong>{{ tab.title }}</strong><small>{{ tab.hint }}</small>
        </button>
      </div>
    </header>
    <div class="platform-body">
      <FunctionCatalog v-if="state.platformTab === 'functions'" />
      <OrchestrationView v-else-if="state.platformTab === 'orchestrations'" :readonly="true" />
      <RegistryView v-else />
    </div>
  </section>
</template>
