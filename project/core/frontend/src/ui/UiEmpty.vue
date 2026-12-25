<script setup lang="ts">
defineProps<{ title: string; description?: string }>();
</script>

<template>
  <div class="ui-empty">
    <strong>{{ title }}</strong>
    <p v-if="description" class="ui-hint">{{ description }}</p>
    <slot name="action" />
  </div>
</template>
