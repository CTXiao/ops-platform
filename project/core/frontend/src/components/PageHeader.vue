<script setup lang="ts">
defineProps<{ title: string; backLabel?: string }>();
const emit = defineEmits<{ back: [] }>();
</script>

<template>
  <header class="page-header">
    <div class="page-header-main">
      <button v-if="backLabel" type="button" class="page-back" @click="emit('back')">← {{ backLabel }}</button>
      <h1 class="page-title">{{ title }}</h1>
    </div>
    <div v-if="$slots.default" class="page-header-actions"><slot /></div>
  </header>
</template>
