<script setup lang="ts">
defineProps<{
  summary?: string | null;
  outputRef?: string | null;
  errorCode?: string | null;
  errorMessage?: string | null;
}>();
</script>

<template>
  <div v-if="summary || outputRef || errorCode || errorMessage" class="layer-detail">
    <p v-if="summary" class="output">{{ summary }}</p>
    <p v-if="outputRef" class="muted">输出：{{ outputRef }}</p>
    <p v-if="errorCode || errorMessage" class="error-line">
      {{ errorCode || "ERROR" }} · {{ errorMessage || "执行失败" }}
    </p>
  </div>
</template>
