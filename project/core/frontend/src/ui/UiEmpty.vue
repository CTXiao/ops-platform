<script setup lang="ts">
defineProps<{ title: string }>();
</script>

<template>
  <div class="ui-empty">
    <strong>{{ title }}</strong>
    <slot name="action" />
  </div>
</template>
