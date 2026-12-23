<script setup lang="ts">
import { computed } from "vue";

const props = defineProps<{ asset?: { name?: string; labels?: Record<string, string> } }>();
const labels = computed(() => Object.entries(props.asset?.labels ?? {}));
</script>

<template>
  <div class="pod-matrix">
    <strong>{{ asset?.name || "Pod" }}</strong>
    <div class="pod-cells">
      <span v-for="[key, value] in labels" :key="key">
        <small>{{ key }}</small>
        <b>{{ value }}</b>
      </span>
    </div>
    <p v-if="labels.length === 0" class="ui-hint">暂无 Pod 标签。</p>
  </div>
</template>

<style scoped>
.pod-matrix { margin-top: 10px; display: grid; gap: 8px; }
.pod-cells { display: flex; flex-wrap: wrap; gap: 6px; }
.pod-cells span { display: grid; gap: 2px; padding: 6px 8px; border: 1px solid #22304d; border-radius: 8px; }
.pod-cells small { color: #93a4c3; font-size: 0.68rem; }
.pod-cells b { font-size: 0.78rem; }
</style>
