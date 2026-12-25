<script setup lang="ts">
const props = defineProps<{ status: string; label?: string }>();

const labels: Record<string, string> = {
  pending: "待执行",
  running: "执行中",
  success: "成功",
  failed: "失败",
  timeout: "超时",
  skipped: "跳过",
  retrying: "重试中",
  partial: "部分成功",
  waiting_confirmation: "等待确认",
  cancelled: "已取消",
  declared: "已声明",
  discovered: "已发现",
  verified: "已校验",
  drifted: "漂移",
  missing: "缺失"
};
</script>

<template>
  <span class="ui-status" :data-status="props.status">{{ props.label || labels[props.status] || props.status }}</span>
</template>
