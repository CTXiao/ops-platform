<script setup lang="ts">
defineProps<{ title?: string; hint?: string; dense?: boolean }>();
</script>

<template>
  <section class="ui-panel" :data-dense="dense ? 'true' : 'false'">
    <header v-if="title || $slots.actions" class="ui-panel-head">
      <div>
        <h2>{{ title }}</h2>
        <p v-if="hint" class="ui-hint">{{ hint }}</p>
      </div>
      <div v-if="$slots.actions" class="ui-panel-actions">
        <slot name="actions" />
      </div>
    </header>
    <slot />
  </section>
</template>
