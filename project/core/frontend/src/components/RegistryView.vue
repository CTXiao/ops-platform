<script setup lang="ts">
import { state } from "../lib/store";
import UiEmpty from "../ui/UiEmpty.vue";
import UiPanel from "../ui/UiPanel.vue";
</script>

<template>
  <section class="registry-view">
    <UiPanel title="对象类型" :hint="state.objectTypes.length + ' 个声明'">
      <table v-if="state.objectTypes.length" class="data-table">
        <thead><tr><th>名称</th><th>显示名</th><th>身份</th><th>模块</th></tr></thead>
        <tbody>
          <tr v-for="type in state.objectTypes" :key="type.name">
            <td><code>{{ type.name }}</code></td>
            <td>{{ type.display_name }}</td>
            <td>{{ type.identity }}</td>
            <td class="muted">{{ type.module_id || "-" }}</td>
          </tr>
        </tbody>
      </table>
      <UiEmpty v-else title="暂无对象类型" description="启用模块后，manifest 声明的类型会同步到注册表。" />
    </UiPanel>
    <UiPanel title="关系声明" :hint="state.relations.length + ' 条'">
      <table v-if="state.relations.length" class="data-table">
        <thead><tr><th>源</th><th>目标</th><th>语义</th><th>基数</th><th>发现</th></tr></thead>
        <tbody>
          <tr v-for="relation in state.relations" :key="relation.source_type + relation.target_type + relation.semantics">
            <td>{{ relation.source_type }}</td>
            <td>{{ relation.target_type }}</td>
            <td><code>{{ relation.semantics }}</code></td>
            <td>{{ relation.cardinality }}</td>
            <td class="muted">{{ relation.scenario ? relation.scenario + " #" + relation.order : "-" }}</td>
          </tr>
        </tbody>
      </table>
      <UiEmpty v-else title="暂无关系" description="模块 manifest 的 relations 会在这里汇总。" />
    </UiPanel>
    <UiPanel title="模块" :hint="state.modules.length + ' 个已启用'">
      <ul class="compact-list">
        <li v-for="module in state.modules" :key="module.id">
          <code>{{ module.id }}</code>
          <span>{{ module.title }}</span>
          <span class="tag">{{ module.type }}</span>
        </li>
      </ul>
    </UiPanel>
  </section>
</template>
